// Copyright 2026 Zyvor AI Labs · https://zyvor.dev
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zyvorai/transiva/config"
	"github.com/zyvorai/transiva/daemon/capabilities"
	"github.com/zyvorai/transiva/daemon/jobs"
	"github.com/zyvorai/transiva/logger"
	"github.com/zyvorai/transiva/providers"
)

const testMetricsKey = "metrics-test-key"

func newMetricsTestServer(t *testing.T, enabled, auth bool) http.Handler {
	t.Helper()
	log := logger.New("error")
	detector := capabilities.NewDetector(log)
	manager := jobs.NewManager(log, detector)

	cfg := &Config{}
	cfg.Metrics.Enabled = enabled
	cfg.Security.EnableAuth = auth
	cfg.Security.APIKey = testMetricsKey
	cfg.Web.Disabled = true

	es, err := NewEnhancedServer(manager, detector, log, "localhost:0", cfg, providers.NewRegistry(), &config.Config{})
	if err != nil {
		t.Fatalf("NewEnhancedServer: %v", err)
	}
	return es.httpServer.Handler
}

func serveMetricsReq(h http.Handler, method, target string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestMetricsRequiresAuth(t *testing.T) {
	h := newMetricsTestServer(t, true, true)

	rejected := map[string]map[string]string{
		"no credentials": nil,
		"wrong key":      {"X-API-Key": "nope"},
		"wrong bearer":   {"Authorization": "Bearer nope"},
		"empty bearer":   {"Authorization": "Bearer "},
	}
	for name, headers := range rejected {
		w := serveMetricsReq(h, http.MethodGet, "/metrics", headers)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, want 401", name, w.Code)
		}
		if strings.Contains(w.Body.String(), "go_goroutines") {
			t.Errorf("%s: metrics leaked", name)
		}
	}

	// A path under the public dashboard prefix must not reach /metrics.
	for _, p := range []string{"/web/dashboard/../../metrics", "/web/dashboard/%2e%2e/%2e%2e/metrics"} {
		w := serveMetricsReq(h, http.MethodGet, p, nil)
		if w.Code == http.StatusOK || strings.Contains(w.Body.String(), "go_goroutines") {
			t.Errorf("%s: served without credentials (status %d)", p, w.Code)
		}
	}

	// The two forms a scraper can send.
	for name, headers := range map[string]map[string]string{
		"X-API-Key": {"X-API-Key": testMetricsKey},
		"bearer":    {"Authorization": "Bearer " + testMetricsKey},
	} {
		w := serveMetricsReq(h, http.MethodGet, "/metrics", headers)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "transiva_build_info") {
			t.Errorf("%s: status = %d, want 200 with metrics", name, w.Code)
		}
	}
}

func TestMetricsCanBeDisabled(t *testing.T) {
	h := newMetricsTestServer(t, false, true)
	w := serveMetricsReq(h, http.MethodGet, "/metrics", map[string]string{"X-API-Key": testMetricsKey})
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

func TestMetricsOpenWhenAuthDisabled(t *testing.T) {
	h := newMetricsTestServer(t, true, false)
	if w := serveMetricsReq(h, http.MethodGet, "/metrics", nil); w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestMetricLabelsDoNotCarryClientInput(t *testing.T) {
	h := newMetricsTestServer(t, true, true)
	auth := map[string]string{"X-API-Key": testMetricsKey}

	serveMetricsReq(h, http.MethodGet, "/jobs/leak-job-id", auth)
	serveMetricsReq(h, http.MethodGet, "/jobs/progress/leak-progress-id?api_key="+testMetricsKey, auth)
	serveMetricsReq(h, http.MethodGet, "/no/such/leak-path", auth)
	serveMetricsReq(h, "LEAKMETHOD", "/health", nil)
	serveMetricsReq(h, http.MethodGet, "/web/dashboard/leak-asset", nil)
	serveMetricsReq(h, http.MethodGet, "//leak-unclean//path", auth)

	body := serveMetricsReq(h, http.MethodGet, "/metrics", auth).Body.String()
	for _, secret := range []string{"leak-", "LEAKMETHOD", testMetricsKey} {
		if strings.Contains(body, secret) {
			t.Errorf("metrics output contains %q", secret)
		}
	}
	for _, want := range []string{`endpoint="/jobs/"`, `endpoint="/jobs/progress/"`, `method="other"`, `status_code="200"`} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics output lacks %q", want)
		}
	}
}
