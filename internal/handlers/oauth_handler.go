package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"forum/internal/database"
	"github.com/google/uuid"
)

type OAuthHandler struct {
	*Handler
}

func NewOAuthHandler(db database.Service) *OAuthHandler {
	return &OAuthHandler{
		Handler: NewHandler(db),
	}
}

type oauthConfig struct {
	ClientID     string
	ClientSecret string
	AuthURL      string
	TokenURL     string
	UserURL      string
	RedirectURL  string
	Scope        string
}

func (h *OAuthHandler) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	config := oauthConfig{
		ClientID:    os.Getenv("GOOGLE_CLIENT_ID"),
		AuthURL:     "https://accounts.google.com/o/oauth2/v2/auth",
		RedirectURL: os.Getenv("BASE_URL") + "/login/google/callback",
		Scope:       "https://www.googleapis.com/auth/userinfo.email https://www.googleapis.com/auth/userinfo.profile",
	}

	state := uuid.NewString()
	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Expires:  time.Now().Add(5 * time.Minute),
		HttpOnly: true,
		Path:     "/",
	})

	u := fmt.Sprintf("%s?client_id=%s&redirect_uri=%s&response_type=code&scope=%s&state=%s",
		config.AuthURL, config.ClientID, url.QueryEscape(config.RedirectURL), url.QueryEscape(config.Scope), state)

	http.Redirect(w, r, u, http.StatusTemporaryRedirect)
}

func (h *OAuthHandler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("oauth_state")
	if err != nil || cookie.Value != r.FormValue("state") {
		http.Error(w, "Invalid state", http.StatusBadRequest)
		return
	}

	code := r.FormValue("code")
	if code == "" {
		http.Error(w, "No code provided", http.StatusBadRequest)
		return
	}

	config := oauthConfig{
		ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		TokenURL:     "https://oauth2.googleapis.com/token",
		UserURL:      "https://www.googleapis.com/oauth2/v3/userinfo",
		RedirectURL:  os.Getenv("BASE_URL") + "/login/google/callback",
	}

	// Exchange code for token
	data := url.Values{
		"code":          {code},
		"client_id":     {config.ClientID},
		"client_secret": {config.ClientSecret},
		"redirect_uri":  {config.RedirectURL},
		"grant_type":    {"authorization_code"},
	}

	resp, err := http.PostForm(config.TokenURL, data)
	if err != nil {
		http.Error(w, "Failed to exchange token", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var tokenResp struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		http.Error(w, "Failed to decode token", http.StatusInternalServerError)
		return
	}

	// Get user info
	req, _ := http.NewRequest("GET", config.UserURL, nil)
	req.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var userInfo struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		GivenName     string `json:"given_name"`
		FamilyName    string `json:"family_name"`
		Picture       string `json:"picture"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		http.Error(w, "Failed to decode user info", http.StatusInternalServerError)
		return
	}

	h.handleOAuthUser(w, r, userInfo.Email, userInfo.GivenName, userInfo.FamilyName, "google", userInfo.Sub)
}

func (h *OAuthHandler) GitHubLogin(w http.ResponseWriter, r *http.Request) {
	config := oauthConfig{
		ClientID:    os.Getenv("GITHUB_CLIENT_ID"),
		AuthURL:     "https://github.com/login/oauth/authorize",
		RedirectURL: os.Getenv("BASE_URL") + "/login/github/callback",
		Scope:       "user:email",
	}

	state := uuid.NewString()
	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Expires:  time.Now().Add(5 * time.Minute),
		HttpOnly: true,
		Path:     "/",
	})

	u := fmt.Sprintf("%s?client_id=%s&redirect_uri=%s&scope=%s&state=%s",
		config.AuthURL, config.ClientID, url.QueryEscape(config.RedirectURL), url.QueryEscape(config.Scope), state)

	http.Redirect(w, r, u, http.StatusTemporaryRedirect)
}

func (h *OAuthHandler) GitHubCallback(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("oauth_state")
	if err != nil || cookie.Value != r.FormValue("state") {
		http.Error(w, "Invalid state", http.StatusBadRequest)
		return
	}

	code := r.FormValue("code")
	config := oauthConfig{
		ClientID:     os.Getenv("GITHUB_CLIENT_ID"),
		ClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
		TokenURL:     "https://github.com/login/oauth/access_token",
		UserURL:      "https://api.github.com/user",
	}

	data := url.Values{
		"code":          {code},
		"client_id":     {config.ClientID},
		"client_secret": {config.ClientSecret},
	}

	req, _ := http.NewRequest("POST", config.TokenURL, strings.NewReader(data.Encode()))
	req.Header.Set("Accept", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, "Failed to get token", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var tokenResp struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		http.Error(w, "Failed to decode token response", http.StatusInternalServerError)
		return
	}

	// Get user info
	req, _ = http.NewRequest("GET", config.UserURL, nil)
	req.Header.Set("Authorization", "token "+tokenResp.AccessToken)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var userInfo struct {
		ID    int    `json:"id"`
		Login string `json:"login"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		http.Error(w, "Failed to decode user info", http.StatusInternalServerError)
		return
	}

	// GitHub might return empty email if not public. Need to fetch emails specifically.
	if userInfo.Email == "" {
		req, _ = http.NewRequest("GET", "https://api.github.com/user/emails", nil)
		req.Header.Set("Authorization", "token "+tokenResp.AccessToken)
		resp, err = http.DefaultClient.Do(req)
		if err != nil {
			http.Error(w, "Failed to get user emails", http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		var emails []struct {
			Email   string `json:"email"`
			Primary bool   `json:"primary"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&emails); err != nil {
			http.Error(w, "Failed to decode user emails", http.StatusInternalServerError)
			return
		}
		for _, e := range emails {
			if e.Primary {
				userInfo.Email = e.Email
				break
			}
		}
	}

	firstName := userInfo.Name
	if firstName == "" {
		firstName = userInfo.Login
	}

	h.handleOAuthUser(w, r, userInfo.Email, firstName, "", "github", fmt.Sprint(userInfo.ID))
}

func (h *OAuthHandler) handleOAuthUser(w http.ResponseWriter, r *http.Request, email, firstName, surname, provider, oauthID string) {
	user, err := h.db.GetUserByOAuthID(provider, oauthID)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	if user == nil {
		// Check if email already exists
		existing, _ := h.db.GetUserByEmail(email)
		if existing != nil {
			// Link OAuth? For now, just error or redirect to login with message.
			// The spec says "standard registration... email and username uniqueness check".
			// Linking is safer but complex. Let's just create if not exists.
			http.Error(w, "Email already linked to another account. Please login with password.", http.StatusConflict)
			return
		}

		// Create user
		username := email // Default username to email or part of it
		if provider == "github" {
			// GitHub usually has a login
			// But I passed userInfo.Login as firstName above? No, I passed it as firstName if Name is empty.
			// Let's use a smarter username generation if needed.
		}
		
		err = h.db.CreateOAuthUser(email, username, firstName, surname, provider, oauthID)
		if err != nil {
			http.Error(w, "Failed to create user", http.StatusInternalServerError)
			return
		}
		user, err = h.db.GetUserByOAuthID(provider, oauthID)
		if err != nil || user == nil {
			http.Error(w, "Failed to retrieve user after creation", http.StatusInternalServerError)
			return
		}
	}

	// Create session
	expiresAt := time.Now().Add(24 * time.Hour)
	sessionID, err := h.db.CreateSession(user.ID, expiresAt)
	if err != nil {
		http.Error(w, "Failed to create session", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Expires:  expiresAt,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
