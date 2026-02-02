package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/sabyabhoi/backend-template/internal/auth"
	"github.com/sabyabhoi/backend-template/internal/models"
	"github.com/sabyabhoi/backend-template/pkg/logger"
	"github.com/sabyabhoi/backend-template/pkg/response"
)

const (
	oauthStateCookieName = "oauth_state"
	oauthStateCookieAge  = 10 * 60 // 10 minutes
)

// OAuthHandler handles OAuth authentication endpoints
type OAuthHandler struct {
	queries      *models.Queries
	jwtService   *auth.JWTService
	oauthService *auth.OAuthService
	log          *logger.Logger
}

// NewOAuthHandler creates a new OAuthHandler
func NewOAuthHandler(
	queries *models.Queries,
	jwtService *auth.JWTService,
	oauthService *auth.OAuthService,
	log *logger.Logger,
) *OAuthHandler {
	return &OAuthHandler{
		queries:      queries,
		jwtService:   jwtService,
		oauthService: oauthService,
		log:          log.WithComponent("oauth-handler"),
	}
}

// GoogleLogin initiates the Google OAuth flow
func (h *OAuthHandler) GoogleLogin(c *gin.Context) {
	if !h.oauthService.IsConfigured() {
		response.Error(c, http.StatusServiceUnavailable, "Google OAuth is not configured")
		return
	}

	// Generate state token for CSRF protection
	state, err := h.oauthService.GenerateStateToken()
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to generate OAuth state token")
		response.InternalServerError(c, "")
		return
	}

	// Store state in a secure cookie
	c.SetCookie(
		oauthStateCookieName,
		state,
		oauthStateCookieAge,
		"/",
		"",
		c.Request.TLS != nil, // Secure only if HTTPS
		true,                 // HttpOnly
	)

	// Redirect to Google consent screen
	authURL := h.oauthService.GetGoogleAuthURL(state)
	c.Redirect(http.StatusTemporaryRedirect, authURL)
}

// GoogleCallback handles the Google OAuth callback
func (h *OAuthHandler) GoogleCallback(c *gin.Context) {
	// Verify state token
	state := c.Query("state")
	storedState, err := c.Cookie(oauthStateCookieName)
	if err != nil || state != storedState {
		h.log.Warn().Str("received_state", state).Msg("Invalid OAuth state")
		h.redirectWithError(c, "Invalid OAuth state. Please try again.")
		return
	}

	// Clear the state cookie
	c.SetCookie(oauthStateCookieName, "", -1, "/", "", false, true)

	// Check for OAuth error
	if errMsg := c.Query("error"); errMsg != "" {
		h.log.Warn().Str("error", errMsg).Msg("OAuth error from Google")
		h.redirectWithError(c, "Authentication was cancelled or failed")
		return
	}

	// Exchange code for tokens
	code := c.Query("code")
	if code == "" {
		h.redirectWithError(c, "No authorization code received")
		return
	}

	token, err := h.oauthService.ExchangeGoogleCode(c.Request.Context(), code)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to exchange OAuth code")
		h.redirectWithError(c, "Failed to authenticate with Google")
		return
	}

	// Fetch user info from Google
	googleUser, err := h.oauthService.GetGoogleUserInfo(c.Request.Context(), token.AccessToken)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to fetch Google user info")
		h.redirectWithError(c, "Failed to get user information from Google")
		return
	}

	// Find or create user
	user, err := h.findOrCreateGoogleUser(c, googleUser)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to find or create user")
		h.redirectWithError(c, "Failed to create user account")
		return
	}

	// Generate JWT token
	jwtToken, err := h.jwtService.GenerateToken(int64(user.ID), user.Email, user.AuthProvider)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to generate JWT token")
		h.redirectWithError(c, "Failed to create session")
		return
	}

	h.log.Info().Int32("user_id", user.ID).Str("email", user.Email).Msg("User authenticated via Google OAuth")

	// Redirect to frontend with token
	h.redirectWithToken(c, jwtToken)
}

