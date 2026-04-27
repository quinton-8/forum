package models

import "time"

type User struct {
	ID        string
	Email     string
	Username  string
	Password  string
	CreatedAt time.Time
}

type Session struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
}

type Category struct {
	ID   int
	Name string
}

type Post struct {
	ID         int
	UserID     string
	Username   string
	Title      string
	Content    string
	Categories []Category
	Likes      int
	Dislikes   int
	CreatedAt  time.Time
}

type Comment struct {
	ID        int
	PostID    int
	UserID    string
	Username  string
	Content   string
	Likes     int
	Dislikes  int
	CreatedAt time.Time
}

type ContextKey string

const UserContextKey ContextKey = "user"
