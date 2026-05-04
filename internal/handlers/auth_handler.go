package handlers

import (
	"forum/internal/database"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"strings"
	"time"
)

type AuthHandler struct {
	*Handler
}

func NewAuthHandler(db database.Service) *AuthHandler {
	return &AuthHandler{
		Handler: NewHandler(db),
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.Render(w, r, "register.page.tmpl", nil)

	case http.MethodPost:
		email := r.FormValue("email")
		username := r.FormValue("username")
		password := r.FormValue("password")
		firstName := r.FormValue("first_name")
		surname := r.FormValue("surname")

		if email == "" || username == "" || password == "" || firstName == "" || surname == "" {
			w.WriteHeader(http.StatusBadRequest)
            h.Render(w, r, "register.page.tmpl", &TemplateData{
                Error: "All fields are required.", // <-- Type your custom message here!
            })
			return
		}

		err := h.db.CreateUser(email, username, password, firstName, surname, "")
		if err != nil {
			if strings.Contains(err.Error(), "already registered") || strings.Contains(err.Error(), "already taken") {
				w.WriteHeader(http.StatusConflict)
			} else {
				w.WriteHeader(http.StatusInternalServerError)
			}
            h.Render(w, r, "register.page.tmpl", &TemplateData{
                Error: err.Error(),
            })
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.Render(w, r, "login.page.tmpl", nil)

	case http.MethodPost:
		email := r.FormValue("email")
		password := r.FormValue("password")

        if email == "" || password == "" {

             w.WriteHeader(http.StatusBadRequest)
           h.Render(w, r, "login.page.tmpl", &TemplateData{
               Error: "Please enter both your email and password.",
           })
           return
        }

		user, err := h.db.GetUserByEmail(email)
		if err != nil {
			if strings.Contains(err.Error(), "user not found") {
				w.WriteHeader(http.StatusUnauthorized)
				h.Render(w, r, "login.page.tmpl", &TemplateData{
					Error: "Invalid email or password.", 
				})
			} else {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
			w.WriteHeader(http.StatusUnauthorized)
            h.Render(w, r, "login.page.tmpl", &TemplateData{
                Error: "Invalid email or password.", 
            })
			return
		}
		// Delete any existing sessions for this user
		h.db.Exec(`DELETE FROM sessions WHERE user_id = ?`, user.ID)

		expiresAt := time.Now().Add(24 * time.Hour)
		sessionID, err := h.db.CreateSession(user.ID, expiresAt)
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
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

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("session_id")
	if err == nil {
		h.db.DeleteSession(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:    "session_id",
		Value:   "",
		MaxAge:  -1,
		Path:    "/",
		Expires: time.Unix(0, 0),
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
