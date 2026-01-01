package handler

import (
	"net/http"

	"github.com/galihvsx/ginotes/internal/dto"
	"github.com/galihvsx/ginotes/internal/service"
	"github.com/galihvsx/ginotes/pkg/response"
	"github.com/gin-gonic/gin"
)

// UserHandler handles user endpoints
type UserHandler struct {
	userService service.UserService
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// GetProfile handles getting current user profile
// @Summary Get current user profile
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=dto.UserResponse}
// @Failure 401 {object} response.Response
// @Router /users/me [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.GetUint("user_id")

	result, err := h.userService.GetByID(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusNotFound, "User not found", nil)
		return
	}

	response.Success(c, http.StatusOK, "User profile retrieved", result)
}

// UpdateProfile handles updating current user profile
// @Summary Update current user profile
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateUserRequest true "Update request"
// @Success 200 {object} response.Response{data=dto.UserResponse}
// @Failure 400 {object} response.Response
// @Router /users/me [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	result, err := h.userService.Update(c.Request.Context(), userID, &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to update user", nil)
		return
	}

	response.Success(c, http.StatusOK, "User profile updated", result)
}

// DeleteProfile handles deleting current user account
// @Summary Delete current user account
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /users/me [delete]
func (h *UserHandler) DeleteProfile(c *gin.Context) {
	userID := c.GetUint("user_id")

	if err := h.userService.Delete(c.Request.Context(), userID); err != nil {
		response.Error(c, http.StatusInternalServerError, "Failed to delete user", nil)
		return
	}

	response.Success(c, http.StatusOK, "User account deleted", nil)
}
