package auth

import (
	"context" // Package now used below
	"database/sql"
	"forum/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// mockDB implementation to satisfy database.Service
type mockDB struct {
	getUserBySessionIDFn func(sessionID string) (*models.User, error)
}

func (m *mockDB) GetUserBySessionID(sessionID string) (*models.User, error) {
	return m.getUserBySessionIDFn(sessionID)
}

// Satisfy the interface with empty stubs
func (m *mockDB) Health() map[string]string { return nil }
func (m *mockDB) Close() error              { return nil }
func (m *mockDB) InitDB() error             { return nil }
func (m *mockDB) GetDB() *sql.DB            { return nil }
func (m *mockDB) Exec(query string, args ...any) (sql.Result, error) { return nil, nil }
func (m *mockDB) CreateUser(e, u, p, f, s, mN string) error { return nil }
func (m *mockDB) GetUserByEmail(email string) (*models.User, error) { return nil, nil }
func (m *mockDB) GetUserByID(id string) (*models.User, error)      { return nil, nil }
func (m *mockDB) GetUserByOAuthID(p, oID string) (*models.User, error) { return nil, nil }
func (m *mockDB) CreateOAuthUser(e, u, f, s, p, oID string) error { return nil }
func (m *mockDB) UpdateUserProfile(uID, b, a string) error { return nil }
func (m *mockDB) UpdateUserRole(uID, r string) error         { return nil }
func (m *mockDB) GetAllUsers() ([]models.User, error)              { return nil, nil }
func (m *mockDB) CreateSession(uID string, exp time.Time) (string, error) { return "", nil }
func (m *mockDB) DeleteSession(sID string) error { return nil }
func (m *mockDB) CreatePost(uID, t, c, i string, cIDs []int) (int, error) { return 0, nil }
func (m *mockDB) GetAllPosts() ([]models.Post, error)                    { return nil, nil }
func (m *mockDB) GetPostByID(id int) (*models.Post, error)               { return nil, nil }
func (m *mockDB) GetPostsByUserID(uID string) ([]models.Post, error)  { return nil, nil }
func (m *mockDB) GetPostsByCategory(cID int) ([]models.Post, error) { return nil, nil }
func (m *mockDB) GetLikedPostsByUserID(uID string) ([]models.Post, error) { return nil, nil }
func (m *mockDB) GetAllCategories() ([]models.Category, error) { return nil, nil }
func (m *mockDB) UpdatePost(id int, t, c, i string, cIDs []int) error { return nil }
func (m *mockDB) DeletePost(id int) error                                          { return nil }
func (m *mockDB) CreateComment(pID int, uID string, content string) error     { return nil }
func (m *mockDB) GetCommentsByPostID(pID int) ([]models.Comment, error)         { return nil, nil }
func (m *mockDB) GetCommentByID(id int) (*models.Comment, error)                   { return nil, nil }
func (m *mockDB) UpdateComment(id int, content string) error                       { return nil }
func (m *mockDB) DeleteComment(id int) error                                       { return nil }
func (m *mockDB) TogglePostReaction(pID int, uID string, rType string) error { return nil }
func (m *mockDB) ToggleCommentReaction(cID int, uID string, rType string) error { return nil }
func (m *mockDB) CreateModeratorRequest(uID string) error                         { return nil }
func (m *mockDB) GetPendingModeratorRequests() ([]models.ModeratorRequest, error)    { return nil, nil }
func (m *mockDB) UpdateModeratorRequestStatus(rID int, status string) error     { return nil }
func (m *mockDB) CreateReport(rID string, pID, cID *int, reason string) error { return nil }
func (m *mockDB) GetPendingReports() ([]models.Report, error) { return nil, nil }
func (m *mockDB) UpdateReportStatus(rID int, status string) error { return nil }

func TestLoad(t *testing.T) {
	user := &models.User{ID: "u1", Username: "test"}
	mock := &mockDB{
		getUserBySessionIDFn: func(sessionID string) (*models.User, error) {
			if sessionID == "valid" {
				return user, nil
			}
			return nil, nil
		},
	}

	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    // We are checking if the middleware correctly injected the user
    val := r.Context().Value(models.UserContextKey)
    u, ok := val.(*models.User)
    
    // Explicitly use the 'context' package to create a dummy check
    _ = context.Background() 

    if r.Header.Get("X-Expect-User") == "true" {
        if !ok || u.ID != user.ID {
            t.Error("Expected user in context")
        }
    }
    })

	l := Load(mock, nextHandler)

	// Test with valid session
	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{Name: "session_id", Value: "valid"})
	req.Header.Set("X-Expect-User", "true")
	l.ServeHTTP(httptest.NewRecorder(), req)

	// Test with invalid session
	req = httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{Name: "session_id", Value: "invalid"})
	req.Header.Set("X-Expect-User", "false")
	l.ServeHTTP(httptest.NewRecorder(), req)
}
