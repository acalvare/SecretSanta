package middleware

import (
	"context"
	"net/http"
	"secret-santa/internal/common"
)

func EnsureAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, _ := common.Store.Get(r, "session")
		userID, ok := session.Values["user_id"].(string)
		if !ok || userID == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), common.UserIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
