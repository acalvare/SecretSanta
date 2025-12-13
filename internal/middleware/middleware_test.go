package middleware

import (
	"net/http"
	"net/http/httptest"
	"secret-santa/internal/common"
	"testing"

	"github.com/gorilla/sessions"
	"github.com/stretchr/testify/assert"
)

func TestEnsureAuth(t *testing.T) {
	// Setup Session Store
	originalStore := common.Store
	common.Store = sessions.NewCookieStore([]byte("test-secret"))
	defer func() { common.Store = originalStore }()

	// Dummy Handler to check if request passed through
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Context().Value(common.UserIDKey)
		if userID == nil {
			w.WriteHeader(http.StatusInternalServerError) // Should have context
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Safe Content: " + userID.(string)))
	})

	t.Run("Unauthorized - No Session", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()

		// Wrap with middleware
		handler := EnsureAuth(nextHandler)
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusUnauthorized, rr.Code)
	})

	t.Run("Authorized - Valid Session", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()

		// Manually create session cookie
		session, _ := common.Store.Get(req, "session")
		session.Values["user_id"] = "user_123"
		
		// Encode session into a cookie
		// Instead of manually hacking headers, let's use the Store to save it into a recorder, 
		// then extract cookie.
		rec := httptest.NewRecorder()
		session.Save(req, rec)
		
		// Add Set-Cookie from recorder to our new request
		cookie := rec.Result().Cookies()[0]
		req.AddCookie(cookie)

		// Wrap with middleware
		handler := EnsureAuth(nextHandler)
		handler.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Contains(t, rr.Body.String(), "Safe Content: user_123")
	})
}

func TestSessionConfiguration(t *testing.T) {
	// Verify Init Defaults
	assert.True(t, common.Store.Options.HttpOnly, "HttpOnly should be true")
	assert.Equal(t, http.SameSiteLaxMode, common.Store.Options.SameSite, "SameSite should be Lax")
	// Secure depends on env var, in test value might be false (default)
}
