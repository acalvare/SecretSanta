package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"secret-santa/internal/common"
	"secret-santa/internal/db"
	"secret-santa/internal/models"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type EventHandler struct {
	DB db.Repository
}

func NewEventHandler(database db.Repository) *EventHandler {
	return &EventHandler{DB: database}
}

func (h *EventHandler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(common.UserIDKey).(string)

	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	event, err := h.DB.CreateEvent(r.Context(), userID, req.Name)
	if err != nil {
		http.Error(w, "Failed to create event", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(event)
}

func (h *EventHandler) ListEvents(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(common.UserIDKey).(string)

	events, err := h.DB.GetEventsForUser(r.Context(), userID)
	if err != nil {
		http.Error(w, "Failed to list events", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}

func (h *EventHandler) GetEvent(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "id")
	if eventID == "" {
		http.Error(w, "Event ID is required", http.StatusBadRequest)
		return
	}

	event, err := h.DB.GetEvent(r.Context(), eventID)
	if err != nil {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}

	// Fetch members
	members, err := h.DB.GetMembers(r.Context(), eventID)
	if err != nil {
		// Log error but maybe return event without members? Or fail.
		http.Error(w, "Failed to fetch members", http.StatusInternalServerError)
		return
	}

	// Sanitize members
	userID := r.Context().Value(common.UserIDKey).(string)
	
	for i := range members {
		// Only show target if it's ME and event is matched/completed
		isMe := members[i].UserID == userID
		
		// Always hide general member address
		members[i].User.Address = "" 

		if !isMe {
			// Hide target info for others
			members[i].TargetUserID = nil
			members[i].TargetUser = nil
		} else {
			// For me, TargetUser contains the address of my target, so we keep it.
		}
		
		// Hide gift comment? Maybe.
	}
	event.Members = members

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(event)
}

func (h *EventHandler) GetInviteInfo(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if code == "" {
		http.Error(w, "Code is required", http.StatusBadRequest)
		return
	}

	event, err := h.DB.GetEventByJoinCode(r.Context(), code)
	if err != nil {
		http.Error(w, "Invite not found", http.StatusNotFound)
		return
	}

	// Helper struct to return limited info
	resp := struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		OwnerName string `json:"owner_name,omitempty"` // TODO: Fetch owner name
	}{
		ID:   event.ID,
		Name: event.Name,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *EventHandler) JoinEvent(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(common.UserIDKey).(string)
	
	var req struct {
		JoinCode string `json:"join_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	event, err := h.DB.GetEventByJoinCode(r.Context(), req.JoinCode)
	if err != nil {
		http.Error(w, "Invalid join code", http.StatusNotFound)
		return
	}

	if event.Status != models.StatusDraft && event.Status != models.StatusRegistration {
		http.Error(w, "Event registration is closed", http.StatusForbidden)
		return
	}

	if err := h.DB.AddMember(r.Context(), event.ID, userID); err != nil {
		http.Error(w, "Failed to join event", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(event)
}

func (h *EventHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(common.UserIDKey).(string)
	eventID := chi.URLParam(r, "id")

	var req struct {
		Status models.EventStatus `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Fetch event to check owner
	event, err := h.DB.GetEvent(r.Context(), eventID)
	if err != nil {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}

	if event.OwnerID != userID {
		http.Error(w, "Only owner can update status", http.StatusForbidden)
		return
	}

	// Logic for transition
	if req.Status == models.StatusMatched {
		if err := h.DB.MatchMembers(r.Context(), eventID); err != nil {
			http.Error(w, fmt.Sprintf("Failed to match members: %v", err), http.StatusInternalServerError)
			return
		}
	} else {
		if err := h.DB.UpdateEventStatus(r.Context(), eventID, req.Status); err != nil {
			http.Error(w, "Failed to update status", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
}

func (h *EventHandler) UploadGift(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(common.UserIDKey).(string)
	eventID := chi.URLParam(r, "id")

	// 1. Security Check: verify membership BEFORE accepting file stream
	isMember, err := h.DB.CheckMembership(r.Context(), eventID, userID)
	if err != nil {
		http.Error(w, "Failed to check membership", http.StatusInternalServerError)
		return
	}
	if !isMember {
		http.Error(w, "You are not a member of this event", http.StatusForbidden)
		return
	}

	// 2. Accept Payload (32MB max)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, "File too large or invalid multipart", http.StatusBadRequest)
		return
	}
	
	fmt.Printf("Received upload request for event %s from user %s\n", eventID, userID)

	comment := r.FormValue("comment")
	title := r.FormValue("title")
	
	// Create upload dir
	uploadDir := fmt.Sprintf("uploads/%s", eventID)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		fmt.Printf("Error creating upload dir: %v\n", err)
		http.Error(w, "Failed to create upload directory", http.StatusInternalServerError)
		return
	}

	// Helper for secure upload
	handleFile := func(fileKey string, allowedTypes map[string]string) (*string, error) {
		file, _, err := r.FormFile(fileKey)
		if err != nil {
			if err == http.ErrMissingFile {
				return nil, nil // No file uploaded
			}
			return nil, err
		}
		defer file.Close()

		// 1. Magic Number Check
		buff := make([]byte, 512)
		if _, err := file.Read(buff); err != nil {
			return nil, fmt.Errorf("failed to sniff file")
		}
		contentType := http.DetectContentType(buff)
		
		// Reset file pointer
		if _, err := file.Seek(0, 0); err != nil {
			return nil, fmt.Errorf("failed to reset file pointer")
		}

		// 2. Validate Type
		ext, allowed := allowedTypes[contentType]
		if !allowed {
			return nil, fmt.Errorf("file type %s not allowed", contentType)
		}

		// 3. Generate Random Filename
		filename := fmt.Sprintf("%s%s", uuid.NewString(), ext)
		path := fmt.Sprintf("%s/%s", uploadDir, filename)

		dst, err := os.Create(path)
		if err != nil {
			return nil, err
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err != nil {
			return nil, err
		}
		
		url := fmt.Sprintf("/static/%s", path)
		return &url, nil
	}

	// Handle Image
	imageTypes := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/gif":  ".gif",
	}
	imageURL, err := handleFile("image", imageTypes)
	if err != nil {
		fmt.Printf("Image upload error: %v\n", err)
		http.Error(w, "Invalid image: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Handle Video
	videoTypes := map[string]string{
		"video/mp4":       ".mp4",
		"video/quicktime": ".mov",
	}
	videoURL, err := handleFile("video", videoTypes)
	if err != nil {
		fmt.Printf("Video upload error: %v\n", err)
		http.Error(w, "Invalid video: "+err.Error(), http.StatusBadRequest)
		return
	}

	var commentPtr *string
	if comment != "" {
		commentPtr = &comment
	}
	
	var titlePtr *string
	if title != "" {
		titlePtr = &title
	}

	if err := h.DB.UpdateGift(r.Context(), eventID, userID, imageURL, videoURL, commentPtr, titlePtr); err != nil {
		fmt.Printf("Error updating gift in DB: %v\n", err)
		http.Error(w, "Failed to update gift info", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
