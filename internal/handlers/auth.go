package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"secret-santa/internal/auth"
	"secret-santa/internal/common"
	"secret-santa/internal/db"
	"secret-santa/internal/models"

	"golang.org/x/oauth2"
	"github.com/go-chi/chi/v5"
)

type AuthHandler struct {
	DB db.Repository
}

func NewAuthHandler(database db.Repository) *AuthHandler {
	return &AuthHandler{DB: database}
}

func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	redirectTo := r.URL.Query().Get("redirect_to")
	state := "state-token"
	if redirectTo != "" {
		// Simple encoding: "state-token|/events/123"
		// In production, use JSON + signing to prevent tampering
		state = "state-token|" + redirectTo
	}
	url := auth.GoogleOAuthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

// UserInfoURL is the endpoint to fetch user details. Var for testing.
var UserInfoURL = "https://www.googleapis.com/oauth2/v2/userinfo"

func (h *AuthHandler) HandleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Code not found", http.StatusBadRequest)
		return
	}

	token, err := auth.GoogleOAuthConfig.Exchange(context.Background(), code)
	if err != nil {
		slog.Error("OAuth Exchange Failed", "error", err)
		http.Error(w, "Failed to exchange token", http.StatusInternalServerError)
		return
	}

	client := auth.GoogleOAuthConfig.Client(context.Background(), token)
	resp, err := client.Get(UserInfoURL)
	if err != nil {
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var googleUser struct {
		ID      string `json:"id"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&googleUser); err != nil {
		http.Error(w, "Failed to decode user info", http.StatusInternalServerError)
		return
	}

	user := &models.User{
		GoogleID:  googleUser.ID,
		Email:     googleUser.Email,
		Name:      googleUser.Name,
		AvatarURL: googleUser.Picture,
	}

	if err := h.DB.CreateOrUpdateUser(r.Context(), user); err != nil {
		http.Error(w, "Failed to save user", http.StatusInternalServerError)
		return
	}

	session, _ := common.Store.Get(r, "session")
	session.Values["user_id"] = user.ID
	session.Save(r, w)

	// Redirect to frontend dashboard or wherever (for now just JSON success or root)
	// If it's a new user (empty address), maybe redirect to profile setup?
	// But requirements say "Upon first time registration I will enter in my address as well"
	// We can detect this on the frontend: if address is empty, show form.
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "http://localhost:5173" // Default for local dev
	}
	// Parse state to check for redirect
	// Format: "state-token" or "state-token|/target/path"
	receivedState := r.URL.Query().Get("state")
	var targetPath string
	
	// A robust implementation would split by "|"
	// Note: Strings lib needed or simple manual check
	// For MVP: manual slice check
	statePrefix := "state-token|"
	if len(receivedState) > len(statePrefix) && receivedState[:len(statePrefix)] == statePrefix {
		targetPath = receivedState[len(statePrefix):]
	}

	finalRedirect := frontendURL + "/dashboard"
	if targetPath != "" {
		finalRedirect = frontendURL + targetPath
	}
	http.Redirect(w, r, finalRedirect, http.StatusFound)
 // Append empty or path
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	session, _ := common.Store.Get(r, "session")
	session.Options.MaxAge = -1
	session.Save(r, w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	session, _ := common.Store.Get(r, "session")
	userID, ok := session.Values["user_id"].(string)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := h.DB.GetUser(r.Context(), userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (h *AuthHandler) UpdateAddress(w http.ResponseWriter, r *http.Request) {
	session, _ := common.Store.Get(r, "session")
	userID, ok := session.Values["user_id"].(string)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Address string `json:"address"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.DB.UpdateAddress(r.Context(), userID, req.Address); err != nil {
		http.Error(w, "Failed to update address", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *AuthHandler) SeedDevUsers(ctx context.Context) error {
	users := []models.User{
		{GoogleID: "dev_1", Email: "santa@northpole.com", Name: "Santa Claus", AvatarURL: "https://api.dicebear.com/7.x/avataaars/svg?seed=Santa"},
		{GoogleID: "dev_2", Email: "buddy@northpole.com", Name: "Buddy Elf", AvatarURL: "https://api.dicebear.com/7.x/avataaars/svg?seed=Buddy"},
		{GoogleID: "dev_3", Email: "rudolph@northpole.com", Name: "Rudolph Reindeer", AvatarURL: "https://api.dicebear.com/7.x/avataaars/svg?seed=Rudolph"},
		{GoogleID: "dev_4", Email: "frosty@snow.com", Name: "Frosty Snowman", AvatarURL: "https://api.dicebear.com/7.x/avataaars/svg?seed=Frosty"},
		{GoogleID: "dev_5", Email: "grinch@whoville.com", Name: "The Grinch", AvatarURL: "https://api.dicebear.com/7.x/avataaars/svg?seed=Grinch"},
	}
	for _, u := range users {
		if err := h.DB.CreateOrUpdateUser(ctx, &u); err != nil {
			return err
		}
	}
	return nil
}

func (h *AuthHandler) ListDevUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	users := []models.User{
		{GoogleID: "dev_1", Email: "santa@northpole.com", Name: "Santa Claus", AvatarURL: "https://api.dicebear.com/7.x/avataaars/svg?seed=Santa"},
		{GoogleID: "dev_2", Email: "buddy@northpole.com", Name: "Buddy Elf", AvatarURL: "https://api.dicebear.com/7.x/avataaars/svg?seed=Buddy"},
		{GoogleID: "dev_3", Email: "rudolph@northpole.com", Name: "Rudolph Reindeer", AvatarURL: "https://api.dicebear.com/7.x/avataaars/svg?seed=Rudolph"},
		{GoogleID: "dev_4", Email: "frosty@snow.com", Name: "Frosty Snowman", AvatarURL: "https://api.dicebear.com/7.x/avataaars/svg?seed=Frosty"},
		{GoogleID: "dev_5", Email: "grinch@whoville.com", Name: "The Grinch", AvatarURL: "https://api.dicebear.com/7.x/avataaars/svg?seed=Grinch"},
	}
	
	var result []models.User
	for _, u := range users {
		h.DB.CreateOrUpdateUser(ctx, &u) // Ensure they exist and get IDs
		result = append(result, u)
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *AuthHandler) DevLogin(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	if userID == "" {
		http.Error(w, "Missing user ID", http.StatusBadRequest)
		return
	}

	user, err := h.DB.GetUser(r.Context(), userID)
	if err != nil {
		 http.Error(w, "User not found", http.StatusNotFound)
		 return
	}

	session, _ := common.Store.Get(r, "session")
	session.Values["user_id"] = user.ID
	session.Save(r, w)

	w.WriteHeader(http.StatusOK)
}
