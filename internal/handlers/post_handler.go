package handlers

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"forum/internal/models"
)

func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	// ensure we only handle the exact root path
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// fetch all posts from the database
	posts, err := h.db.GetAllPosts()
	if err != nil {
		http.Error(w, "Failed to retrieve posts", http.StatusInternalServerError)
		return
	}

	// Parse and execute feeds.html
	tmpl, err := template.ParseFiles("ui/templates/feeds.html")
	if err != nil {
		http.Error(w, "Failed to load template", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	if err := tmpl.Execute(w, posts); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
	}
}

func (h *Handler) PostDetailHandler(w http.ResponseWriter, r *http.Request) {
	// extract ID from path
	idStr := strings.TrimPrefix(r.URL.Path, "/posts/")
	idStr = strings.TrimPrefix(idStr, "comments") // handle extra route segments if present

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

	// Parse and render the comment.html template with post data
	tmpl, err := template.ParseFiles("ui/templates/comment.html")
	if err != nil {
		http.Error(w, "Failed to load template", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	if err := tmpl.Execute(w, post); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
	}
}

func (h *Handler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		http.ServeFile(w, r, "ui/templates/create_post.html")
		return
	}
	
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract user from context (populated by AuthMiddleware)
	user, ok := r.Context().Value(models.UserContextKey).(*models.User)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	categoryIDsStr := r.Form["categories"] // Multiple categories allowed

	if title == "" || content == "" || len(categoryIDsStr) == 0 {
		http.Error(w, "Title, content, and at least one category are required", http.StatusBadRequest)
		return
	}

	var categoryIDs []int
	for _, idStr := range categoryIDsStr {
		if id, err := strconv.Atoi(idStr); err == nil {
			categoryIDs = append(categoryIDs, id)
		}
	}

	// Note:when creating the function in the service interface, define userID as a string for correct UUID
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
	postID, _ := strconv.Atoi(r.FormValue("post_id"))
	content := r.FormValue("content")

	if postID <= 0 || content == "" {
		http.Error(w, "Post ID and content are required", http.StatusBadRequest)
		return
	}

	err := h.db.CreateComment(postID, user.ID, content)
	if err != nil {
		http.Error(w, "Failed to create comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/posts/"+strconv.Itoa(postID), http.StatusSeeOther)
}

func (h *Handler) ReactionHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(models.UserContextKey).(*models.User)
	reactionType := r.FormValue("type") // "like" or "dislike"
	postID, _ := strconv.Atoi(r.FormValue("post_id"))

	commentID, _ := strconv.Atoi(r.FormValue("comment_id"))

	var err error
	if postID > 0 {
		err = h.db.TogglePostReaction(postID, user.ID, reactionType)
	} else if commentID > 0 {
		err = h.db.ToggleCommentReaction(commentID, user.ID, reactionType)
	} else {
		http.Error(w, "Target ID required", http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, "Operation failed", http.StatusInternalServerError)
		return
	}

	// Redirect back to the page the user was on
	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}

func (h *Handler) FilterHandler(w http.ResponseWriter, r *http.Request) {
	by := r.URL.Query().Get("by")
	var posts []models.Post
	var err error

	switch by {
	case "myposts":
		user := r.Context().Value(models.UserContextKey).(*models.User)
		posts, err = h.db.GetPostsByUserID(user.ID)
	case "liked":
		user := r.Context().Value(models.UserContextKey).(*models.User)
		posts, err = h.db.GetLikedPostsByUserID(user.ID)
	case "category":
		catID, _ := strconv.Atoi(r.URL.Query().Get("id"))
		posts, err = h.db.GetPostsByCategory(catID)
	default:
		posts, err = h.db.GetAllPosts()
	}

	if err != nil {
		http.Error(w, "Filtering failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

func (h *Handler) ProfileHandler(w http.ResponseWriter, r *http.Request) {
	// Get user from context (populated by AuthMiddleware)
	user, ok := r.Context().Value(models.UserContextKey).(*models.User)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Parse and render the profile.html template with user data
	tmpl, err := template.ParseFiles("ui/templates/profile.html")
	if err != nil {
		http.Error(w, "Failed to load template", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html")
	if err := tmpl.Execute(w, user); err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
	}
}

func (h *Handler) UpdateBioHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := r.Context().Value(models.UserContextKey).(*models.User)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	bio := r.FormValue("bio")
	if len(bio) > 150 {
		http.Error(w, "Bio must be 150 characters or less", http.StatusBadRequest)
		return
	}

	// Note: You'll need to add an UpdateUserBio method to the database service
	err := h.db.UpdateUserBio(user.ID, bio)
	if err != nil {
		http.Error(w, "Failed to update bio", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}
