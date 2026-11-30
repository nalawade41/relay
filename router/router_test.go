package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/nalawade41/relay/config"
)

// The router is checked through the mux it fills: each route must reach
// the right handler, and anything else must be rejected.
func TestAddNewRoutes(t *testing.T) {
	t.Parallel()
	mux := http.NewServeMux()
	// No route uses the logger or store yet, so nil is a signal they are unused.
	AddNewRoutes(mux, nil, config.Config{}, nil)

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{name: "health check", method: http.MethodGet, path: "/healthz", wantStatus: http.StatusOK},
		{name: "wrong method on health check", method: http.MethodPost, path: "/healthz", wantStatus: http.StatusMethodNotAllowed},
		{name: "unknown route", method: http.MethodGet, path: "/nope", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, nil))
			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
		})
	}
}
