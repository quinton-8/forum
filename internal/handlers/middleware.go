package handlers

import (
	"database/sql"
	"net/http"

	"forum/internal/auth"
)

func SessionMiddleware(db *sql.DB, next http.Handler) http.Handler {
	return auth.Load(db, next)
}

func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return auth.Require(next)
}

