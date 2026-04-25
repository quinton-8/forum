package handlers

import (
	"forum/internal/database"
)

type Handler struct {
	db database.Service
}
