package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/multica-ai/multica/server/internal/analytics"
	"github.com/multica-ai/multica/server/internal/events"
	"github.com/multica-ai/multica/server/internal/middleware"
	"github.com/multica-ai/multica/server/internal/realtime"
)

// A client that abandons a read while its query waits must be recorded as 499
// by the request logger, whichever handler or middleware issued the query. The
// pool is the production one (newDBPool, with the querycancel tracer) and its
// only connection is held, so the first query of GET /api/workspaces/{id}
// blocks until the client goes away.
func TestClientCanceledReadRecordedAs499(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://multica:multica@localhost:5432/multica?sslmode=disable"
	}
	t.Setenv("DATABASE_MAX_CONNS", "1")
	t.Setenv("DATABASE_MIN_CONNS", "1")
	pool, err := newDBPool(t.Context(), dbURL, 0)
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}
	defer pool.Close()

	router := NewRouter(pool, realtime.NewHub(), events.New(), analytics.NoopClient{}, nil)
	recorded := make(chan int, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = middleware.TrackQueryCancellation(r)
		ww := chimw.NewWrapResponseWriter(w, r.ProtoMajor)
		router.ServeHTTP(ww, r)
		recorded <- middleware.RecordedStatus(r, ww.Status())
	}))
	defer server.Close()

	held, err := pool.Acquire(t.Context())
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	defer held.Release()

	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/workspaces/"+testWorkspaceID, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+testToken)
	req.Header.Set("X-Workspace-ID", testWorkspaceID)
	if resp, err := http.DefaultClient.Do(req); err == nil {
		resp.Body.Close()
		t.Fatalf("request completed with %d while the pool was exhausted", resp.StatusCode)
	} else if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("request failed: %v", err)
	}

	// The server finishes the request after the client has gone.
	select {
	case status := <-recorded:
		if status != middleware.StatusClientClosedRequest {
			t.Fatalf("recorded status = %d, want 499", status)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("server did not finish the canceled request")
	}
}
