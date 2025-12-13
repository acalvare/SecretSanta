package common

import (
	"net/http"
	"os"

	"github.com/gorilla/sessions"
)

var Store *sessions.CookieStore

func init() {
	Store = sessions.NewCookieStore([]byte(os.Getenv("SESSION_SECRET")))
	
	isProd := os.Getenv("APP_ENV") != "development"

	Store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		Secure:   isProd,                 // True in Prod
		SameSite: http.SameSiteLaxMode,   // CSRF Protection
	}
}

type ContextKey string

const UserIDKey ContextKey = "user_id"
