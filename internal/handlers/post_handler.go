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

func (h *Handler) PostDetailHandler(w http.ResponseWriter, r *http.Request) {
	//extract ID from path
	idStr := strings.TrimPrefix(r.URL.Path,"/posts/")
	idStr = strings.TrimPrefix(idStr, "comments") //handle extra route segments if present

	if idStr == "" {
		idStr = r.URL.Query().Get("id")
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}

	post, err := h.db.GetPostByID(id)
	if post == nil || err != nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(post)
}
