package database

import (
	"database/sql"
	"fmt"
)

func migrate(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
    id          TEXT PRIMARY KEY,
    first_name  TEXT NOT NULL,
    surname     TEXT NOT NULL,
    middle_name TEXT,
    email       TEXT UNIQUE NOT NULL,
    username    TEXT UNIQUE NOT NULL,
    password    TEXT NOT NULL,
    bio         TEXT,
    avatar      TEXT,
    role        TEXT NOT NULL DEFAULT 'user',
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS sessions (
		id         TEXT PRIMARY KEY,
		user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		expires_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS categories (
		id   INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE NOT NULL
	);

	CREATE TABLE IF NOT EXISTS posts (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		title      TEXT NOT NULL,
		content    TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS post_categories (
		post_id     INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
		category_id INTEGER NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
		PRIMARY KEY (post_id, category_id)
	);

	CREATE TABLE IF NOT EXISTS comments (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id    INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
		user_id    TEXT    NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		content    TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS post_reactions (
		post_id INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
		user_id TEXT    NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		type    TEXT    NOT NULL CHECK(type IN ('like','dislike')),
		PRIMARY KEY (post_id, user_id)
	);

	CREATE TABLE IF NOT EXISTS comment_reactions (
		comment_id INTEGER NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
		user_id    TEXT    NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		type       TEXT    NOT NULL CHECK(type IN ('like','dislike')),
		PRIMARY KEY (comment_id, user_id)
	);

	CREATE TABLE IF NOT EXISTS moderator_requests (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		status      TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending', 'approved', 'rejected')),
		created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS reports (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		reporter_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		post_id     INTEGER REFERENCES posts(id) ON DELETE CASCADE,
		comment_id  INTEGER REFERENCES comments(id) ON DELETE CASCADE,
		reason      TEXT NOT NULL,
		status      TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending', 'resolved', 'dismissed')),
		created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
		CHECK ((post_id IS NOT NULL AND comment_id IS NULL) OR (post_id IS NULL AND comment_id IS NOT NULL))
	);`

	_, err := db.Exec(schema)
	return err
}

func seed(db *sql.DB) error {
	var count int
	db.QueryRow(`SELECT COUNT(*) FROM categories`).Scan(&count)
	if count > 0 {
		return nil
	}
	categories := []string{
		"Technology", "Sports", "Gaming",
		"Science", "Music", "Movies", "General",
	}
	for _, name := range categories {
		if _, err := db.Exec(`INSERT INTO categories (name) VALUES (?)`, name); err != nil {
			return fmt.Errorf("seed category %q: %w", name, err)
		}
	}
	return nil
}
func (s *service) InitDB() error {
	if err := migrate(s.db); err != nil {
		return err
	}
	return seed(s.db)
}
