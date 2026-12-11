package analyticsengine

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAnalyzeComputesCycleTimeSLADeadlinesRiskAndWorkload(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	matters := []Matter{
		{ID: "open-1", Assignee: "A. Lawyer", Status: "open", OpenedAt: now.Add(-10 * 24 * time.Hour), DueAt: now.Add(-time.Hour), Complexity: 3},
		{ID: "open-2", Assignee: "A. Lawyer", Status: "open", OpenedAt: now.Add(-5 * 24 * time.Hour), DueAt: now.Add(48 * time.Hour), Complexity: 2},
		{ID: "open-3", Assignee: "B. Counsel", Status: "open", OpenedAt: now.Add(-24 * time.Hour), DueAt: now.Add(12 * 24 * time.Hour), Complexity: 5},
		{ID: "closed-1", Assignee: "B. Counsel", Status: "closed", OpenedAt: now.Add(-72 * time.Hour), DueAt: now.Add(-48 * time.Hour), ClosedAt: now.Add(-60 * time.Hour), Complexity: 3},
		{ID: "closed-2", Assignee: "A. Lawyer", Status: "closed", OpenedAt: now.Add(-96 * time.Hour), DueAt: now.Add(-48 * time.Hour), ClosedAt: now.Add(-24 * time.Hour), Complexity: 2},
	}
	metrics, err := Analyze(matters, now)
	if err != nil {
		t.Fatal(err)
	}
	if metrics.TotalMatters != 5 || metrics.OpenMatters != 3 || metrics.ClosedMatters != 2 {
		t.Fatalf("unexpected matter counts: %+v", metrics)
	}
	if metrics.OverdueOpen != 1 || metrics.DueWithinSevenDays != 1 || metrics.HighRiskMatters != 3 {
		t.Fatalf("unexpected deadline/risk metrics: %+v", metrics)
	}
	if metrics.AverageCycleTimeHours != 42 || metrics.SLAEligible != 2 || metrics.SLAOnTime != 1 || metrics.SLARatePercent != 50 {
		t.Fatalf("unexpected cycle/SLA metrics: %+v", metrics)
	}
	if len(metrics.Workload) != 2 || metrics.Workload[0].Assignee != "A. Lawyer" || metrics.Workload[0].Open != 2 {
		t.Fatalf("unexpected workload ranking: %+v", metrics.Workload)
	}
}

func TestAnalyzeRejectsInvalidAndDuplicateRecords(t *testing.T) {
	now := time.Now().UTC()
	valid := Matter{ID: "M-1", Assignee: "A. Lawyer", Status: "open", OpenedAt: now, DueAt: now.Add(time.Hour), Complexity: 1}
	for _, matters := range [][]Matter{
		{{ID: "M-1", Assignee: "A. Lawyer", Status: "queued", OpenedAt: now, DueAt: now.Add(time.Hour), Complexity: 1}},
		{valid, valid},
		{{ID: "M-2", Assignee: "A. Lawyer", Status: "closed", OpenedAt: now, DueAt: now.Add(time.Hour), ClosedAt: now.Add(-time.Hour), Complexity: 2}},
	} {
		if _, err := Analyze(matters, now); !errors.Is(err, ErrInvalidMatter) {
			t.Errorf("Analyze() error = %v, want ErrInvalidMatter", err)
		}
	}
}

func TestAnalyzeEmptyInputHasZeroMetrics(t *testing.T) {
	metrics, err := Analyze(nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if metrics.TotalMatters != 0 || metrics.SLARatePercent != 0 || metrics.AverageCycleTimeHours != 0 {
		t.Fatalf("unexpected empty metrics: %+v", metrics)
	}
}

func TestHTTPMetricsEndpoints(t *testing.T) {
	handler := Handler()
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	request := MetricsRequest{AsOf: now, Matters: []Matter{
		{ID: "M-API", Assignee: "A. Lawyer", Status: "closed", OpenedAt: now.Add(-48 * time.Hour), DueAt: now, ClosedAt: now.Add(-time.Hour), Complexity: 2},
	}}
	body, _ := json.Marshal(request)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/metrics", bytes.NewReader(body)))
	if recorder.Code != http.StatusOK || !bytes.Contains(recorder.Body.Bytes(), []byte(`"sla_rate_percent":100`)) {
		t.Fatalf("POST metrics status/body = %d %s", recorder.Code, recorder.Body)
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/metrics", nil))
	if recorder.Code != http.StatusOK || !bytes.Contains(recorder.Body.Bytes(), []byte(`"average_cycle_time_hours"`)) {
		t.Fatalf("GET metrics status/body = %d %s", recorder.Code, recorder.Body)
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET health status = %d", recorder.Code)
	}

	t.Setenv("ECO_API_KEY", "test-service-key")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/metrics", nil))
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized metrics status = %d", recorder.Code)
	}
	httpRequest := httptest.NewRequest(http.MethodGet, "/api/v1/metrics", nil)
	httpRequest.Header.Set("Authorization", "Bearer test-service-key")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httpRequest)
	if recorder.Code != http.StatusOK {
		t.Fatalf("authorized metrics status = %d", recorder.Code)
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if recorder.Code != http.StatusOK || !bytes.Contains(recorder.Body.Bytes(), []byte(`"status":"ready"`)) {
		t.Fatalf("GET ready status/body = %d %s", recorder.Code, recorder.Body)
	}
}
