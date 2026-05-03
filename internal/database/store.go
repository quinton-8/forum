// Package database
package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	"forum/internal/models"

	_ "github.com/mattn/go-sqlite3"
)

// Service represents a service that interacts with a database.
type Service interface {
	Health() map[string]string
	Close() error
	InitDB() error
	GetDB() *sql.DB

	CreateUser(email, username, password, firstName, surname, middleName string) error
	GetUserByEmail(email string) (*models.User, error)
	GetUserByID(id string) (*models.User, error)
	GetUserByOAuthID(provider, oauthID string) (*models.User, error)
	CreateOAuthUser(email, username, firstName, surname, provider, oauthID string) error
	UpdateUserProfile(userID, bio, avatar string) error
	UpdateUserRole(userID, role string) error
	GetAllUsers() ([]models.User, error)

	// Session-related methods
	CreateSession(userID string, expiresAt time.Time) (string, error)
	GetUserBySessionID(sessionID string) (*models.User, error)
	DeleteSession(sessionID string) error

	// Post-related methods
	CreatePost(userID string, title, content, imagePath string, categoryIDs []int) (int, error)
	GetAllPosts() ([]models.Post, error)
	GetPostByID(id int) (*models.Post, error)
	GetPostsByUserID(userID string) ([]models.Post, error)
	GetPostsByCategory(categoryID int) ([]models.Post, error)
	GetLikedPostsByUserID(userID string) ([]models.Post, error)
	GetAllCategories() ([]models.Category, error)
	UpdatePost(id int, title, content, imagePath string, categoryIDs []int) error
	DeletePost(id int) error

	// Comment-related methods
	CreateComment(postID int, userID string, content string) error
	GetCommentsByPostID(postID int) ([]models.Comment, error)
	GetCommentByID(id int) (*models.Comment, error)
	UpdateComment(id int, content string) error
	DeleteComment(id int) error

	// Reaction-related methods
	TogglePostReaction(postID int, userID string, reactionType string) error
	ToggleCommentReaction(commentID int, userID string, reactionType string) error

	// Moderation-related methods
	CreateModeratorRequest(userID string) error
	GetPendingModeratorRequests() ([]models.ModeratorRequest, error)
	UpdateModeratorRequestStatus(requestID int, status string) error

	CreateReport(reporterID string, postID, commentID *int, reason string) error
	GetPendingReports() ([]models.Report, error)
	UpdateReportStatus(reportID int, status string) error

	Exec(query string, args ...any) (sql.Result, error)
}

type service struct {
	db *sql.DB
}

var (
	dburl      = os.Getenv("BLUEPRINT_DB_URL")
	dbInstance *service
	once       sync.Once
)

func New() Service {
	once.Do(func() {
		if dburl == "" {
			dburl = "forum.db"
		}

		// SQLite optimizations for production:
		// WAL mode allows concurrent reads and writes.
		// busy_timeout prevents "database is locked" errors during peaks.
		// foreign_keys ensures data integrity.
		dsn := fmt.Sprintf("%s?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=1", dburl)

		db, err := sql.Open("sqlite3", dsn)
		if err != nil {
			log.Fatalf("Failed to open database: %v", err)
		}

		// Connection pooling settings
		db.SetMaxOpenConns(10)
		db.SetMaxIdleConns(10)
		db.SetConnMaxLifetime(time.Hour)

		dbInstance = &service{
			db: db,
		}
	})

	return dbInstance
}

// Health checks the health of the database connection by pinging the database.
func (s *service) Health() map[string]string {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	stats := make(map[string]string)

	// Ping the database
	err := s.db.PingContext(ctx)
	if err != nil {
		stats["status"] = "down"
		stats["error"] = fmt.Sprintf("db down: %v", err)
		return stats
	}

	// Database is up
	stats["status"] = "up"
	stats["message"] = "It's healthy"

	// Get database stats
	dbStats := s.db.Stats()
	stats["open_connections"] = strconv.Itoa(dbStats.OpenConnections)
	stats["in_use"] = strconv.Itoa(dbStats.InUse)
	stats["idle"] = strconv.Itoa(dbStats.Idle)
	stats["wait_count"] = strconv.FormatInt(dbStats.WaitCount, 10)
	stats["wait_duration"] = dbStats.WaitDuration.String()
	stats["max_idle_closed"] = strconv.FormatInt(dbStats.MaxIdleClosed, 10)
	stats["max_lifetime_closed"] = strconv.FormatInt(dbStats.MaxLifetimeClosed, 10)

	return stats
}

// Close closes the database connection.
func (s *service) Close() error {
	log.Printf("Disconnected from database: %s", dburl)
	return s.db.Close()
}

// GetDB returns the underlying *sql.DB connection.
func (s *service) GetDB() *sql.DB {
	return s.db
}

func (s *service) Exec(query string, args ...any) (sql.Result, error) {
    // Assuming your struct has a field named 'db' that holds the *sql.DB connection. 
    // If your field is named differently (e.g., 'DB' or 'connection'), change 's.db' to match.
    return s.db.Exec(query, args...)
}

