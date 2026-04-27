package auth

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"forum/internal/models"
)

func Load(db *sql.DB, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_id")
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		user, err := getUserFromSession(db, cookie.Value)
		if err != nil {
			http.SetCookie(w, &http.Cookie{
				Name:    "session_id",
				Value:   "",
				MaxAge:  -1,
				Path:    "/",
				Expires: time.Unix(0, 0),
			})
			next.ServeHTTP(w, r)
			return
		}

		ctx := context.WithValue(r.Context(), models.UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func Require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := r.Context().Value(models.UserContextKey).(*models.User); !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func getUserFromSession(db *sql.DB, sessionID string) (*models.User, error) {
	query := `
		SELECT u.id, u.email, u.username, u.created_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.id = ? AND s.expires_at > CURRENT_TIMESTAMP
	`
	var u models.User
	err := db.QueryRow(query, sessionID).Scan(
		&u.ID, &u.Email, &u.Username, &u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}