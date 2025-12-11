package handlers

import (
	"encoding/json"
	"net/http"
	"secret-santa/internal/common"
	"secret-santa/internal/db"

	"github.com/go-chi/chi/v5"
)

type VoteHandler struct {
	DB db.Repository
}

func NewVoteHandler(database db.Repository) *VoteHandler {
	return &VoteHandler{DB: database}
}

func (h *VoteHandler) SubmitPresentVote(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(common.UserIDKey).(string)
	eventID := chi.URLParam(r, "id")

	var req struct {
		NomineeID string `json:"nominee_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.DB.CastPresentVote(r.Context(), eventID, userID, req.NomineeID); err != nil {
		http.Error(w, "Failed to cast vote", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *VoteHandler) SubmitGuess(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(common.UserIDKey).(string)
	eventID := chi.URLParam(r, "id")

	var req struct {
		SubjectID string `json:"subject_id"`
		PredictedID string `json:"predicted_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.DB.CastGuess(r.Context(), eventID, userID, req.SubjectID, req.PredictedID); err != nil {
		http.Error(w, "Failed to submit guess", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *VoteHandler) GetResults(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "id")

	res, err := h.DB.GetResults(r.Context(), eventID)
	if err != nil {
		http.Error(w, "Failed to get results", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}
