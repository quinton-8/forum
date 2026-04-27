package handlers

import (
	"forum/internal/models"
	"net/http"
)

//AuthRequired ensures that only the authenticated users can access the wrapped handler .

//it redirects unauthenticated users to the login page
func AuthRequired(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := r.Context().Value(models.UserContextKey)
		if !ok || user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return 
		}
		next.ServeHTTP(w, r)
	}
}
