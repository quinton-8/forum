package handlers

import (
	"forum/internal/database"
	"forum/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockStore struct {
	database.Service
	getAllPostFn 			func() ([]models.Post, error)
	getPostByIDFn  	 		func(id int) (*models.Post, error)
	createPostFn    		func(userID string, title, content string, categories []int) (int, error)
	togglePostReactionFn	func(postID int, userID string, reaction string)  error
}

func (m *mockStore) GetAllPosts() ([]models.Post, error) {
	return m.getAllPostFn()
}
func (m *mockStore) GetPostByID(id int) (*models.Post, error) {
	return m.getPostByIDFn(id)
}
func (m *mockStore) CreatPost(user string, title, content string, categories []int) (int, error) {
	return m.createPostFn(user, title, content, categories)
}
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

