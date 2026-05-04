package handlers

import (
	"bytes"
	"context"
	"database/sql"
	"forum/internal/database"
	"forum/internal/models"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type mockStore struct {
	database.Service
	getAllPostFn         func() ([]models.Post, error)
	getPostByIDFn        func(id int) (*models.Post, error)
	createPostFn         func(userID, title, content, imagePath string, categories []int) (int, error)
	togglePostReactionFn func(postID int, userID string, reaction string) error
	getAllCategoriesFn   func() ([]models.Category, error)
}

func (m *mockStore) GetAllPosts() ([]models.Post, error) {
	if m.getAllPostFn != nil {
		return m.getAllPostFn()
	}
	return nil, nil
}
func (m *mockStore) GetPostByID(id int) (*models.Post, error) {
	if m.getPostByIDFn != nil {
		return m.getPostByIDFn(id)
	}
	return nil, nil
}
func (m *mockStore) CreatePost(user, title, content, imagePath string, categories []int) (int, error) {
	if m.createPostFn != nil {
		return m.createPostFn(user, title, content, imagePath, categories)
	}
	return 0, nil
}
func (m *mockStore) TogglePostReaction(postID int, userId string, reactiontype string) error {
	if m.togglePostReactionFn != nil {
		return m.togglePostReactionFn(postID, userId, reactiontype)
	}
	return nil
}
func (m *mockStore) GetAllCategories() ([]models.Category, error) {
	if m.getAllCategoriesFn != nil {
		return m.getAllCategoriesFn()
	}
	return nil, nil
}

// Satisfy missing methods
func (m *mockStore) Health() map[string]string { return nil }
func (m *mockStore) Close() error              { return nil }
func (m *mockStore) InitDB() error             { return nil }
func (m *mockStore) GetDB() *sql.DB            { return nil }
func (m *mockStore) Exec(query string, args ...any) (sql.Result, error) { return nil, nil } // <-- Added this!

func (m *mockStore) GetPostsByUserID(userID string) ([]models.Post, error)     { return nil, nil }
func (m *mockStore) GetPostsByCategory(categoryID int) ([]models.Post, error) { return nil, nil }
func (m *mockStore) GetLikedPostsByUserID(userID string) ([]models.Post, error) { return nil, nil }
func (m *mockStore) CreateComment(postID int, userID string, content string) error { return nil }
func (m *mockStore) GetCommentsByPostID(postID int) ([]models.Comment, error)      { return nil, nil }
func (m *mockStore) GetCommentByID(id int) (*models.Comment, error)                { return nil, nil }
func (m *mockStore) UpdateComment(id int, content string) error                    { return nil }
func (m *mockStore) DeleteComment(id int) error                                    { return nil }
func (m *mockStore) ToggleCommentReaction(commentID int, userID string, reactionType string) error { return nil }
func (m *mockStore) CreateUser(email, username, password, firstName, surname, middleName string) error { return nil }
func (m *mockStore) GetUserByEmail(email string) (*models.User, error) { return nil, nil }
func (m *mockStore) GetUserByID(id string) (*models.User, error)      { return nil, nil }
func (m *mockStore) GetUserByOAuthID(provider, oauthID string) (*models.User, error) { return nil, nil }
func (m *mockStore) CreateOAuthUser(email, username, firstName, surname, provider, oauthID string) error { return nil }
func (m *mockStore) UpdateUserProfile(userID, bio, avatar string) error { return nil }
func (m *mockStore) UpdateUserRole(userID, role string) error         { return nil }
func (m *mockStore) GetAllUsers() ([]models.User, error)              { return nil, nil }
func (m *mockStore) CreateSession(userID string, expiresAt time.Time) (string, error) { return "", nil }
func (m *mockStore) GetUserBySessionID(sessionID string) (*models.User, error) { return nil, nil }
func (m *mockStore) DeleteSession(sessionID string) error                     { return nil }
func (m *mockStore) UpdatePost(id int, title, content, imagePath string, categoryIDs []int) error { return nil }
func (m *mockStore) DeletePost(id int) error                                      { return nil }
func (m *mockStore) CreateModeratorRequest(userID string) error                  { return nil }
func (m *mockStore) GetPendingModeratorRequests() ([]models.ModeratorRequest, error) { return nil, nil }
func (m *mockStore) UpdateModeratorRequestStatus(requestID int, status string) error { return nil }
func (m *mockStore) CreateReport(reporterID string, postID, commentID *int, reason string) error { return nil }
func (m *mockStore) GetPendingReports() ([]models.Report, error) { return nil, nil }
func (m *mockStore) UpdateReportStatus(reportID int, status string) error { return nil }

func setupTemplates(t *testing.T) {
	wd, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(wd, "ui/templates")); err == nil {
			err := os.Chdir(wd)
			if err != nil {
				t.Fatalf("failed to chdir: %v", err)
			}
			return
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			t.Fatal("could not find ui/templates directory from " + wd)
		}
		wd = parent
	}
}

func TestHomeHandler(t *testing.T) {
	setupTemplates(t)
	mock := &mockStore{
		getAllPostFn: func() ([]models.Post, error) {
			return []models.Post{{ID: 1, Title: "Test"}}, nil
		},
		getAllCategoriesFn: func() ([]models.Category, error) {
			return []models.Category{{ID: 1, Name: "Tech"}}, nil
		},
	}
	h := NewHandler(mock)

	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()
	h.HomeHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rr.Code)
	}
}

func TestPostDetailHandler(t *testing.T) {
	setupTemplates(t)
	mock := &mockStore{
		getPostByIDFn: func(id int) (*models.Post, error) {
			if id == 1 {
				return &models.Post{ID: 1, Title: "Specific"}, nil
			}
			return nil, nil
		},
	}
	h := NewHandler(mock)

	t.Run("Success", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/posts/1", nil)
		rr := httptest.NewRecorder()
		h.PostDetailHandler(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rr.Code)
		}
	})
}

func TestCreatePostHandler(t *testing.T) {
	setupTemplates(t)
	mock := &mockStore{
		createPostFn: func(userID, title, content, imagePath string, cats []int) (int, error) {
			return 1, nil
		},
	}
	h := NewHandler(mock)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("title", "New")
	writer.WriteField("content", "Content")
	writer.WriteField("categories", "1")
	writer.Close()

	req := httptest.NewRequest("POST", "/posts/create", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	ctx := context.WithValue(req.Context(), models.UserContextKey, &models.User{ID: "u1"})
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	h.CreatePostHandler(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Errorf("expected 303, got %d", rr.Code)
	}
}