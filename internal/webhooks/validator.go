package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

var (
	ErrInvalidSignature = errors.New("invalid webhook signature")
	ErrMissingSignature = errors.New("missing webhook signature")
	ErrMissingSecret    = errors.New("webhook secret not configured for this source")
)

// SignatureValidator validates webhook signatures
type SignatureValidator struct {
	secrets map[string]string // source -> secret mapping
}

// NewSignatureValidator creates a new SignatureValidator
func NewSignatureValidator() *SignatureValidator {
	return &SignatureValidator{
		secrets: make(map[string]string),
	}
}

// RegisterSecret registers a secret for a webhook source
func (v *SignatureValidator) RegisterSecret(source, secret string) {
	v.secrets[source] = secret
}

// Validate validates a webhook signature
// Supports multiple signature formats:
// - HMAC-SHA256 (Stripe, GitHub format: "sha256=<signature>")
// - Raw HMAC-SHA256 (just the signature string)
func (v *SignatureValidator) Validate(source, signature string, payload []byte) error {
	secret, exists := v.secrets[source]
	if !exists {
		// No secret configured, skip validation
		return nil
	}

	if signature == "" {
		return ErrMissingSignature
	}

	// Parse signature format
	sig := signature
	if strings.HasPrefix(signature, "sha256=") {
		sig = strings.TrimPrefix(signature, "sha256=")
	}

	// Calculate expected signature
	expected := v.calculateHMACSHA256(payload, secret)

	// Constant-time comparison to prevent timing attacks
	if !hmac.Equal([]byte(sig), []byte(expected)) {
		return ErrInvalidSignature
	}

	return nil
}

// ValidateStripe validates Stripe webhook signatures
// Stripe uses a custom format: "t=<timestamp>,v1=<signature>,v0=<signature>"
func (v *SignatureValidator) ValidateStripe(source, signature string, payload []byte) error {
	secret, exists := v.secrets[source]
	if !exists {
		return nil
	}

	if signature == "" {
		return ErrMissingSignature
	}

	// Parse Stripe signature
	parts := strings.Split(signature, ",")
	var timestamp, sig string

	for _, part := range parts {
		if strings.HasPrefix(part, "t=") {
			timestamp = strings.TrimPrefix(part, "t=")
		} else if strings.HasPrefix(part, "v1=") {
			sig = strings.TrimPrefix(part, "v1=")
		}
	}

	if timestamp == "" || sig == "" {
		return ErrInvalidSignature
	}

	// Calculate expected signature (Stripe format: timestamp.payload)
	signedPayload := timestamp + "." + string(payload)
	expected := v.calculateHMACSHA256([]byte(signedPayload), secret)

	if !hmac.Equal([]byte(sig), []byte(expected)) {
		return ErrInvalidSignature
	}

	return nil
}

// calculateHMACSHA256 calculates HMAC-SHA256 signature
func (v *SignatureValidator) calculateHMACSHA256(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// HasSecret checks if a secret is registered for the given source
func (v *SignatureValidator) HasSecret(source string) bool {
	_, exists := v.secrets[source]
	return exists
}
