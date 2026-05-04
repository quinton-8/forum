package handlers

import (
	"fmt"
	"forum/internal/database"
	"forum/internal/models"
	"html/template"
	"net/http"
	"path/filepath"
)

type Handler struct {
	db database.Service
}

func NewHandler(db database.Service) *Handler {
	return &Handler{
		db: db,
	}
}

type TemplateData struct {
	User              *models.User
	Users             []models.User
	Posts             []models.Post
	Post              *models.Post
	Categories        []models.Category
	ModeratorRequests []models.ModeratorRequest
	Reports           []models.Report
	Form              interface{}
	Error             string
	CSRFToken         string
}

func (h *Handler) Render(w http.ResponseWriter, r *http.Request, name string, data *TemplateData) {
	if data == nil {
		data = &TemplateData{}
	}

	// Add user to data from context if not already present
	if data.User == nil {
		if user, ok := r.Context().Value(models.UserContextKey).(*models.User); ok {
			data.User = user
		}
	}

	// Add CSRF token to data
	if csrfToken, ok := r.Context().Value("csrf_token").(string); ok {
		data.CSRFToken = csrfToken
	}

	files := []string{
		filepath.Join("ui/templates", "base.layout.tmpl"),
		filepath.Join("ui/templates", name),
	}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Printf("Error parsing templates: %v\n", err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err = ts.ExecuteTemplate(w, "base", data)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Printf("Error executing template: %v\n", err)
		return
	}
}
