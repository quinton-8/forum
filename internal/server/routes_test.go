package server

import (
	"database/sql"
	"forum/internal/database"
	"forum/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type mockDB struct {
	database.Service 
}

func (m *mockDB) Health() map[string]string { return map[string]string{"status": "up"} }
func (m *mockDB) Close() error              { return nil }
func (m *mockDB) InitDB() error             { return nil } // <-- Added this!
func (m *mockDB) GetDB() *sql.DB            { return nil }
func (m *mockDB) Exec(query string, args ...any) (sql.Result, error) { return nil, nil }

// Stubs
func (m *mockDB) CreateUser(e, u, p, f, s, mN string) error { return nil }
func (m *mockDB) GetUserByEmail(email string) (*models.User, error) { return nil, nil }
func (m *mockDB) GetUserByID(id string) (*models.User, error)      { return nil, nil }
func (m *mockDB) GetUserByOAuthID(p, oID string) (*models.User, error) { return nil, nil }
func (m *mockDB) CreateOAuthUser(e, u, f, s, p, oID string) error { return nil }
func (m *mockDB) UpdateUserProfile(uID, b, a string) error { return nil }
func (m *mockDB) UpdateUserRole(uID, r string) error         { return nil }
func (m *mockDB) GetAllUsers() ([]models.User, error)              { return nil, nil }
func (m *mockDB) CreateSession(uID string, exp time.Time) (string, error) { return "", nil }
func (m *mockDB) GetUserBySessionID(sID string) (*models.User, error) { return nil, nil }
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

func TestHandler(t *testing.T) {
	s := &Server{db: &mockDB{}}
	server := httptest.NewServer(s.RegisterRoutes())
	defer server.Close()

	resp, err := http.Get(server.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}