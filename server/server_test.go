package server

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nalawade41/relay/config"
)

// NewServer must wire routes and middleware together: a request reaches
// its handler, and the request logger records it.
func TestNewServer(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	srv := NewServer(logger, config.Config{}, nil)

	w := httptest.NewRecorder()
	srv.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(logs.String(), `"path":"/healthz"`) {
		t.Errorf("request was not logged; logs = %q", logs.String())
	}
}
