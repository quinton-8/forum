package database

import (
	"database/sql"
	"fmt"

	"forum/internal/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func (s *service) CreateUser(email, username, password, firstName, surname, middleName string) error {
	var exists int

	s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE email = ?`, email).Scan(&exists)
	if exists > 0 {
		return fmt.Errorf("email already registered")
	}

	s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, username).Scan(&exists)
	if exists > 0 {
		return fmt.Errorf("username already taken")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	userID := uuid.NewString()
	_, err = s.db.Exec(
		`INSERT INTO users (id, first_name, surname, middle_name, email, username, password) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		userID, firstName, surname, middleName, email, username, string(hash),
	)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (s *service) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(
		`SELECT id, email, username, password, created_at FROM users WHERE email = ?`, email,
	).Scan(&user.ID, &user.Email, &user.Username, &user.Password, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

func (s *service) GetUserByID(id string) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(
		`SELECT id, first_name, surname, middle_name, email, username, bio, avatar, created_at FROM users WHERE id = ?`, id,
	).Scan(&user.ID, &user.FirstName, &user.Surname, &user.MiddleName, &user.Email, &user.Username, &user.Bio, &user.Avatar, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

func (s *service) UpdateUserBio(userID, bio string) error {
	_, err := s.db.Exec(`UPDATE users SET bio = ? WHERE id = ?`, bio, userID)
	if err != nil {
		return fmt.Errorf("failed to update bio: %w", err)
	}
	return nil
}
