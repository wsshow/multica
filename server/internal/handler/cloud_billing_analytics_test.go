package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/multica-ai/multica/server/internal/analytics"
	obsmetrics "github.com/multica-ai/multica/server/internal/metrics"
)

type spyAnalyticsClient struct {
	events []analytics.Event
}

func (s *spyAnalyticsClient) Capture(e analytics.Event) {
	s.events = append(s.events, e)
}

func (s *spyAnalyticsClient) Close() {}

func TestCloudBillingAnalyticsHandlers(t *testing.T) {
	spy := &spyAnalyticsClient{}
	m := obsmetrics.NewBusinessMetrics()
	h := &Handler{Analytics: spy, Metrics: m}

	wsID := uuid.NewString()
	userID := uuid.NewString()

	ctx := context.Background()
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	body := []byte(`{"human_members":3,"trial":{"plan":"business","state":"active","started_at":"2026-12-11T10:00:00Z"}}`)
	h.recordManualTrialStarted(ctx, req, wsID, userID, body)
	h.maybeRecordAutoTrialStarted(ctx, req, wsID, userID, body)
	h.recordSubscriptionCheckoutStarted(ctx, req, wsID, userID, cloudSubscriptionCheckoutRequest{})
	h.recordAutopilotAddonCheckoutStarted(ctx, req, wsID, userID, cloudSubscriptionAutopilotAddonCheckoutRequest{})
	h.recordStripeCheckoutCompleted(ctx, body)
	if len(spy.events) != 0 {
		t.Fatalf("unexpected billing events: %v", spy.events)
	}
}
