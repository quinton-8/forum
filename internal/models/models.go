package models

import "time"

type ContextKey string

const UserContextKey ContextKey = "user"

// NOTE (aloduor): Updated UserID fields to string to support Charity's 
// UUID implementation.

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

type Session struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Post struct {
	ID         int       `json:"id"`
	UserID     string    `json:"user_id"`
	Username   string    `json:"username"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	Likes      int       `json:"likes"`
	Dislikes   int       `json:"dislikes"`
	Categories []string  `json:"categories"`
	CreatedAt  time.Time `json:"created_at"`
	Comments   []Comment `json:"comments,omitempty"`
}

type Comment struct {
	ID        int       `json:"id"`
	PostID    int       `json:"post_id"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	Content   string    `json:"content"`
	Likes     int       `json:"likes"`
	Dislikes  int       `json:"dislikes"`
	CreatedAt time.Time `json:"created_at"`
}

type Reaction struct {
	UserID    string `json:"user_id"`
	PostID    int    `json:"post_id,omitempty"`
	CommentID int    `json:"comment_id,omitempty"`
	Type      string `json:"type"` // "like" or "dislike"
}
