package handlers

import (
	"context"
	"forum/internal/database"
	"forum/internal/models"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type mockStore struct {
	database.Service
	getAllPostFn         func() ([]models.Post, error)
	getPostByIDFn        func(id int) (*models.Post, error)
	createPostFn         func(userID string, title, content string, categories []int) (int, error)
	togglePostReactionFn func(postID int, userID string, reaction string) error
}

func (m *mockStore) GetAllPosts() ([]models.Post, error) {
	return m.getAllPostFn()
}
func (m *mockStore) GetPostByID(id int) (*models.Post, error) {
	return m.getPostByIDFn(id)
}
func (m *mockStore) CreatePost(user string, title, content string, categories []int) (int, error) {
	return m.createPostFn(user, title, content, categories)
}

func (m *mockStore) GetPostsByUserID(userID string) ([]models.Post, error) { return nil, nil }
func (m *mockStore) GetPostsByCategory(categoryID int) ([]models.Post, error) { return nil, nil }
func (m *mockStore) GetLikedPostsByUserID(userID string) ([]models.Post, error) { return nil, nil }
func (m *mockStore) GetAllCategories() ([]models.Category, error) { return nil, nil }
func (m *mockStore) CreateComment(postID int, userID string, content string) error { return nil }
func (m *mockStore) GetCommentsByPostID(postID int) ([]models.Comment, error) { return nil, nil }
func (m *mockStore) ToggleCommentReaction(commentID int, userID string, reactionType string) error { return nil }
func (m *mockStore) Health() map[string]string { return nil }
func (m *mockStore) Close() error { return nil }
func (m *mockStore) InitDB() error { return nil }
func (m *mockStore) CreateUser(email, username, password, firstName, surname, middleName string) error { return nil }
func (m *mockStore) GetUserByEmail(email string) (*models.User, error) { return nil, nil }
func (m *mockStore) GetUserByID(id string) (*models.User, error) { return nil, nil }

func (m *mockStore) TogglePostReaction(postID int, userId string, reactiontype string) error {
	return m.togglePostReactionFn(postID, userId, reactiontype)
}
func TestHomeHandler(t *testing.T) {
	mock := &mockStore{
		getAllPostFn: func() ([]models.Post, error) {
			return []models.Post{
				{ID: 1, Title: "Test Post"},
			}, nil
		},
	}

	h := &Handler{db: mock}
	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	h.HomeHandler(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}

func TestPostDetailHandler(t *testing.T) {
	mock := &mockStore{
		getPostByIDFn: func(id int) (*models.Post, error) {
			if id == 1 {
				return &models.Post{ID: 1, Title: "Specific Post"}, nil
			}
			return nil, nil // Simulate Not Found
		},
	}
	h := &Handler{db: mock}

	t.Run("Success", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/posts/1", nil)
		rr := httptest.NewRecorder()
		h.PostDetailHandler(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", rr.Code)
		}
	})

	t.Run("NotFound", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/posts/999", nil)
		rr := httptest.NewRecorder()
		h.PostDetailHandler(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Errorf("expected 404, got %d", rr.Code)
		}
	})
}

func TestCreatePostHandler(t *testing.T) {
	mock := &mockStore{
		createPostFn: func(userID string, title, content string, cats []int) (int,
			error) {
			return 1, nil
		},
	}
	h := &Handler{db: mock}

	// Prepare form data
	values := url.Values{}
	values.Add("title", "New Post")
	values.Add("content", "Some content")
	values.Add("categories", "1")

	req := httptest.NewRequest("POST", "/posts/create",
		strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// IMPORTANT: Inject mock user into context
	user := &models.User{ID: "user-123"}
	ctx := context.WithValue(req.Context(), models.UserContextKey, user)
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	h.CreatePostHandler(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Errorf("expected redirect 303, got %d", rr.Code)
	}
}

func TestReactionHandler(t *testing.T) {
	var capturedReaction string
	mock := &mockStore{
		togglePostReactionFn: func(postID int, userID string, reaction string) error {
			capturedReaction = reaction
			return nil
		},
	}
	h := &Handler{db: mock}

	values := url.Values{}
	values.Add("post_id", "1")
	values.Add("type", "like")

	req := httptest.NewRequest("POST", "/react", strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Inject user
	ctx := context.WithValue(req.Context(), models.UserContextKey, &models.User{ID: "u1"})
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	h.ReactionHandler(rr, req)

	if capturedReaction != "like" {
		t.Errorf("expected reaction 'like' to be passed to DB, got %s",
			capturedReaction)
	}
}
