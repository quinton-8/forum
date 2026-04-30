package handlers

import (
	"net/http"

	"forum/internal/auth"
	"forum/internal/database"
)

func SessionMiddleware(db database.Service, next http.Handler) http.Handler {
	return auth.Load(db, next)
}

func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return auth.Require(next)
}

func RequireRole(roles ...string) func(http.HandlerFunc) http.HandlerFunc {
	return auth.RequireRole(roles...)
}
