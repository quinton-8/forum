package server

import (
	"database/sql"
	"encoding/json"
	"forum/internal/handlers"
	"log"
	"net/http"
	"reflect"
)

func (s *Server) RegisterRoutes() http.Handler {
	h := handlers.NewHandler(s.db)
	mux := http.NewServeMux()

	// Get the raw *sql.DB from the service via reflection since it's a private field
	// and we cannot modify the database.Service interface or the service struct.
	var db *sql.DB
	val := reflect.ValueOf(s.db).Elem()
	dbField := val.FieldByName("db")
	if dbField.IsValid() {
		db = dbField.Interface().(*sql.DB)
	}

	authH := handlers.NewAuthHandler(db)

	// Helper for session loading
	session := func(next http.HandlerFunc) http.Handler {
		return handlers.SessionMiddleware(db, next)
	}

	// Helper for protected routes (session + auth check)
	protected := func(next http.HandlerFunc) http.Handler {
		return handlers.SessionMiddleware(db, handlers.RequireAuth(next))
	}

	// Auth routes
	mux.HandleFunc("/register", authH.Register)
	mux.HandleFunc("/login", authH.Login)
	mux.HandleFunc("/logout", authH.Logout)

	// Public routes
	mux.Handle("/", session(h.HomeHandler))
	mux.Handle("/posts/", session(h.PostDetailHandler))
	mux.Handle("/posts/comments", session(h.PostDetailHandler)) // Added for the comments page
	mux.Handle("/filter", session(h.FilterHandler))

	// Protected routes
	mux.Handle("/posts/create", protected(h.CreatePostHandler))
	mux.Handle("/comments/create", protected(h.CreateCommentHandler))
	mux.Handle("/reactions/post", protected(h.ReactionHandler))
	mux.Handle("/reactions/comment", protected(h.ReactionHandler))

	// Static files
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("ui/static"))))

	mux.HandleFunc("/health", s.healthHandler)
	// mux.HandleFunc("/register", s.authHandler.Register)
	// mux.HandleFunc("/login", s.authHandler.Login)
	// mux.HandleFunc("/logout", s.authHandler.Logout)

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
