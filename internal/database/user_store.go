package database

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"forum/internal/models"
	"time"
)

func (s *service) CreateUser(email, username, password string) error {
	query := `INSERT INTO users (email, username, password) VALUES (?, ?, ?)`
	_, err := s.db.Exec(query, email, username, password)
	return err
}

func (s *service) GetUserByEmail(email string) (*models.User, error) {
	query := `SELECT id, email, username, password, created_at FROM users WHERE email = ?`
	var user models.User
	err := s.db.QueryRow(query, email).Scan(&user.ID, &user.Email, &user.Username, &user.Password, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *service) GetUserByID(id int) (*models.User, error) {
	query := `SELECT id, email, username, password, created_at FROM users WHERE id = ?`
	var user models.User
	err := s.db.QueryRow(query, id).Scan(&user.ID, &user.Email, &user.Username, &user.Password, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *service) CreateSession(userID int, expiresAt time.Time) (string, error) {
	sessionID, err := generateSessionID()
	if err != nil {
		return "", err
	}
	query := `INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`
	_, err = s.db.Exec(query, sessionID, userID, expiresAt)
	if err != nil {
		return "", err
	}
	return sessionID, nil
}

func (s *service) GetSession(sessionID string) (*models.Session, error) {
	query := `SELECT id, user_id, expires_at FROM sessions WHERE id = ?`
	var session models.Session
	err := s.db.QueryRow(query, sessionID).Scan(&session.ID, &session.UserID, &session.ExpiresAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (s *service) DeleteSession(sessionID string) error {
	query := `DELETE FROM sessions WHERE id = ?`
	_, err := s.db.Exec(query, sessionID)
	return err
}

func (s *service) DeleteUserSessions(userID int) error {
	query := `DELETE FROM sessions WHERE user_id = ?`
	_, err := s.db.Exec(query, userID)
	return err
}

func generateSessionID() (string, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
