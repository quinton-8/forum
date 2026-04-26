package handlers

import (
	"context"
	"forum/internal/models"
	"net/http"
	"time"
)

func (h *Handler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		session, err := h.db.GetSession(cookie.Value)
		if err != nil || session == nil || session.ExpiresAt.Before(time.Now()) {
			if err == nil && session != nil {
				h.db.DeleteSession(session.ID)
			}
			next.ServeHTTP(w, r)
			return
		}

		user, err := h.db.GetUserByID(session.UserID)
		if err != nil || user == nil {
			next.ServeHTTP(w, r)
			return
		}

		ctx := context.WithValue(r.Context(), models.UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func AuthRequired(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := r.Context().Value(models.UserContextKey)
		if user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	}
}
