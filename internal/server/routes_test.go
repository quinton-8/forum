package server

import (
	"forum/internal/database"
	"forum/internal/models"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"database/sql"
)

type mockDB struct {
	database.Service
}

func (m *mockDB) Health() map[string]string {
	return map[string]string{"status": "up"}
}
func (m *mockDB) Close() error              { return nil }
func (m *mockDB) InitDB() error             { return nil }
func (m *mockDB) GetDB() *sql.DB            { return nil }
func (m *mockDB) CreateUser(email, username, password, firstName, surname, middleName string) error {
	return nil
}
func (m *mockDB) GetUserByEmail(email string) (*models.User, error) { return nil, nil }
func (m *mockDB) GetUserByID(id string) (*models.User, error)      { return nil, nil }
func (m *mockDB) GetUserByOAuthID(provider, oauthID string) (*models.User, error) { return nil, nil }
func (m *mockDB) CreateOAuthUser(email, username, firstName, surname, provider, oauthID string) error {
	return nil
}
func (m *mockDB) UpdateUserProfile(userID, bio, avatar string) error { return nil }
func (m *mockDB) UpdateUserRole(userID, role string) error         { return nil }
func (m *mockDB) GetAllUsers() ([]models.User, error)              { return nil, nil }
func (m *mockDB) CreateSession(userID string, expiresAt time.Time) (string, error) {
	return "", nil
}
func (m *mockDB) GetUserBySessionID(sessionID string) (*models.User, error) { return nil, nil }
func (m *mockDB) DeleteSession(sessionID string) error                     { return nil }
func (m *mockDB) DeleteSessionsByUserID(userID string) error                { return nil }
func (m *mockDB) CreatePost(userID, title, content, imagePath string, categoryIDs []int) (int, error) {
	return 0, nil
}
func (m *mockDB) GetAllPosts() ([]models.Post, error)                    { return nil, nil }
func (m *mockDB) GetPostByID(id int) (*models.Post, error)               { return nil, nil }
func (m *mockDB) GetPostsByUserID(userID string) ([]models.Post, error)  { return nil, nil }
func (m *mockDB) GetPostsByCategory(categoryID int) ([]models.Post, error) { return nil, nil }
func (m *mockDB) GetLikedPostsByUserID(userID string) ([]models.Post, error) {
	return nil, nil
}
func (m *mockDB) GetAllCategories() ([]models.Category, error) { return nil, nil }
func (m *mockDB) UpdatePost(id int, title, content, imagePath string, categoryIDs []int) error {
	return nil
}
func (m *mockDB) DeletePost(id int) error                                          { return nil }
func (m *mockDB) CreateComment(postID int, userID string, content string) error     { return nil }
func (m *mockDB) GetCommentsByPostID(postID int) ([]models.Comment, error)         { return nil, nil }
func (m *mockDB) GetCommentByID(id int) (*models.Comment, error)                   { return nil, nil }
func (m *mockDB) UpdateComment(id int, content string) error                       { return nil }
func (m *mockDB) DeleteComment(id int) error                                       { return nil }
func (m *mockDB) TogglePostReaction(postID int, userID string, reactionType string) error {
	return nil
}
func (m *mockDB) ToggleCommentReaction(commentID int, userID string, reactionType string) error {
	return nil
}
func (m *mockDB) CreateModeratorRequest(userID string) error                         { return nil }
func (m *mockDB) GetPendingModeratorRequests() ([]models.ModeratorRequest, error)    { return nil, nil }
func (m *mockDB) UpdateModeratorRequestStatus(requestID int, status string) error     { return nil }
func (m *mockDB) CreateReport(reporterID string, postID, commentID *int, reason string) error {
	return nil
}
func (m *mockDB) GetPendingReports() ([]models.Report, error) { return nil, nil }
func (m *mockDB) UpdateReportStatus(reportID int, status string) error {
	return nil
}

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
