package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"secret-santa/internal/auth"
	"secret-santa/internal/common"
	"secret-santa/internal/db"
	"secret-santa/internal/handlers"
	
	"github.com/stretchr/testify/assert"
	"golang.org/x/oauth2"
	"github.com/gorilla/sessions"
)

func TestHandleLogin_RedirectPersistence(t *testing.T) {
	auth.InitOAuth() // Ensure config is initialized
	repo := db.NewInMemoryRepository()
	h := handlers.NewAuthHandler(repo)

	// Test Case 1: No Redirect
	req, _ := http.NewRequest("GET", "/auth/google/login", nil)
	w := httptest.NewRecorder()
	h.HandleLogin(w, req)

	assert.Equal(t, http.StatusTemporaryRedirect, w.Code)
	location := w.Header().Get("Location")
	assert.Contains(t, location, "state=state-token")
	assert.NotContains(t, location, "state-token%7C")

	// Test Case 2: With Redirect
	req, _ = http.NewRequest("GET", "/auth/google/login?redirect_to=/events/123", nil)
	w = httptest.NewRecorder()
	h.HandleLogin(w, req)

	assert.Equal(t, http.StatusTemporaryRedirect, w.Code)
	location = w.Header().Get("Location")
	// "state-token|/events/123" URL encoded
	// | -> %7C, / -> %2F
	assert.Contains(t, location, "state=state-token%7C%2Fevents%2F123")
}

func TestHandleCallback_RedirectPersistence(t *testing.T) {
	// 1. Mock Google Server
	mockGoogle := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"access_token": "fake-token", "token_type": "Bearer", "expiry": 3600}`))
			return
		}
		if r.URL.Path == "/userinfo" {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"id": "g123", "email": "test@example.com", "name": "Test User"}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer mockGoogle.Close()

	// 2. Override Config
	originalConfig := auth.GoogleOAuthConfig
	defer func() { auth.GoogleOAuthConfig = originalConfig }()

	auth.GoogleOAuthConfig = &oauth2.Config{
		ClientID:     "mock-client-id",
		ClientSecret: "mock-client-secret",
		Endpoint: oauth2.Endpoint{
			AuthURL:  mockGoogle.URL + "/auth",
			TokenURL: mockGoogle.URL + "/token",
		},
		RedirectURL: "http://localhost:8080/callback",
	}

	// 3. Override UserInfo URL
	originalURL := handlers.UserInfoURL
	handlers.UserInfoURL = mockGoogle.URL + "/userinfo"
	defer func() { handlers.UserInfoURL = originalURL }()

	repo := db.NewInMemoryRepository()
	h := handlers.NewAuthHandler(repo)
	
	// Ensure Session Store is valid
	originalStore := common.Store
	common.Store = sessions.NewCookieStore([]byte("test-secret-key"))
	defer func() { common.Store = originalStore }()
	
	// Test Case: Redirect to /events/123
	// state = "state-token|/events/123"
	req, _ := http.NewRequest("GET", "/auth/google/callback?code=fake-code&state=state-token%7C%2Fevents%2F123", nil)
	w := httptest.NewRecorder()
	
	h.HandleCallback(w, req)

	// Verify Redirect
	assert.Equal(t, http.StatusFound, w.Code)
	location := w.Header().Get("Location")
	assert.True(t, strings.HasSuffix(location, "/events/123"), "Location should end with /events/123, got: %s", location)

	// Verify Session Created
	cookies := w.Result().Cookies()
	assert.NotEmpty(t, cookies, "Should have session cookie")
	
	session, _ := common.Store.Get(req, "session")
	assert.NotNil(t, session)
}
