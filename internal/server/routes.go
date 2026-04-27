package server

import (
	"encoding/json"
	"forum/internal/handlers"
	"log"
	"net/http"
)

func (s *Server) RegisterRoutes() http.Handler {
	h := handlers.NewHandler(s.db)
	mux := http.NewServeMux()

	//Get the raw *sql.DB from the service to pass to the middleware
    // This assumes you add a DB() method to your service or use a type assertion

	db := s.db.DB()


	//  //Auth routes
	//  mux.HandleFunc("/register", h.RegisterHandler)
	//  mux.HandleFunc("/login", h.LoginHandler)
	//  mux.HandleFunc("/logout", h.LogoutHandler)

	// Public routes- wrapped in sessionMiddleware to load user info if it exists
	mux.HandleFunc("/", handlers.SessionMiddleware(db, http.HandleFunc(h.HomeHandler())))
	mux.HandleFunc("/posts/", h.AuthMiddleware(h.PostDetailHandler))
	mux.HandleFunc("/filter", h.AuthMiddleware(h.FilterHandler))

	// Protected routes
	mux.HandleFunc("/posts/create", h.AuthMiddleware(handlers.AuthRequired(h.CreatePostHandler)))
	mux.HandleFunc("/comments/create", h.AuthMiddleware(handlers.AuthRequired(h.CreateCommentHandler)))
	mux.HandleFunc("/reactions/post", h.AuthMiddleware(handlers.AuthRequired(h.ReactionHandler)))
	mux.HandleFunc("/reactions/comment", h.AuthMiddleware(handlers.AuthRequired(h.ReactionHandler)))

	mux.HandleFunc("/health", s.healthHandler)

	// Wrap the mux with CORS middleware
	return s.corsMiddleware(mux)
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
