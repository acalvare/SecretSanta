package common

import (
	"os"

	"github.com/gorilla/sessions"
)

var Store = sessions.NewCookieStore([]byte(os.Getenv("SESSION_SECRET")))

type ContextKey string

const UserIDKey ContextKey = "user_id"
