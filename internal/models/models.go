package models

import "time"

type User struct {
    ID         string
    FirstName  string
    Surname    string
    MiddleName string
    Email      string
    Username   string
    Password   string
    GoogleID   string
    GitHubID   string
    Bio        string
    Avatar     string
    Role       string
    CreatedAt  time.Time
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
	ID           int
	UserID       string
	Username     string
	AuthorAvatar string
	Title        string
	Content      string
	ImagePath    string
	Categories   []string
	Comments     []Comment
	Likes        int
	Dislikes     int
	CreatedAt    time.Time
}

type Comment struct {
	ID           int
	PostID       int
	UserID       string
	Username     string
	AuthorAvatar string
	Content      string
	Likes        int
	Dislikes     int
	CreatedAt    time.Time
}

type ModeratorRequest struct {
	ID        int
	UserID    string
	Username  string
	Status    string
	CreatedAt time.Time
}

type Report struct {
	ID          int
	ReporterID  string
	Reporter    string
	PostID      *int
	CommentID   *int
	Reason      string
	Status      string
	CreatedAt   time.Time
}

type ContextKey string

const UserContextKey ContextKey = "user"
