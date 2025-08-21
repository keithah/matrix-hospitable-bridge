package webhook

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/keithah/hospitable-go"
	"github.com/rs/zerolog"
)

// Handler handles Hospitable webhooks
type Handler struct {
	log           zerolog.Logger
	webhookSecret string
	processor     EventProcessor
}

// EventProcessor interface for processing webhook events
type EventProcessor interface {
	ProcessReservationEvent(ctx context.Context, event *hospitable.WebhookEvent) error
	ProcessMessageEvent(ctx context.Context, event *hospitable.WebhookEvent) error
	ProcessPropertyEvent(ctx context.Context, event *hospitable.WebhookEvent) error
	ProcessReviewEvent(ctx context.Context, event *hospitable.WebhookEvent) error
}

// NewHandler creates a new webhook handler
func NewHandler(log zerolog.Logger, webhookSecret string, processor EventProcessor) *Handler {
	return &Handler{
		log:           log,
		webhookSecret: webhookSecret,
		processor:     processor,
	}
}

// HandleWebhook processes incoming Hospitable webhook requests
func (h *Handler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	h.log.Info().Str("method", r.Method).Str("path", r.URL.Path).Msg("Received Hospitable webhook")

	// Read the request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.log.Error().Err(err).Msg("Failed to read webhook body")
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Verify webhook signature if we have a secret
	signature := r.Header.Get("X-Hospitable-Signature")
	if h.webhookSecret != "" && signature != "" {
		if !hospitable.VerifyWebhookSignature(body, signature, h.webhookSecret) {
			h.log.Error().Str("signature", signature).Msg("Invalid webhook signature")
			http.Error(w, "Invalid signature", http.StatusUnauthorized)
			return
		}
		h.log.Debug().Msg("Webhook signature verified successfully")
	} else if h.webhookSecret != "" {
		h.log.Warn().Msg("Webhook secret configured but no signature provided")
	}

	// Parse webhook event
	event, err := hospitable.ParseWebhookEvent(body)
	if err != nil {
		h.log.Error().Err(err).Str("body", string(body)).Msg("Failed to parse webhook event")
		http.Error(w, "Invalid webhook payload", http.StatusBadRequest)
		return
	}

	h.log.Info().
		Str("action", string(event.Action)).
		Str("object", string(event.Object)).
		Str("event_id", event.ID).
		Time("event_time", event.Time).
		Msg("Processing webhook event")

	// Process the event based on its type
	if err := h.processEvent(ctx, event); err != nil {
		h.log.Error().Err(err).
			Str("action", string(event.Action)).
			Str("object", string(event.Object)).
			Msg("Failed to process webhook event")
		http.Error(w, "Failed to process event", http.StatusInternalServerError)
		return
	}

	// Send success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "success",
		"bridge":    "mautrix-hospitable",
		"event_id":  event.ID,
		"processed": true,
		"timestamp": time.Now().Format(time.RFC3339),
	}); err != nil {
		h.log.Error().Err(err).Msg("Failed to encode webhook response")
	}

	h.log.Info().
		Str("action", string(event.Action)).
		Str("object", string(event.Object)).
		Str("event_id", event.ID).
		Msg("Successfully processed webhook event")
}

// processEvent routes the event to the appropriate processor
func (h *Handler) processEvent(ctx context.Context, event *hospitable.WebhookEvent) error {
	// Handle different event types
	switch event.Object {
	case hospitable.WebhookObjectReservation:
		return h.processor.ProcessReservationEvent(ctx, event)
	case hospitable.WebhookObjectMessage:
		return h.processor.ProcessMessageEvent(ctx, event)
	case hospitable.WebhookObjectProperty:
		return h.processor.ProcessPropertyEvent(ctx, event)
	case hospitable.WebhookObjectReview:
		return h.processor.ProcessReviewEvent(ctx, event)
	default:
		h.log.Warn().
			Str("object", string(event.Object)).
			Str("action", string(event.Action)).
			Msg("Unsupported webhook event type")
		return fmt.Errorf("unsupported webhook event type: %s.%s", event.Object, event.Action)
	}
}

// HealthCheck handles health check requests for the webhook endpoint
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "healthy",
		"service":   "hospitable-webhook-handler", 
		"timestamp": time.Now().Format(time.RFC3339),
	}); err != nil {
		h.log.Error().Err(err).Msg("Failed to encode health check response")
	}
}