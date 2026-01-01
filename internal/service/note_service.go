package service

import (
	"context"
	"errors"
	"math"

	"github.com/galihvsx/ginotes/internal/dto"
	"github.com/galihvsx/ginotes/internal/models"
	"github.com/galihvsx/ginotes/internal/repository"
)

var (
	ErrNoteNotFound   = errors.New("note not found")
	ErrNotAuthorized  = errors.New("not authorized to access this note")
)

// NoteService defines the interface for note business logic
type NoteService interface {
	Create(ctx context.Context, userID uint, req *dto.CreateNoteRequest) (*dto.NoteResponse, error)
	GetByID(ctx context.Context, userID, noteID uint) (*dto.NoteResponse, error)
	GetByUserID(ctx context.Context, userID uint, page, pageSize int) (*dto.NoteListResponse, error)
	Update(ctx context.Context, userID, noteID uint, req *dto.UpdateNoteRequest) (*dto.NoteResponse, error)
	Delete(ctx context.Context, userID, noteID uint) error
}

type noteService struct {
	noteRepo repository.NoteRepository
}

// NewNoteService creates a new note service
func NewNoteService(noteRepo repository.NoteRepository) NoteService {
	return &noteService{noteRepo: noteRepo}
}

func (s *noteService) Create(ctx context.Context, userID uint, req *dto.CreateNoteRequest) (*dto.NoteResponse, error) {
	note := &models.Note{
		Title:   req.Title,
		Content: req.Content,
		UserID:  userID,
	}

	if err := s.noteRepo.Create(ctx, note); err != nil {
		return nil, err
	}

	return s.toNoteResponse(note), nil
}

func (s *noteService) GetByID(ctx context.Context, userID, noteID uint) (*dto.NoteResponse, error) {
	note, err := s.noteRepo.FindByID(ctx, noteID)
	if err != nil {
		return nil, ErrNoteNotFound
	}

	if note.UserID != userID {
		return nil, ErrNotAuthorized
	}

	return s.toNoteResponse(note), nil
}

func (s *noteService) GetByUserID(ctx context.Context, userID uint, page, pageSize int) (*dto.NoteListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	notes, total, err := s.noteRepo.FindByUserID(ctx, userID, page, pageSize)
	if err != nil {
		return nil, err
	}

	var noteResponses []dto.NoteResponse
	for _, note := range notes {
		noteResponses = append(noteResponses, *s.toNoteResponse(&note))
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))

	return &dto.NoteListResponse{
		Notes:      noteResponses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

func (s *noteService) Update(ctx context.Context, userID, noteID uint, req *dto.UpdateNoteRequest) (*dto.NoteResponse, error) {
	note, err := s.noteRepo.FindByID(ctx, noteID)
	if err != nil {
		return nil, ErrNoteNotFound
	}

	if note.UserID != userID {
		return nil, ErrNotAuthorized
	}

	if req.Title != "" {
		note.Title = req.Title
	}
	if req.Content != "" {
		note.Content = req.Content
	}

	if err := s.noteRepo.Update(ctx, note); err != nil {
		return nil, err
	}

	return s.toNoteResponse(note), nil
}

func (s *noteService) Delete(ctx context.Context, userID, noteID uint) error {
	note, err := s.noteRepo.FindByID(ctx, noteID)
	if err != nil {
		return ErrNoteNotFound
	}

	if note.UserID != userID {
		return ErrNotAuthorized
	}

	return s.noteRepo.Delete(ctx, noteID)
}

func (s *noteService) toNoteResponse(note *models.Note) *dto.NoteResponse {
	return &dto.NoteResponse{
		ID:        note.ID,
		Title:     note.Title,
		Content:   note.Content,
		UserID:    note.UserID,
		CreatedAt: note.CreatedAt,
		UpdatedAt: note.UpdatedAt,
	}
}
