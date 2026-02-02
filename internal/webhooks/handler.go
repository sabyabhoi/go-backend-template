package webhooks

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/sabyabhoi/backend-template/internal/models"
	"github.com/sabyabhoi/backend-template/pkg/logger"
)

// EventHandler defines the interface for webhook event handlers
type EventHandler interface {
	HandleEvent(ctx context.Context, event *Event) error
}

// Event represents a webhook event
type Event struct {
	ID        int64
	Source    string
	EventType string
	Payload   json.RawMessage
	Verified  bool
}

// Processor processes webhook events
type Processor struct {
	queries   *models.Queries
	validator *SignatureValidator
	handlers  map[string]EventHandler
	log       *logger.Logger
}

// NewProcessor creates a new webhook processor
func NewProcessor(queries *models.Queries, validator *SignatureValidator, log *logger.Logger) *Processor {
	return &Processor{
		queries:   queries,
		validator: validator,
		handlers:  make(map[string]EventHandler),
		log:       log.WithComponent("webhook-processor"),
	}
}

// RegisterHandler registers an event handler for a source
func (p *Processor) RegisterHandler(source string, handler EventHandler) {
	p.handlers[source] = handler
}

// ProcessEvent processes a webhook event
func (p *Processor) ProcessEvent(ctx context.Context, source, eventType string, payload json.RawMessage, signature string) (*Event, error) {
	// Validate signature if secret is configured
	if p.validator.HasSecret(source) {
		if err := p.validator.Validate(source, signature, payload); err != nil {
			p.log.Warn().
				Str("source", source).
				Str("event_type", eventType).
				Err(err).
				Msg("Webhook signature validation failed")
			return nil, err
		}
	}

	// Store the webhook event
	webhook, err := p.queries.CreateWebhook(ctx, models.CreateWebhookParams{
		EventType: eventType,
		Payload:   payload,
		Source:    source,
		Verified:  sql.NullBool{Bool: p.validator.HasSecret(source), Valid: true},
	})
	if err != nil {
		p.log.Error().Err(err).Msg("Failed to store webhook event")
		return nil, err
	}

	event := &Event{
		ID:        int64(webhook.ID),
		Source:    webhook.Source,
		EventType: webhook.EventType,
		Payload:   webhook.Payload,
		Verified:  webhook.Verified.Bool,
	}

	p.log.Info().
		Int64("webhook_id", event.ID).
		Str("source", source).
		Str("event_type", eventType).
		Bool("verified", event.Verified).
		Msg("Webhook event received")

	// Process the event asynchronously if handler exists
	if handler, exists := p.handlers[source]; exists {
		go func() {
			if err := handler.HandleEvent(context.Background(), event); err != nil {
				p.log.Error().
					Int64("webhook_id", event.ID).
					Err(err).
					Msg("Failed to process webhook event")
			} else {
				// Mark as processed
				_ = p.queries.MarkWebhookProcessed(context.Background(), webhook.ID)
			}
		}()
	}

	return event, nil
}

// GetValidator returns the signature validator
func (p *Processor) GetValidator() *SignatureValidator {
	return p.validator
}

// DefaultHandler is a simple event handler that logs events
type DefaultHandler struct {
	log *logger.Logger
}

// NewDefaultHandler creates a new default handler
func NewDefaultHandler(log *logger.Logger) *DefaultHandler {
	return &DefaultHandler{
		log: log.WithComponent("default-webhook-handler"),
	}
}

// HandleEvent handles the webhook event
func (h *DefaultHandler) HandleEvent(ctx context.Context, event *Event) error {
	h.log.Info().
		Int64("webhook_id", event.ID).
		Str("source", event.Source).
		Str("event_type", event.EventType).
		Msg("Processing webhook event")

	// Default implementation just logs the event
	// Override this in your own handlers
	return nil
}
