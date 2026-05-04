package server

import (
	"encoding/json"
	"log"
	"net/http"

	"forum/internal/handlers"
)

func (s *Server) RegisterRoutes() http.Handler {
	h := handlers.NewHandler(s.db)
	authH := handlers.NewAuthHandler(s.db)
	adminH := handlers.NewAdminHandler(s.db)
	oauthH := handlers.NewOAuthHandler(s.db)
	mux := http.NewServeMux()

	// Helper for session loading
	session := func(next http.HandlerFunc) http.Handler {
		return handlers.SessionMiddleware(s.db, next)
	}

	// Helper for protected routes (session + auth check)
	protected := func(next http.HandlerFunc) http.Handler {
		return handlers.SessionMiddleware(s.db, handlers.RequireAuth(next))
	}

	// Helper for admin only routes
	adminOnly := func(next http.HandlerFunc) http.Handler {
		return handlers.SessionMiddleware(s.db, handlers.RequireRole("admin")(next))
	}

	// Auth routes
	mux.HandleFunc("/register", authH.Register)
	mux.HandleFunc("/login", authH.Login)
	mux.HandleFunc("/logout", authH.Logout)

	// OAuth routes
	mux.Handle("/login/google", session(oauthH.GoogleLogin))
	mux.Handle("/login/google/callback", session(oauthH.GoogleCallback))
	mux.Handle("/login/github", session(oauthH.GitHubLogin))
	mux.Handle("/login/github/callback", session(oauthH.GitHubCallback))

	// Public routes
	mux.Handle("/", session(h.HomeHandler))
	mux.Handle("/posts/", session(h.PostDetailHandler))
	mux.Handle("/posts/comments", session(h.PostDetailHandler))
	mux.Handle("/filter", session(h.FilterHandler))

	// Protected routes
	mux.Handle("/posts/create", protected(h.CreatePostHandler))
	mux.Handle("/posts/update", protected(h.UpdatePostHandler))
	mux.Handle("/comments/create", protected(h.CreateCommentHandler))
	mux.Handle("/comments/update", protected(h.UpdateCommentHandler))
	mux.Handle("/reactions/post", protected(h.ReactionHandler))
	mux.Handle("/reactions/comment", protected(h.ReactionHandler))
	mux.Handle("/posts/delete", protected(h.DeletePostHandler))
	mux.Handle("/comments/delete", protected(h.DeleteCommentHandler))
	mux.Handle("/moderator/request", protected(h.RequestModeratorHandler))
	mux.Handle("/report", protected(h.ReportTargetHandler))
	mux.Handle("/profile", protected(h.ProfileHandler))
	mux.Handle("/profile/update", protected(h.UpdateProfileHandler))

	// Admin routes
	mux.Handle("/admin", adminOnly(adminH.Dashboard))
	mux.Handle("/admin/update-role", adminOnly(adminH.UpdateRole))
	mux.Handle("/admin/moderator-request", adminOnly(adminH.UpdateModeratorRequest))
	mux.Handle("/admin/report", adminOnly(adminH.UpdateReport))

	// Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("ui/static"))))

	mux.HandleFunc("/health", s.healthHandler)

	// Wrap the mux with middlewares
	handler := s.corsMiddleware(mux)
	handler = handlers.SecurityHeadersMiddleware(handler)
	handler = handlers.CSRFMiddleware(handler)
	handler = handlers.RateLimitMiddleware(handler)

	return handler
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-CSRF-Token")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := json.Marshal(s.db.Health())
	if err != nil {
		http.Error(w, "Failed to marshal health check response", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(resp); err != nil {
		log.Printf("Failed to write response: %v", err)
	}
}
