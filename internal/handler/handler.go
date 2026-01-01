package handler

import "github.com/galihvsx/ginotes/internal/service"

// Handler holds all handlers
type Handler struct {
	Auth *AuthHandler
	User *UserHandler
	Note *NoteHandler
}

// NewHandler creates a new handler instance
func NewHandler(svc *service.Service) *Handler {
	return &Handler{
		Auth: NewAuthHandler(svc.Auth),
		User: NewUserHandler(svc.User),
		Note: NewNoteHandler(svc.Note),
	}
}
