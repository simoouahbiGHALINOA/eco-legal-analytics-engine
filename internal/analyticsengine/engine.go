package analyticsengine

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/simoouahbiGHALINOA/eco-legal-analytics-engine/internal/platform"
)

var ErrInvalidMatter = errors.New("matter requires unique id, assignee, status, valid dates, and complexity from 1 to 5")

type Matter struct {
	ID         string    `json:"id"`
	Assignee   string    `json:"assignee"`
	Status     string    `json:"status"`
	OpenedAt   time.Time `json:"opened_at"`
	DueAt      time.Time `json:"due_at"`
	ClosedAt   time.Time `json:"closed_at,omitempty"`
	Complexity int       `json:"complexity"`
}

type Workload struct {
	Assignee string `json:"assignee"`
	Open     int    `json:"open_matters"`
}

type Metrics struct {
	TotalMatters          int        `json:"total_matters"`
	OpenMatters           int        `json:"open_matters"`
	ClosedMatters         int        `json:"closed_matters"`
	OverdueOpen           int        `json:"overdue_open"`
	DueWithinSevenDays    int        `json:"due_within_seven_days"`
	HighRiskMatters       int        `json:"high_risk_matters"`
	AverageCycleTimeHours float64    `json:"average_cycle_time_hours"`
	SLAEligible           int        `json:"sla_eligible"`
	SLAOnTime             int        `json:"sla_on_time"`
	SLARatePercent        float64    `json:"sla_rate_percent"`
	Workload              []Workload `json:"workload"`
}

type MetricsRequest struct {
	Matters []Matter  `json:"matters"`
	AsOf    time.Time `json:"as_of,omitempty"`
}

func Analyze(matters []Matter, asOf time.Time) (Metrics, error) {
	if asOf.IsZero() {
		asOf = time.Now()
	}
	asOf = asOf.UTC()
	metrics := Metrics{}
	workloads := make(map[string]int)
	seen := make(map[string]struct{}, len(matters))
	var totalCycle time.Duration

	for _, matter := range matters {
		matter.ID = strings.TrimSpace(matter.ID)
		matter.Assignee = strings.TrimSpace(matter.Assignee)
		if matter.ID == "" || matter.Assignee == "" ||
			(matter.Status != "open" && matter.Status != "closed") ||
			matter.OpenedAt.IsZero() || matter.DueAt.IsZero() ||
			matter.DueAt.Before(matter.OpenedAt) ||
			matter.Complexity < 1 || matter.Complexity > 5 {
			return Metrics{}, ErrInvalidMatter
		}
		if _, exists := seen[matter.ID]; exists {
			return Metrics{}, fmt.Errorf("%w: duplicate id %q", ErrInvalidMatter, matter.ID)
		}
		seen[matter.ID] = struct{}{}
		metrics.TotalMatters++
		if matter.Status == "closed" {
			if matter.ClosedAt.IsZero() || matter.ClosedAt.Before(matter.OpenedAt) {
				return Metrics{}, ErrInvalidMatter
			}
			metrics.ClosedMatters++
			metrics.SLAEligible++
			totalCycle += matter.ClosedAt.Sub(matter.OpenedAt)
			if !matter.ClosedAt.After(matter.DueAt) {
				metrics.SLAOnTime++
			}
		} else {
			metrics.OpenMatters++
			workloads[matter.Assignee]++
			if matter.DueAt.Before(asOf) {
				metrics.OverdueOpen++
			} else if matter.DueAt.Sub(asOf) <= 7*24*time.Hour {
				metrics.DueWithinSevenDays++
			}
			if matter.DueAt.Sub(asOf) <= 72*time.Hour || matter.Complexity == 5 {
				metrics.HighRiskMatters++
			}
		}
	}
	if metrics.ClosedMatters > 0 {
		metrics.AverageCycleTimeHours = totalCycle.Hours() / float64(metrics.ClosedMatters)
		metrics.SLARatePercent = float64(metrics.SLAOnTime) * 100 / float64(metrics.SLAEligible)
	}
	for assignee, open := range workloads {
		metrics.Workload = append(metrics.Workload, Workload{Assignee: assignee, Open: open})
	}
	sort.Slice(metrics.Workload, func(i, j int) bool {
		if metrics.Workload[i].Open == metrics.Workload[j].Open {
			return metrics.Workload[i].Assignee < metrics.Workload[j].Assignee
		}
		return metrics.Workload[i].Open > metrics.Workload[j].Open
	})
	return metrics, nil
}

func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "legal-analytics-engine"})
	})
	mux.HandleFunc("GET /api/v1/metrics", func(w http.ResponseWriter, _ *http.Request) {
		now := time.Now().UTC()
		sample := []Matter{
			{ID: "L-1001", Assignee: "A. Lawyer", Status: "open", OpenedAt: now.Add(-14 * 24 * time.Hour), DueAt: now.Add(48 * time.Hour), Complexity: 4},
			{ID: "L-1002", Assignee: "B. Counsel", Status: "open", OpenedAt: now.Add(-8 * 24 * time.Hour), DueAt: now.Add(12 * 24 * time.Hour), Complexity: 2},
			{ID: "L-1003", Assignee: "A. Lawyer", Status: "closed", OpenedAt: now.Add(-30 * 24 * time.Hour), DueAt: now.Add(-10 * 24 * time.Hour), ClosedAt: now.Add(-12 * 24 * time.Hour), Complexity: 3},
		}
		metrics, err := Analyze(sample, now)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, metrics)
	})
	mux.HandleFunc("POST /api/v1/metrics", func(w http.ResponseWriter, r *http.Request) {
		var request MetricsRequest
		if err := decodeJSON(w, r, &request); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		metrics, err := Analyze(request.Matters, request.AsOf)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, metrics)
	})
	return platform.Wrap(mux, "eco-legal-analytics-engine")
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("invalid JSON: multiple values")
		}
		return fmt.Errorf("invalid JSON: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
