package handlers

import (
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
		http.Error(w, "Failed to retrieve posts: "+err.Error(), http.StatusInternalServerError)
		return
	}

	categories, err := h.db.GetAllCategories()
	if err != nil {
		http.Error(w, "Failed to retrieve categories", http.StatusInternalServerError)
		return
	}

	h.Render(w, r, "home.page.tmpl", &TemplateData{
		Posts:      posts,
		Categories: categories,
	})
}

func (h *Handler) PostDetailHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/posts/")
	idStr = strings.TrimPrefix(idStr, "comments")

	if idStr == "" {
		idStr = r.URL.Query().Get("id")
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}

	post, err := h.db.GetPostByID(id)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	if post == nil {
		http.NotFound(w, r)
		return
	}

	h.Render(w, r, "comment.page.tmpl", &TemplateData{
		Post: post,
	})
}

func (h *Handler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		categories, _ := h.db.GetAllCategories()
		h.Render(w, r, "create_post.page.tmpl", &TemplateData{
			Categories: categories,
		})
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Limit request size
	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadSize+1024*1024)

	user, ok := r.Context().Value(models.UserContextKey).(*models.User)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	categoryIDsStr := r.Form["categories"]

	if title == "" || content == "" || len(categoryIDsStr) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		categories, _ := h.db.GetAllCategories()
		h.Render(w, r, "create_post.page.tmpl", &TemplateData{
			Categories: categories,
			Error:      "Title, content, and at least one category are required.",
		})
		return
	}

	imagePath, err := h.saveUpload(r, "image", "posts")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var categoryIDs []int
	for _, idStr := range categoryIDsStr {
		if id, err := strconv.Atoi(idStr); err == nil {
			categoryIDs = append(categoryIDs, id)
		}
	}

	_, err = h.db.CreatePost(user.ID, title, content, imagePath, categoryIDs)
	if err != nil {
		http.Error(w, "Failed to create post", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) UpdatePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadSize+1024*1024)

	user, ok := r.Context().Value(models.UserContextKey).(*models.User)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, _ := strconv.Atoi(r.FormValue("post_id"))
	post, err := h.db.GetPostByID(id)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	if post == nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	if post.UserID != user.ID && user.Role != "admin" && user.Role != "moderator" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")
	categoryIDsStr := r.Form["categories"]

	if title == "" || content == "" || len(categoryIDsStr) == 0 {
		http.Error(w, "Title, content, and at least one category are required", http.StatusBadRequest)
		return
	}

	imagePath := post.ImagePath
	newImagePath, err := h.saveUpload(r, "image", "posts")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if newImagePath != "" {
		imagePath = newImagePath
	}

	var categoryIDs []int
	for _, idStr := range categoryIDsStr {
		if id, err := strconv.Atoi(idStr); err == nil {
			categoryIDs = append(categoryIDs, id)
		}
	}

	if err := h.db.UpdatePost(id, title, content, imagePath, categoryIDs); err != nil {
		http.Error(w, "Failed to update post", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/posts/"+strconv.Itoa(id), http.StatusSeeOther)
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
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user := r.Context().Value(models.UserContextKey).(*models.User)
	reactionType := r.FormValue("type")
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

	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}

func (h *Handler) FilterHandler(w http.ResponseWriter, r *http.Request) {
	by := r.URL.Query().Get("by")
	var posts []models.Post
	var err error

	user, _ := r.Context().Value(models.UserContextKey).(*models.User)

	switch by {
	case "myposts":
		if user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		posts, err = h.db.GetPostsByUserID(user.ID)
	case "liked":
		if user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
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

	categories, _ := h.db.GetAllCategories()

	h.Render(w, r, "home.page.tmpl", &TemplateData{
		Posts:      posts,
		Categories: categories,
	})
}

func (h *Handler) ProfileHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(models.UserContextKey).(*models.User)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	h.Render(w, r, "profile.page.tmpl", &TemplateData{
		User: user,
	})
}

func (h *Handler) UpdateProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadSize+1024*1024)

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

	avatar := user.Avatar
	newAvatar, err := h.saveUpload(r, "avatar", "avatars")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if newAvatar != "" {
		avatar = newAvatar
	}

	err = h.db.UpdateUserProfile(user.ID, bio, avatar)
	if err != nil {
		http.Error(w, "Failed to update profile", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

func (h *Handler) DeletePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := r.Context().Value(models.UserContextKey).(*models.User)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, _ := strconv.Atoi(r.FormValue("post_id"))
	post, err := h.db.GetPostByID(id)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	if post == nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	// Authorization check: Author, Admin, or Moderator
	if post.UserID != user.ID && user.Role != "admin" && user.Role != "moderator" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	if err := h.db.DeletePost(id); err != nil {
		http.Error(w, "Failed to delete post", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) DeleteCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := r.Context().Value(models.UserContextKey).(*models.User)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, _ := strconv.Atoi(r.FormValue("comment_id"))
	comment, err := h.db.GetCommentByID(id)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	if comment == nil {
		http.Error(w, "Comment not found", http.StatusNotFound)
		return
	}

	// Authorization check: Author, Admin, or Moderator
	if comment.UserID != user.ID && user.Role != "admin" && user.Role != "moderator" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	if err := h.db.DeleteComment(id); err != nil {
		http.Error(w, "Failed to delete comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}

func (h *Handler) UpdateCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := r.Context().Value(models.UserContextKey).(*models.User)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, _ := strconv.Atoi(r.FormValue("comment_id"))
	comment, err := h.db.GetCommentByID(id)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	if comment == nil {
		http.Error(w, "Comment not found", http.StatusNotFound)
		return
	}

	if comment.UserID != user.ID && user.Role != "admin" && user.Role != "moderator" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	content := r.FormValue("content")
	if content == "" {
		http.Error(w, "Content is required", http.StatusBadRequest)
		return
	}

	if err := h.db.UpdateComment(id, content); err != nil {
		http.Error(w, "Failed to update comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}

func (h *Handler) RequestModeratorHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := r.Context().Value(models.UserContextKey).(*models.User)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if user.Role != "user" {
		http.Error(w, "Already a moderator or admin", http.StatusBadRequest)
		return
	}

	err := h.db.CreateModeratorRequest(user.ID)
	if err != nil {
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

func (h *Handler) ReportTargetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := r.Context().Value(models.UserContextKey).(*models.User)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	postIDStr := r.FormValue("post_id")
	commentIDStr := r.FormValue("comment_id")
	reason := r.FormValue("reason")

	if reason == "" {
		http.Error(w, "Reason is required", http.StatusBadRequest)
		return
	}

	var postID, commentID *int
	if postIDStr != "" {
		id, _ := strconv.Atoi(postIDStr)
		postID = &id
	}
	if commentIDStr != "" {
		id, _ := strconv.Atoi(commentIDStr)
		commentID = &id
	}

	if postID == nil && commentID == nil {
		http.Error(w, "Post or Comment ID required", http.StatusBadRequest)
		return
	}

	err := h.db.CreateReport(user.ID, postID, commentID, reason)
	if err != nil {
		http.Error(w, "Failed to create report", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}
