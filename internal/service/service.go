package service

import (
	"github.com/galihvsx/ginotes/internal/config"
	"github.com/galihvsx/ginotes/internal/repository"
)

// Service holds all services
type Service struct {
	User UserService
	Note NoteService
	Auth AuthService
}

// NewService creates a new service instance
func NewService(repo *repository.Repository, cfg *config.Config) *Service {
	return &Service{
		User: NewUserService(repo.User),
		Note: NewNoteService(repo.Note),
		Auth: NewAuthService(repo.User, cfg),
	}
}
