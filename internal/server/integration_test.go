package server

import (
	"forum/internal/database"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupTemplates(t *testing.T) {
	wd, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(wd, "ui/templates")); err == nil {
			err := os.Chdir(wd)
			if err != nil {
				t.Fatalf("failed to chdir: %v", err)
			}
			return
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			t.Fatal("could not find ui/templates")
		}
		wd = parent
	}
}

func TestFullFlowIntegration(t *testing.T) {
	setupTemplates(t)
	
	// Use a unique file for each test run to avoid conflicts
	dbPath := "integration_test.db"
	os.Setenv("BLUEPRINT_DB_URL", dbPath)
	defer os.Remove(dbPath)
	defer os.Remove(dbPath + "-shm")
	defer os.Remove(dbPath + "-wal")

	db := database.New()
	if err := db.InitDB(); err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	defer db.Close()

	s := &Server{db: db}
	ts := httptest.NewServer(s.RegisterRoutes())
	defer ts.Close()

	jar, _ := cookiejar.New(nil)
	client := &http.Client{
		Jar: jar,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// 1. Unauthenticated user views home page
	resp, err := client.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("Guest view home failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Guest view home: expected 200, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 2. Unauthenticated user tries to post (should fail/redirect)
	resp, err = client.PostForm(ts.URL+"/posts/create", url.Values{"title": {"X"}, "content": {"Y"}})
	if err != nil {
		t.Fatalf("Guest post failed: %v", err)
	}
	if resp.StatusCode != http.StatusSeeOther {
		t.Errorf("Guest post: expected redirect 303, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 3. Register
	regValues := url.Values{
		"email":      {"test@example.com"},
		"username":   {"testuser"},
		"password":   {"password123"},
		"first_name": {"Test"},
		"surname":    {"User"},
	}
	resp, err = client.PostForm(ts.URL+"/register", regValues)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if resp.StatusCode != http.StatusSeeOther {
		t.Errorf("Register: expected 303, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 4. Login
	loginValues := url.Values{
		"email":    {"test@example.com"},
		"password": {"password123"},
	}
	resp, err = client.PostForm(ts.URL+"/login", loginValues)
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if resp.StatusCode != http.StatusSeeOther {
		t.Errorf("Login: expected 303, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 5. Create Post
	postValues := url.Values{
		"title":      {"Integration Test Post"},
		"content":    {"This is a test content"},
		"categories": {"1"},
	}
	resp, err = client.PostForm(ts.URL+"/posts/create", postValues)
	if err != nil {
		t.Fatalf("Create Post failed: %v", err)
	}
	if resp.StatusCode != http.StatusSeeOther {
		t.Errorf("Create Post: expected 303, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	// 6. Verify Post appears
	client.CheckRedirect = nil // Follow redirects
	resp, err = client.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("Home Page view failed: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Home Page: expected 200, got %d", resp.StatusCode)
	}
	if !strings.Contains(string(body), "Integration Test Post") {
		t.Error("Home Page: did not find the created post title")
	}
}
