package handlers

import (
	"forum/internal/database"
	"net/http"
	"strconv"
)

type AdminHandler struct {
	*Handler
}

func NewAdminHandler(db database.Service) *AdminHandler {
	return &AdminHandler{
		Handler: NewHandler(db),
	}
}

func (h *AdminHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	users, err := h.db.GetAllUsers()
	if err != nil {
		http.Error(w, "Failed to load users", http.StatusInternalServerError)
		return
	}

	requests, err := h.db.GetPendingModeratorRequests()
	if err != nil {
		http.Error(w, "Failed to load requests", http.StatusInternalServerError)
		return
	}

	reports, err := h.db.GetPendingReports()
	if err != nil {
		http.Error(w, "Failed to load reports", http.StatusInternalServerError)
		return
	}

	h.Render(w, r, "admin_dashboard.page.tmpl", &TemplateData{
		Users:             users,
		ModeratorRequests: requests,
		Reports:           reports,
	})
}

func (h *AdminHandler) UpdateModeratorRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	requestID, _ := strconv.Atoi(r.FormValue("request_id"))
	status := r.FormValue("status")

	if requestID == 0 || status == "" {
		http.Error(w, "Request ID and status are required", http.StatusBadRequest)
		return
	}

	err := h.db.UpdateModeratorRequestStatus(requestID, status)
	if err != nil {
		http.Error(w, "Failed to update request", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *AdminHandler) UpdateReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	reportID, _ := strconv.Atoi(r.FormValue("report_id"))
	status := r.FormValue("status")

	if reportID == 0 || status == "" {
		http.Error(w, "Report ID and status are required", http.StatusBadRequest)
		return
	}

	err := h.db.UpdateReportStatus(reportID, status)
	if err != nil {
		http.Error(w, "Failed to update report", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *AdminHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := r.FormValue("user_id")
	role := r.FormValue("role")

	if userID == "" || role == "" {
		http.Error(w, "User ID and role are required", http.StatusBadRequest)
		return
	}

	err := h.db.UpdateUserRole(userID, role)
	if err != nil {
		http.Error(w, "Failed to update role", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}
