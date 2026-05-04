package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestRegisterHandler_MissingFields(t *testing.T) {
	mock := &mockStore{} // Using the mock from post_handler_test.go
	h := NewAuthHandler(mock)

	data := url.Values{}
	data.Set("email", "test@example.com")
	// missing other fields

	req := httptest.NewRequest("POST", "/register", strings.NewReader(data.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()

	h.Register(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request for missing fields, got %d", rr.Code)
	}
}

func TestLogoutHandler(t *testing.T) {
	mock := &mockStore{}
	h := NewAuthHandler(mock)

	req := httptest.NewRequest("POST", "/logout", nil)
	req.AddCookie(&http.Cookie{Name: "session_id", Value: "active-session"})
	rr := httptest.NewRecorder()

	h.Logout(rr, req)

	if rr.Code != http.StatusSeeOther {
		t.Errorf("expected redirect to login, got %d", rr.Code)
	}
}
