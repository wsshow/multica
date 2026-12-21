package handler

import (
	"context"
	"net/http"
)

// Billing actions remain product features. Their analytics hooks perform no queries or tracking.
func (h *Handler) recordManualTrialStarted(ctx context.Context, r *http.Request, workspaceID, userID string, respBody []byte) {
}
func (h *Handler) maybeRecordAutoTrialStarted(ctx context.Context, r *http.Request, workspaceID, userID string, respBody []byte) {
}
func (h *Handler) recordSubscriptionCheckoutStarted(ctx context.Context, r *http.Request, workspaceID, userID string, req cloudSubscriptionCheckoutRequest) {
}
func (h *Handler) recordAutopilotAddonCheckoutStarted(ctx context.Context, r *http.Request, workspaceID, userID string, req cloudSubscriptionAutopilotAddonCheckoutRequest) {
}
func (h *Handler) recordStripeCheckoutCompleted(ctx context.Context, rawBody []byte) {}
