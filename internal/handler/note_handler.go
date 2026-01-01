package handler

import (
	"net/http"
	"strconv"

	"github.com/galihvsx/ginotes/internal/dto"
	"github.com/galihvsx/ginotes/internal/service"
	"github.com/galihvsx/ginotes/pkg/response"
	"github.com/gin-gonic/gin"
)

// NoteHandler handles note endpoints
type NoteHandler struct {
	noteService service.NoteService
}

// NewNoteHandler creates a new note handler
func NewNoteHandler(noteService service.NoteService) *NoteHandler {
	return &NoteHandler{noteService: noteService}
}

// Create handles creating a new note
// @Summary Create a new note
// @Tags notes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateNoteRequest true "Create note request"
// @Success 201 {object} response.Response{data=dto.NoteResponse}
// @Failure 400 {object} response.Response
// @Router /notes [post]
func (h *NoteHandler) Create(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req dto.CreateNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	result, err := h.noteService.Create(c.Request.Context(), userID, &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to create note", nil)
		return
	}

	response.Success(c, http.StatusCreated, "Note created successfully", result)
}

// GetByID handles getting a note by ID
// @Summary Get a note by ID
// @Tags notes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Note ID"
// @Success 200 {object} response.Response{data=dto.NoteResponse}
// @Failure 404 {object} response.Response
// @Router /notes/{id} [get]
func (h *NoteHandler) GetByID(c *gin.Context) {
	userID := c.GetUint("user_id")
	noteID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid note ID", nil)
		return
	}

	result, err := h.noteService.GetByID(c.Request.Context(), userID, uint(noteID))
	if err != nil {
		if err == service.ErrNoteNotFound {
			response.Error(c, http.StatusNotFound, "Note not found", nil)
			return
		}
		if err == service.ErrNotAuthorized {
			response.Error(c, http.StatusForbidden, "Not authorized to access this note", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to get note", nil)
		return
	}

	response.Success(c, http.StatusOK, "Note retrieved", result)
}

// List handles listing notes for current user
// @Summary List notes for current user
// @Tags notes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(10)
// @Success 200 {object} response.Response{data=dto.NoteListResponse}
// @Router /notes [get]
func (h *NoteHandler) List(c *gin.Context) {
	userID := c.GetUint("user_id")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	result, err := h.noteService.GetByUserID(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to list notes", nil)
		return
	}

	response.Success(c, http.StatusOK, "Notes retrieved", result)
}

// Update handles updating a note
// @Summary Update a note
// @Tags notes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Note ID"
// @Param request body dto.UpdateNoteRequest true "Update note request"
// @Success 200 {object} response.Response{data=dto.NoteResponse}
// @Failure 400,404 {object} response.Response
// @Router /notes/{id} [put]
func (h *NoteHandler) Update(c *gin.Context) {
	userID := c.GetUint("user_id")
	noteID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid note ID", nil)
		return
	}

	var req dto.UpdateNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	result, err := h.noteService.Update(c.Request.Context(), userID, uint(noteID), &req)
	if err != nil {
		if err == service.ErrNoteNotFound {
			response.Error(c, http.StatusNotFound, "Note not found", nil)
			return
		}
		if err == service.ErrNotAuthorized {
			response.Error(c, http.StatusForbidden, "Not authorized to update this note", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to update note", nil)
		return
	}

	response.Success(c, http.StatusOK, "Note updated", result)
}

// Delete handles deleting a note
// @Summary Delete a note
// @Tags notes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Note ID"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Response
// @Router /notes/{id} [delete]
func (h *NoteHandler) Delete(c *gin.Context) {
	userID := c.GetUint("user_id")
	noteID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid note ID", nil)
		return
	}

	if err := h.noteService.Delete(c.Request.Context(), userID, uint(noteID)); err != nil {
		if err == service.ErrNoteNotFound {
			response.Error(c, http.StatusNotFound, "Note not found", nil)
			return
		}
		if err == service.ErrNotAuthorized {
			response.Error(c, http.StatusForbidden, "Not authorized to delete this note", nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, "Failed to delete note", nil)
		return
	}

	response.Success(c, http.StatusOK, "Note deleted", nil)
}
