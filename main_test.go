package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/belaytzev/tdmeter/checker"
	"github.com/belaytzev/tdmeter/config"
	"github.com/belaytzev/tdmeter/metrics"
	"github.com/belaytzev/tdmeter/web"
)

func TestNewMux_Auth(t *testing.T) {
	auth := config.AuthConfig{Username: "admin", Password: "secret123"}

	tests := []struct {
		name          string
		auth          config.AuthConfig
		metricsPublic bool
		path          string
		user, pass    string
		want          int
	}{
		{"metrics, auth on, no credentials", auth, false, "/metrics", "", "", http.StatusUnauthorized},
		{"metrics, auth on, wrong password", auth, false, "/metrics", "admin", "wrong", http.StatusUnauthorized},
		{"metrics, auth on, credentials", auth, false, "/metrics", "admin", "secret123", http.StatusOK},
		{"metrics, auth off", config.AuthConfig{}, false, "/metrics", "", "", http.StatusOK},
		{"metrics, auth off, public", config.AuthConfig{}, true, "/metrics", "", "", http.StatusOK},
		{"metrics, auth on, public", auth, true, "/metrics", "", "", http.StatusOK},
		{"public metrics keep the API closed", auth, true, "/api/status", "", "", http.StatusUnauthorized},
		{"public metrics keep the dashboard closed", auth, true, "/", "", "", http.StatusUnauthorized},
		{"public metrics keep health closed", auth, true, "/health/p1", "", "", http.StatusUnauthorized},
		{"logo stays open", auth, false, "/logo.png", "", "", http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{
				CheckInterval: time.Minute,
				Metrics:       config.MetricsConfig{Public: tt.metricsPublic},
				Web:           config.WebConfig{Auth: tt.auth},
			}
			m := metrics.New()
			m.Update([]checker.Result{{Name: "p1", Server: "proxy.example.com", Port: "443", Status: checker.StatusOnline}}, time.Second)

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if tt.user != "" {
				req.SetBasicAuth(tt.user, tt.pass)
			}
			rec := httptest.NewRecorder()
			newMux(cfg, m, web.NewStatusStore()).ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("GET %s = %d, want %d", tt.path, rec.Code, tt.want)
			}
			if tt.path == "/metrics" {
				listed := strings.Contains(rec.Body.String(), "proxy.example.com")
				if listed != (tt.want == http.StatusOK) {
					t.Errorf("proxy listed = %v with status %d", listed, rec.Code)
				}
			}
		})
	}
}
