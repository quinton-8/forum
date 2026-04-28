package handlers

import (
	"forum/internal/database"
	"forum/internal/models"
	"net/http/httptest"
	"testing"
)

type mockStore struct {
	database.Service
	getAllPostFn func() ([]models.Post, error)
}

func (m *mockStore) GetAllPosts() ([]models.Post, error) {
	return m.getAllPostFn()
}

func TestHomeHandler(t *testing.T) {
	
}
