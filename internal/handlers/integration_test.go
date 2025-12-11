package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"secret-santa/internal/common"
	"secret-santa/internal/db"
	"secret-santa/internal/handlers"
	"secret-santa/internal/models"
	"testing"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
)

func setupRouter(repo db.Repository) *chi.Mux {
	r := chi.NewRouter()

	// Mock Auth Middleware using common.UserIDKey
	mockAuth := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := r.Header.Get("X-Test-User-ID")
			if userID != "" {
				ctx := context.WithValue(r.Context(), common.UserIDKey, userID)
				next.ServeHTTP(w, r.WithContext(ctx))
			} else {
				next.ServeHTTP(w, r)
			}
		})
	}

	authHandler := handlers.NewAuthHandler(repo)
	eventHandler := handlers.NewEventHandler(repo)
	voteHandler := handlers.NewVoteHandler(repo)

	r.Route("/api/user", func(r chi.Router) {
		r.Use(mockAuth)
		r.Post("/address", authHandler.UpdateAddress)
	})

	r.Route("/api/events", func(r chi.Router) {
		r.Use(mockAuth)
		r.Post("/", eventHandler.CreateEvent)
		r.Get("/{id}", eventHandler.GetEvent)
		r.Post("/{id}/status", eventHandler.UpdateStatus)
		r.Post("/join", eventHandler.JoinEvent)
		r.Post("/{id}/vote", voteHandler.SubmitPresentVote)
		r.Get("/{id}/results", voteHandler.GetResults)
	})

	return r
}

func TestIntegration_FullFlow(t *testing.T) {
	repo := db.NewInMemoryRepository()
	router := setupRouter(repo)

	// 1. Create Users (Owner and Guest)
	owner := &models.User{GoogleID: "g1", Email: "owner@test.com", Name: "Owner", AvatarURL: "http://avatar1"}
	guest := &models.User{GoogleID: "g2", Email: "guest@test.com", Name: "Guest", AvatarURL: "http://avatar2"}
	
	repo.CreateOrUpdateUser(context.Background(), owner) // populates ID
	repo.CreateOrUpdateUser(context.Background(), guest)

	t.Logf("Owner ID: %s, Guest ID: %s", owner.ID, guest.ID)

	// 2. Owner Creates Event
	createEventPayload := []byte(`{"name":"Test Event"}`)
	req, _ := http.NewRequest("POST", "/api/events/", bytes.NewBuffer(createEventPayload))
	req.Header.Set("X-Test-User-ID", owner.ID)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var event models.Event
	json.Unmarshal(w.Body.Bytes(), &event)
	assert.NotEmpty(t, event.ID)
	assert.Equal(t, "Test Event", event.Name)
	assert.Equal(t, models.StatusDraft, event.Status)

	eventID := event.ID

	// 3. Guest Joins Event
	joinPayload := []byte(`{"join_code":"` + event.JoinCode + `"}`)
	req, _ = http.NewRequest("POST", "/api/events/join", bytes.NewBuffer(joinPayload))
	req.Header.Set("X-Test-User-ID", guest.ID)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// 4. Owner Starts Matching
	statusPayload := []byte(`{"status":"MATCHED"}`)
	req, _ = http.NewRequest("POST", "/api/events/"+eventID+"/status", bytes.NewBuffer(statusPayload))
	req.Header.Set("X-Test-User-ID", owner.ID)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Verify Matching
	e, _ := repo.GetEvent(context.Background(), eventID)
	assert.Equal(t, models.StatusMatched, e.Status)
	
	members, _ := repo.GetMembers(context.Background(), eventID)
	assert.Equal(t, 2, len(members))
	
	// Check targets
	m1 := members[0]
	m2 := members[1]
	assert.NotNil(t, m1.TargetUserID)
	assert.NotNil(t, m2.TargetUserID)
	assert.NotEqual(t, *m1.TargetUserID, m1.UserID) // Don't target self

	// 5. Submit Vote
	// Owner votes for Guest as best present
	votePayload := []byte(`{"nominee_id":"` + guest.ID + `"}`)
	req, _ = http.NewRequest("POST", "/api/events/"+eventID+"/vote", bytes.NewBuffer(votePayload))
	req.Header.Set("X-Test-User-ID", owner.ID)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// 6. Get Results (Expect empty or partial if not completed? Handler allows get results)
	req, _ = http.NewRequest("GET", "/api/events/"+eventID+"/results", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	
	var res db.EventResults
	json.Unmarshal(w.Body.Bytes(), &res)
	
	// Owner voted for Guest, so Guest should be winner
	if assert.NotNil(t, res.BestPresentWinner) {
		assert.Equal(t, guest.ID, res.BestPresentWinner.UserID)
		assert.Equal(t, 1, res.BestPresentWinner.Votes)
	}
}
