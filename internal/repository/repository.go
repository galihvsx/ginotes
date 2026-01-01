package repository

import "gorm.io/gorm"

// Repository holds all repositories
type Repository struct {
	User UserRepository
	Note NoteRepository
}

// NewRepository creates a new repository instance
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		User: NewUserRepository(db),
		Note: NewNoteRepository(db),
	}
}
