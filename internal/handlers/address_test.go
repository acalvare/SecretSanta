package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"secret-santa/internal/common"
	"secret-santa/internal/db"
	"secret-santa/internal/models"
	"testing"

	"github.com/gorilla/sessions"
)

func TestUpdateAddress(t *testing.T) {
	// Setup
	repo := db.NewInMemoryRepository()
	handler := NewAuthHandler(repo)
	
	// Create User
	user := &models.User{GoogleID: "gid_address", Name: "Address Tester", Email: "addr@test.com"}
	repo.CreateOrUpdateUser(context.Background(), user)
	userID := user.ID

	// Helper to create authenticated request
	makeRequest := func(address string, authenticated bool) *httptest.ResponseRecorder {
		reqBody, _ := json.Marshal(map[string]string{
			"address": address,
		})
		
		req := httptest.NewRequest("POST", "/api/user/address", bytes.NewBuffer(reqBody))
		req.Header.Set("Content-Type", "application/json")
		
		// Mock Session
		store := sessions.NewCookieStore([]byte("secret"))
		session, _ := store.Get(req, "session")
		if authenticated {
			session.Values["user_id"] = userID
		}
		
		// Inject mock store into common.Store for the handler to use
		// Note: This modifies global state, which is risky in parallel tests but fine for unit.
		// A better architecture would pass the store to the handler.
		// For now, we assume sequential execution or rely on common.Store.
		// BUT: common.Store is a global var. We need to swap it or ensure it's set.
		originalStore := common.Store
		common.Store = store
		defer func() { common.Store = originalStore }()

		rr := httptest.NewRecorder()
		handler.UpdateAddress(rr, req)
		return rr
	}

	t.Run("Success", func(t *testing.T) {
		newAddr := "123 Candy Cane Lane"
		rr := makeRequest(newAddr, true)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected 200 OK, got %d", rr.Code)
		}

		// Verify DB
		u, _ := repo.GetUser(context.Background(), userID)
		if u.Address != newAddr {
			t.Errorf("Expected address '%s', got '%s'", newAddr, u.Address)
		}
	})

	t.Run("Unauthorized", func(t *testing.T) {
		rr := makeRequest("Nowhere", false)

		if rr.Code != http.StatusUnauthorized {
			t.Errorf("Expected 401 Unauthorized, got %d", rr.Code)
		}
	})

	t.Run("Invalid Body", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/api/user/address", bytes.NewBufferString("{bad json"))
		
		store := sessions.NewCookieStore([]byte("secret"))
		session, _ := store.Get(req, "session")
		session.Values["user_id"] = userID
		
		originalStore := common.Store
		common.Store = store
		defer func() { common.Store = originalStore }()

		rr := httptest.NewRecorder()
		handler.UpdateAddress(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected 400 Bad Request, got %d", rr.Code)
		}
	})
}
