package handlers

import (
	"encoding/json"
	"io"

	"github.com/gin-gonic/gin"

	"github.com/sabyabhoi/backend-template/internal/webhooks"
	"github.com/sabyabhoi/backend-template/pkg/logger"
	"github.com/sabyabhoi/backend-template/pkg/response"
)

// WebhookHandler handles webhook endpoints
type WebhookHandler struct {
	processor *webhooks.Processor
	log       *logger.Logger
}

// NewWebhookHandler creates a new WebhookHandler
func NewWebhookHandler(processor *webhooks.Processor, log *logger.Logger) *WebhookHandler {
	return &WebhookHandler{
		processor: processor,
		log:       log.WithComponent("webhook-handler"),
	}
}

// Receive handles incoming webhooks
// POST /webhooks/:source
func (h *WebhookHandler) Receive(c *gin.Context) {
	source := c.Param("source")
	if source == "" {
		response.BadRequest(c, "Webhook source is required")
		return
	}

	// Read raw body for signature verification
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to read webhook body")
		response.BadRequest(c, "Failed to read request body")
		return
	}

	// Parse payload
	var payload json.RawMessage
	if len(body) > 0 {
		if err := json.Unmarshal(body, &payload); err != nil {
			h.log.Warn().Err(err).Msg("Failed to parse webhook payload as JSON")
			// Store raw body as JSON string if not valid JSON
			payload, _ = json.Marshal(string(body))
		} else {
			payload = body
		}
	} else {
		payload = json.RawMessage("{}")
	}

	// Get event type from headers or body
	eventType := h.extractEventType(c, source, body)

	// Get signature from headers
	signature := h.extractSignature(c, source)

	// Process the webhook
	event, err := h.processor.ProcessEvent(c.Request.Context(), source, eventType, payload, signature)
	if err != nil {
		if err == webhooks.ErrInvalidSignature || err == webhooks.ErrMissingSignature {
			response.Unauthorized(c, "Invalid webhook signature")
			return
		}
		response.InternalServerError(c, "Failed to process webhook")
		return
	}

	response.Success(c, gin.H{
		"received":   true,
		"webhook_id": event.ID,
		"source":     event.Source,
		"event_type": event.EventType,
	})
}

// extractEventType extracts the event type from various sources
func (h *WebhookHandler) extractEventType(c *gin.Context, source string, body []byte) string {
	// Try common header patterns first
	eventType := c.GetHeader("X-Event-Type")
	if eventType != "" {
		return eventType
	}

	// Source-specific headers
	switch source {
	case "github":
		eventType = c.GetHeader("X-GitHub-Event")
	case "stripe":
		eventType = c.GetHeader("Stripe-Event")
	case "slack":
		eventType = c.GetHeader("X-Slack-Event")
	}

	if eventType != "" {
		return eventType
	}

	// Try to extract from body
	var parsed map[string]interface{}
	if err := json.Unmarshal(body, &parsed); err == nil {
		// Common patterns for event type in body
		if t, ok := parsed["type"].(string); ok {
			return t
		}
		if t, ok := parsed["event"].(string); ok {
			return t
		}
		if t, ok := parsed["event_type"].(string); ok {
			return t
		}
		if t, ok := parsed["action"].(string); ok {
			return t
		}
	}

	return "unknown"
}

// extractSignature extracts the signature from headers
func (h *WebhookHandler) extractSignature(c *gin.Context, source string) string {
	// Try common header patterns
	signature := c.GetHeader("X-Signature")
	if signature != "" {
		return signature
	}

	signature = c.GetHeader("X-Hub-Signature-256")
	if signature != "" {
		return signature
	}

	// Source-specific headers
	switch source {
	case "github":
		return c.GetHeader("X-Hub-Signature-256")
	case "stripe":
		return c.GetHeader("Stripe-Signature")
	case "slack":
		return c.GetHeader("X-Slack-Signature")
	case "shopify":
		return c.GetHeader("X-Shopify-Hmac-Sha256")
	}

	return ""
}

// Health returns the health status of the webhook system
func (h *WebhookHandler) Health(c *gin.Context) {
	response.Success(c, gin.H{
		"status": "healthy",
		"system": "webhooks",
	})
}
