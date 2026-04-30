package database

import (
    "database/sql"
    "testing"

    _ "github.com/mattn/go-sqlite3"
)

func setupTestDB(t *testing.T) *service {
    db, err := sql.Open("sqlite3", "file:test.db?mode=memory&cache=shared")
    if err != nil {
        t.Fatalf("failed to open database: %v", err)
    }

    err = migrate(db)
    if err != nil {
        t.Fatalf("failed to migrate database: %v", err)
    }

    err = seed(db)
    if err != nil {
        t.Fatalf("failed to seed database: %v", err)
    }

    return &service{db: db}
}

func TestCreatePost(t *testing.T) {
    s := setupTestDB(t)
    defer s.db.Close()

    // Create a user first
    userID := "user-1"
    _, err := s.db.Exec(`INSERT INTO users (id, first_name, surname, email, username, password) VALUES (?, ?, ?, ?, ?, ?)`,
        userID, "John", "Doe", "john@example.com", "johndoe", "hashedpassword")
    if err != nil {
        t.Fatalf("failed to create user: %v", err)
    }

    postID, err := s.CreatePost(userID, "Test Title", "Test Content", "", []int{1, 2})
    if err != nil {
        t.Errorf("CreatePost failed: %v", err)
    }

    if postID <= 0 {
        t.Errorf("expected positive post ID, got %d", postID)
    }
}

func TestGetAllPosts(t *testing.T) {
    s := setupTestDB(t)
    defer s.db.Close()

    userID := "user-1"
    _, err := s.db.Exec(`INSERT INTO users (id, first_name, surname, email, username, password) VALUES (?, ?, ?, ?, ?, ?)`,
        userID, "John", "Doe", "john@example.com", "johndoe", "hashedpassword")
    if err != nil {
        t.Fatalf("failed to create user: %v", err)
    }
    
    _, err = s.CreatePost(userID, "Post 1", "Content 1", "", []int{1})
    if err != nil {
        t.Fatalf("failed to create post 1: %v", err)
    }
    _, err = s.CreatePost(userID, "Post 2", "Content 2", "", []int{2})
    if err != nil {
        t.Fatalf("failed to create post 2: %v", err)
    }

    posts, err := s.GetAllPosts()
    if err != nil {
        t.Errorf("GetAllPosts failed: %v", err)
    }

    if len(posts) != 2 {
        t.Errorf("expected 2 posts, got %d", len(posts))
    }
}

func TestTogglePostReaction(t *testing.T) {
    s := setupTestDB(t)
    defer s.db.Close()

    userID := "user-1"
    _, err := s.db.Exec(`INSERT INTO users (id, first_name, surname, email, username, password) VALUES (?, ?, ?, ?, ?, ?)`,
        userID, "John", "Doe", "john@example.com", "johndoe", "hashedpassword")
    if err != nil {
        t.Fatalf("failed to create user: %v", err)
    }
    
    postID, err := s.CreatePost(userID, "Title", "Content", "", []int{1})
    if err != nil {
        t.Fatalf("failed to create post: %v", err)
    }

    // Like
    err = s.TogglePostReaction(postID, userID, "like")
    if err != nil {
        t.Errorf("TogglePostReaction (like) failed: %v", err)
    }

    post, err := s.GetPostByID(postID)
    if err != nil {
        t.Fatalf("GetPostByID failed: %v", err)
    }
    if post == nil {
        t.Fatal("expected post, got nil")
    }
    if post.Likes != 1 {
        t.Errorf("expected 1 like, got %d", post.Likes)
    }

    // Unlike (toggle)
    err = s.TogglePostReaction(postID, userID, "like")
    if err != nil {
        t.Errorf("TogglePostReaction (unlike) failed: %v", err)
    }
    post, err = s.GetPostByID(postID)
    if err != nil {
        t.Fatalf("GetPostByID failed: %v", err)
    }
    if post == nil {
        t.Fatal("expected post, got nil")
    }
    if post.Likes != 0 {
        t.Errorf("expected 0 likes after toggle, got %d", post.Likes)
    }
}