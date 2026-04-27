package handlers

import (
	"encoding/json"
	"forum/internal/models"
	"net/http"
	"strconv"
	"strings"
)

func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	//ensure we only handle the exact root path
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	//fetch all posts from the database 
	posts, err := h.db.GetAllPosts()
	if err != nil {
		http.Error(w, "Failed to retrieve posts", http.StatusInternalServerError)
		return
	}

	//the frontend expects JSON for the feed(or template rendering)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}


