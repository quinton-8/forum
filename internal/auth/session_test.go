package auth

import (
    "database/sql"
    "forum/internal/models"
    "net/http"
    "net/http/httptest"
    "testing"

    _ "github.com/mattn/go-sqlite3"
)

func setupAuthDB(t *testing.T) *sql.DB {
    db, err := sql.Open("sqlite3", ":memory:")
    if err != nil {
        t.Fatalf("failed to open database: %v", err)
    }

    schema := `
    CREATE TABLE users (
        id TEXT PRIMARY KEY, 
        username TEXT, 
        email TEXT, 
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP
    );
    CREATE TABLE sessions (
        id TEXT PRIMARY KEY, 
        user_id TEXT REFERENCES users(id), 
        expires_at DATETIME
    );
    `
    _, err = db.Exec(schema)
    if err != nil {
        t.Fatalf("failed to create schema: %v", err)
    }
    return db
}

func TestLoadMiddleware(t *testing.T) {
    db := setupAuthDB(t)
    defer db.Close()

    userID := "u1"
    sessionID := "s1"
    _, err := db.Exec("INSERT INTO users (id, username, email) VALUES (?, ?, ?)",
        userID, "testuser", "test@test.com")
    if err != nil {
        t.Fatalf("failed to insert user: %v", err)
    }
    _, err = db.Exec("INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, DATETIME('now', '+1 hour'))",
        sessionID, userID)
    if err != nil {
        t.Fatalf("failed to insert session: %v", err)
    }

    handler := Load(db, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        user, ok := r.Context().Value(models.UserContextKey).(*models.User)
        if !ok {
            t.Error("user not found in context")
            return
        }
        if user.ID != userID {
            t.Errorf("expected user ID %s, got %s", userID, user.ID)
        }
    }))

    req := httptest.NewRequest("GET", "/", nil)
    req.AddCookie(&http.Cookie{Name: "session_id", Value: sessionID})
    rr := httptest.NewRecorder()

    handler.ServeHTTP(rr, req)
}
