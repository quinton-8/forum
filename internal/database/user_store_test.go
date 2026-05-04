package database

import (
	"testing"
)

func TestUserLifecycle(t *testing.T) {
	s := setupTestDB(t) // Reusing helper from post_store_test.go
	defer s.db.Close()

	// 1. Test Registration
	err := s.CreateUser("new@test.com", "tester", "pass123", "First", "Last", "")
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// 2. Test Duplicate Email
	err = s.CreateUser("new@test.com", "other", "pass", "A", "B", "")
	if err == nil || err.Error() != "email already registered" {
		t.Errorf("Expected email uniqueness error, got %v", err)
	}

	// 3. Test Retrieval
	user, err := s.GetUserByEmail("new@test.com")
	if err != nil || user.Username != "tester" {
		t.Errorf("Failed to retrieve correct user: %v", err)
	}
}
