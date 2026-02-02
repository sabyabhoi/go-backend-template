package handlers

import (
	"database/sql"
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/sabyabhoi/backend-template/internal/api/middleware"
	"github.com/sabyabhoi/backend-template/internal/models"
	"github.com/sabyabhoi/backend-template/pkg/logger"
	"github.com/sabyabhoi/backend-template/pkg/response"
)

// UserHandler handles user management endpoints
type UserHandler struct {
	queries *models.Queries
	log     *logger.Logger
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(queries *models.Queries, log *logger.Logger) *UserHandler {
	return &UserHandler{
		queries: queries,
		log:     log.WithComponent("user-handler"),
	}
}

// UpdateProfileRequest represents the request body for updating a user profile
type UpdateProfileRequest struct {
	Name  *string `json:"name"`
	Email *string `json:"email" binding:"omitempty,email"`
}

// GetProfile returns the current user's profile
// GET /api/v1/users/me
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "")
		return
	}

	user, err := h.queries.GetUserByID(c.Request.Context(), int32(userID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.NotFound(c, "User not found")
			return
		}
		h.log.Error().Err(err).Int64("user_id", userID).Msg("Failed to get user")
		response.InternalServerError(c, "")
		return
	}

	response.Success(c, userToResponse(user))
}

// UpdateProfile updates the current user's profile
// PUT /api/v1/users/me
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "")
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// Get current user to use existing email if not provided
	currentUser, err := h.queries.GetUserByID(c.Request.Context(), int32(userID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.NotFound(c, "User not found")
			return
		}
		h.log.Error().Err(err).Int64("user_id", userID).Msg("Failed to get user")
		response.InternalServerError(c, "")
		return
	}

	// Build update parameters
	var name sql.NullString
	email := currentUser.Email // Use existing email by default

	if req.Name != nil {
		name = sql.NullString{String: *req.Name, Valid: true}
	}

	if req.Email != nil {
		// Check if email is already taken by another user
		existingUser, err := h.queries.GetUserByEmail(c.Request.Context(), *req.Email)
		if err == nil && int64(existingUser.ID) != userID {
			response.Conflict(c, "Email is already taken")
			return
		}
		email = *req.Email
	}

	// Update user
	user, err := h.queries.UpdateUserProfile(c.Request.Context(), models.UpdateUserProfileParams{
		ID:    int32(userID),
		Name:  name,
		Email: email,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.NotFound(c, "User not found")
			return
		}
		h.log.Error().Err(err).Int64("user_id", userID).Msg("Failed to update user")
		response.InternalServerError(c, "")
		return
	}

	h.log.Info().Int64("user_id", userID).Msg("User profile updated")

	response.Success(c, userToResponse(user))
}

// DeleteAccount deletes the current user's account
// DELETE /api/v1/users/me
func (h *UserHandler) DeleteAccount(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Unauthorized(c, "")
		return
	}

	if err := h.queries.DeleteUser(c.Request.Context(), int32(userID)); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.NotFound(c, "User not found")
			return
		}
		h.log.Error().Err(err).Int64("user_id", userID).Msg("Failed to delete user")
		response.InternalServerError(c, "")
		return
	}

	h.log.Info().Int64("user_id", userID).Msg("User account deleted")

	response.NoContent(c)
}
