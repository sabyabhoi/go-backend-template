package handlers

import (
	"database/sql"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/sabyabhoi/backend-template/internal/auth"
	"github.com/sabyabhoi/backend-template/internal/models"
	"github.com/sabyabhoi/backend-template/pkg/logger"
	"github.com/sabyabhoi/backend-template/pkg/response"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	queries    *models.Queries
	jwtService *auth.JWTService
	log        *logger.Logger
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(queries *models.Queries, jwtService *auth.JWTService, log *logger.Logger) *AuthHandler {
	return &AuthHandler{
		queries:    queries,
		jwtService: jwtService,
		log:        log.WithComponent("auth-handler"),
	}
}

// RegisterRequest represents the registration request body
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Name     string `json:"name"`
}

// LoginRequest represents the login request body
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// RefreshRequest represents the refresh token request body
type RefreshRequest struct {
	Token string `json:"token" binding:"required"`
}

// AuthResponse represents the authentication response
type AuthResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

// UserResponse represents a user in API responses
type UserResponse struct {
	ID           int64   `json:"id"`
	Email        string  `json:"email"`
	Name         *string `json:"name,omitempty"`
	PictureURL   *string `json:"picture_url,omitempty"`
	AuthProvider string  `json:"auth_provider"`
	HasPassword  bool    `json:"has_password"`
	HasGoogle    bool    `json:"has_google"`
}

// Register handles user registration
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// Check if user already exists
	exists, err := h.queries.UserExists(c.Request.Context(), req.Email)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to check if user exists")
		response.InternalServerError(c, "")
		return
	}

	if exists {
		response.Conflict(c, "User with this email already exists")
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to hash password")
		response.InternalServerError(c, "")
		return
	}

	// Create user
	var name sql.NullString
	if req.Name != "" {
		name = sql.NullString{String: req.Name, Valid: true}
	}

	user, err := h.queries.CreateUserWithPassword(c.Request.Context(), models.CreateUserWithPasswordParams{
		Email:        req.Email,
		PasswordHash: sql.NullString{String: string(hashedPassword), Valid: true},
		Name:         name,
	})
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to create user")
		response.InternalServerError(c, "")
		return
	}

	// Generate JWT token
	token, err := h.jwtService.GenerateToken(int64(user.ID), user.Email, user.AuthProvider)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to generate token")
		response.InternalServerError(c, "")
		return
	}

	h.log.Info().Int32("user_id", user.ID).Str("email", user.Email).Msg("User registered successfully")

	response.Created(c, AuthResponse{
		Token: token,
		User:  userToResponse(user),
	})
}

// Login handles user login
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// Get user by email
	user, err := h.queries.GetUserByEmail(c.Request.Context(), req.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			response.Unauthorized(c, "Invalid email or password")
			return
		}
		h.log.Error().Err(err).Msg("Failed to get user by email")
		response.InternalServerError(c, "")
		return
	}

	// Check if user has a password set
	if !user.PasswordHash.Valid {
		response.Unauthorized(c, "This account uses OAuth login only. Please sign in with Google.")
		return
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash.String), []byte(req.Password)); err != nil {
		response.Unauthorized(c, "Invalid email or password")
		return
	}

	// Generate JWT token
	token, err := h.jwtService.GenerateToken(int64(user.ID), user.Email, user.AuthProvider)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to generate token")
		response.InternalServerError(c, "")
		return
	}

	h.log.Info().Int32("user_id", user.ID).Msg("User logged in successfully")

	response.Success(c, AuthResponse{
		Token: token,
		User:  userToResponse(user),
	})
}

// Refresh handles token refresh
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Try to get token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.ValidationError(c, map[string]string{
				"token": "Token is required",
			})
			return
		}
		req.Token = strings.TrimPrefix(authHeader, "Bearer ")
	}

	// Refresh the token
	newToken, err := h.jwtService.RefreshToken(req.Token)
	if err != nil {
		if errors.Is(err, auth.ErrExpiredToken) {
			response.Unauthorized(c, "Token has expired. Please login again.")
			return
		}
		response.Unauthorized(c, "Invalid token")
		return
	}

	response.Success(c, gin.H{
		"token": newToken,
	})
}

// userToResponse converts a database user to an API response
func userToResponse(user models.User) UserResponse {
	resp := UserResponse{
		ID:           int64(user.ID),
		Email:        user.Email,
		AuthProvider: user.AuthProvider,
		HasPassword:  user.PasswordHash.Valid,
		HasGoogle:    user.GoogleID.Valid,
	}

	if user.Name.Valid {
		resp.Name = &user.Name.String
	}

	if user.PictureUrl.Valid {
		resp.PictureURL = &user.PictureUrl.String
	}

	return resp
}
