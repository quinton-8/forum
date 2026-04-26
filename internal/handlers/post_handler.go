package handlers

import (
	"encoding/json"
	"forum/internal/models"
	"net/http"
	"strconv"
	"strings"
)

func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	posts, err := h.db.GetAllPosts()
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// In a real application, you'd render an HTML template here.
	// For this task, I'll return JSON to demonstrate the logic.
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

func (h *Handler) PostDetailHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/posts/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	post, err := h.db.GetPostByID(id)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if post == nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(post)
}

func (h *Handler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// Serve post creation form
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := r.Context().Value(models.UserContextKey).(*models.User)
	title := r.FormValue("title")
	content := r.FormValue("content")
	categoryIDsStr := r.Form["categories"]

	if title == "" || content == "" {
		http.Error(w, "Title and content are required", http.StatusBadRequest)
		return
	}

	if len(categoryIDsStr) == 0 {
		http.Error(w, "At least one category is required", http.StatusBadRequest)
		return
	}

	var categoryIDs []int
	for _, idStr := range categoryIDsStr {
		id, _ := strconv.Atoi(idStr)
		if id > 0 {
			categoryIDs = append(categoryIDs, id)
		}
	}

	_, err := h.db.CreatePost(user.ID, title, content, categoryIDs)
	if err != nil {
		http.Error(w, "Failed to create post", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := r.Context().Value(models.UserContextKey).(*models.User)
	postIDStr := r.FormValue("post_id")
	content := r.FormValue("content")

	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	post, err := h.db.GetPostByID(postID)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if post == nil {
		http.NotFound(w, r)
		return
	}

	if content == "" {
		http.Error(w, "Content is required", http.StatusBadRequest)
		return
	}

	err = h.db.CreateComment(postID, user.ID, content)
	if err != nil {
		http.Error(w, "Failed to create comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/posts/"+postIDStr, http.StatusSeeOther)
}

func (h *Handler) ReactionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := r.Context().Value(models.UserContextKey).(*models.User)
	reactionType := r.FormValue("type") // "like" or "dislike"
	if reactionType != "like" && reactionType != "dislike" {
		http.Error(w, "Invalid reaction type", http.StatusBadRequest)
		return
	}

	postIDStr := r.FormValue("post_id")
	commentIDStr := r.FormValue("comment_id")

	if postIDStr != "" {
		postID, _ := strconv.Atoi(postIDStr)
		err := h.db.TogglePostReaction(postID, user.ID, reactionType)
		if err != nil {
			http.Error(w, "Failed to toggle reaction", http.StatusInternalServerError)
			return
		}
	} else if commentIDStr != "" {
		commentID, _ := strconv.Atoi(commentIDStr)
		err := h.db.ToggleCommentReaction(commentID, user.ID, reactionType)
		if err != nil {
			http.Error(w, "Failed to toggle reaction", http.StatusInternalServerError)
			return
		}
	} else {
		http.Error(w, "Post ID or Comment ID is required", http.StatusBadRequest)
		return
	}

	// Redirect back to the post or home
	referer := r.Header.Get("Referer")
	if referer != "" {
		http.Redirect(w, r, referer, http.StatusSeeOther)
	} else {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func (h *Handler) FilterHandler(w http.ResponseWriter, r *http.Request) {
	by := r.URL.Query().Get("by")
	var posts []models.Post
	var err error

	switch by {
	case "category":
		idStr := r.URL.Query().Get("id")
		id, _ := strconv.Atoi(idStr)
		posts, err = h.db.GetPostsByCategory(id)
	case "myposts":
		userVal := r.Context().Value(models.UserContextKey)
		if userVal == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		user := userVal.(*models.User)
		posts, err = h.db.GetPostsByUserID(user.ID)
	case "liked":
		userVal := r.Context().Value(models.UserContextKey)
		if userVal == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		user := userVal.(*models.User)
		posts, err = h.db.GetLikedPostsByUserID(user.ID)
	default:
		posts, err = h.db.GetAllPosts()
	}

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}
