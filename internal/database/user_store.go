package database

import (
	"database/sql"
	"fmt"
	"time"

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
	var googleID, githubID sql.NullString
	err := s.db.QueryRow(
		`SELECT id, email, username, password, google_id, github_id, role, created_at FROM users WHERE email = ?`, email,
	).Scan(&user.ID, &user.Email, &user.Username, &user.Password, &googleID, &githubID, &user.Role, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	user.GoogleID = googleID.String
	user.GitHubID = githubID.String
	return &user, nil
}

func (s *service) GetUserByID(id string) (*models.User, error) {
	var user models.User
	var googleID, githubID sql.NullString
	err := s.db.QueryRow(
		`SELECT id, first_name, surname, middle_name, email, username, bio, avatar, google_id, github_id, role, created_at FROM users WHERE id = ?`, id,
	).Scan(&user.ID, &user.FirstName, &user.Surname, &user.MiddleName, &user.Email, &user.Username, &user.Bio, &user.Avatar, &googleID, &githubID, &user.Role, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	user.GoogleID = googleID.String
	user.GitHubID = githubID.String
	return &user, nil
}

func (s *service) GetUserByOAuthID(provider, oauthID string) (*models.User, error) {
	var user models.User
	var googleID, githubID sql.NullString
	query := fmt.Sprintf(`SELECT id, email, username, google_id, github_id, role, created_at FROM users WHERE %s_id = ?`, provider)
	err := s.db.QueryRow(query, oauthID).Scan(&user.ID, &user.Email, &user.Username, &googleID, &githubID, &user.Role, &user.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user by oauth: %w", err)
	}

	user.GoogleID = googleID.String
	user.GitHubID = githubID.String
	return &user, nil
}

func (s *service) CreateOAuthUser(email, username, firstName, surname, provider, oauthID string) error {
	var exists int

	s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE email = ?`, email).Scan(&exists)
	if exists > 0 {
		// Update existing user with OAuth ID if emails match?
		// Or return error. For now, let's return error to avoid hijacking.
		return fmt.Errorf("email already registered")
	}

	userID := uuid.NewString()
	query := fmt.Sprintf(`INSERT INTO users (id, first_name, surname, email, username, %s_id) VALUES (?, ?, ?, ?, ?, ?)`, provider)
	_, err := s.db.Exec(query, userID, firstName, surname, email, username, oauthID)
	if err != nil {
		return fmt.Errorf("failed to create oauth user: %w", err)
	}

	return nil
}

func (s *service) UpdateUserProfile(userID, bio, avatar string) error {
	_, err := s.db.Exec(`UPDATE users SET bio = ?, avatar = ? WHERE id = ?`, bio, avatar, userID)
	if err != nil {
		return fmt.Errorf("failed to update profile: %w", err)
	}
	return nil
}

func (s *service) UpdateUserRole(userID, role string) error {
	_, err := s.db.Exec(`UPDATE users SET role = ? WHERE id = ?`, role, userID)
	if err != nil {
		return fmt.Errorf("failed to update role: %w", err)
	}
	return nil
}

func (s *service) GetAllUsers() ([]models.User, error) {
	rows, err := s.db.Query(`SELECT id, email, username, role, created_at FROM users`)
	if err != nil {
		return nil, fmt.Errorf("failed to get all users: %w", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Email, &u.Username, &u.Role, &u.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, u)
	}
	return users, nil
}

func (s *service) CreateSession(userID string, expiresAt time.Time) (string, error) {
	sessionID := uuid.NewString()
	_, err := s.db.Exec(
		`INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`,
		sessionID, userID, expiresAt,
	)
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}
	return sessionID, nil
}

func (s *service) GetUserBySessionID(sessionID string) (*models.User, error) {
	query := `
		SELECT u.id, u.first_name, u.surname, u.email, u.username, u.role, u.created_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.id = ? AND s.expires_at > CURRENT_TIMESTAMP
	`
	var u models.User
	err := s.db.QueryRow(query, sessionID).Scan(
		&u.ID, &u.FirstName, &u.Surname, &u.Email, &u.Username, &u.Role, &u.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user by session: %w", err)
	}
	return &u, nil
}

func (s *service) DeleteSession(sessionID string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE id = ?`, sessionID)
	return err
}

func (s *service) DeleteSessionsByUserID(userID string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}