// findOrCreateGoogleUser finds an existing user or creates a new one
func (h *OAuthHandler) findOrCreateGoogleUser(c *gin.Context, googleUser *auth.GoogleUserInfo) (models.User, error) {
	ctx := c.Request.Context()

	// First, try to find user by Google ID
	user, err := h.queries.GetUserByGoogleID(ctx, sql.NullString{String: googleUser.ID, Valid: true})
	if err == nil {
		return user, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return models.User{}, err
	}

	// User not found by Google ID, try to find by email
	user, err = h.queries.GetUserByEmail(ctx, googleUser.Email)
	if err == nil {
		// User exists with this email but no Google ID linked
		// Link the Google account
		h.log.Info().Int32("user_id", user.ID).Msg("Linking Google account to existing user")

		var pictureURL, name sql.NullString
		if googleUser.Picture != "" {
			pictureURL = sql.NullString{String: googleUser.Picture, Valid: true}
		}
		if googleUser.Name != "" {
			name = sql.NullString{String: googleUser.Name, Valid: true}
		}

		return h.queries.LinkGoogleAccount(ctx, models.LinkGoogleAccountParams{
			ID:         user.ID,
			GoogleID:   sql.NullString{String: googleUser.ID, Valid: true},
			PictureUrl: pictureURL,
			Name:       name,
		})
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return models.User{}, err
	}

	// Create new user with Google OAuth
	h.log.Info().Str("email", googleUser.Email).Msg("Creating new user via Google OAuth")

	var pictureURL, name sql.NullString
	if googleUser.Picture != "" {
		pictureURL = sql.NullString{String: googleUser.Picture, Valid: true}
	}
	if googleUser.Name != "" {
		name = sql.NullString{String: googleUser.Name, Valid: true}
	}

	return h.queries.CreateUserWithGoogle(ctx, models.CreateUserWithGoogleParams{
		Email:      googleUser.Email,
		GoogleID:   sql.NullString{String: googleUser.ID, Valid: true},
		Name:       name,
		PictureUrl: pictureURL,
	})
}

// redirectWithToken redirects to frontend with the JWT token
func (h *OAuthHandler) redirectWithToken(c *gin.Context, token string) {
	frontendURL := h.oauthService.GetFrontendURL()
	redirectURL, _ := url.Parse(frontendURL)
	redirectURL.Path = "/auth/success"
	
	query := redirectURL.Query()
	query.Set("token", token)
	redirectURL.RawQuery = query.Encode()

	c.Redirect(http.StatusTemporaryRedirect, redirectURL.String())
}

// redirectWithError redirects to frontend with an error message
func (h *OAuthHandler) redirectWithError(c *gin.Context, message string) {
	frontendURL := h.oauthService.GetFrontendURL()
	redirectURL, _ := url.Parse(frontendURL)
	redirectURL.Path = "/auth/error"
	
	query := redirectURL.Query()
	query.Set("error", message)
	query.Set("timestamp", time.Now().Format(time.RFC3339))
	redirectURL.RawQuery = query.Encode()

	c.Redirect(http.StatusTemporaryRedirect, redirectURL.String())
}

// LinkGoogle handles linking a Google account to an existing user
// This endpoint requires authentication
func (h *OAuthHandler) LinkGoogle(c *gin.Context) {
	if !h.oauthService.IsConfigured() {
		response.Error(c, http.StatusServiceUnavailable, "Google OAuth is not configured")
		return
	}

	// The user should already be authenticated via JWT middleware
	// This initiates the OAuth flow but will link to existing account
	state, err := h.oauthService.GenerateStateToken()
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to generate OAuth state token")
		response.InternalServerError(c, "")
		return
	}

	// Store state with user ID in cookie (to link accounts on callback)
	userID, _ := c.Get("user_id")
	stateWithUser := state + "|link|" + string(rune(userID.(int64)))

	c.SetCookie(
		oauthStateCookieName,
		stateWithUser,
		oauthStateCookieAge,
		"/",
		"",
		c.Request.TLS != nil,
		true,
	)

	authURL := h.oauthService.GetGoogleAuthURL(state)
	c.Redirect(http.StatusTemporaryRedirect, authURL)
}
