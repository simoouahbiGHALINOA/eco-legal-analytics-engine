package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/simoouahbiGHALINOA/eco-legal-analytics-engine/internal/analyticsengine"
)

func main() {
	now := time.Now().UTC()
	metrics, err := analyticsengine.Analyze([]analyticsengine.Matter{
		{ID: "MAT-001", Assignee: "A. Lawyer", Status: "open", OpenedAt: now.Add(-14 * 24 * time.Hour), DueAt: now.Add(48 * time.Hour), Complexity: 4},
		{ID: "MAT-002", Assignee: "B. Counsel", Status: "closed", OpenedAt: now.Add(-30 * 24 * time.Hour), DueAt: now.Add(-10 * 24 * time.Hour), ClosedAt: now.Add(-12 * 24 * time.Hour), Complexity: 3},
	}, now)
	if err != nil {
		log.Fatal(err)
	}
	output, err := json.MarshalIndent(metrics, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(output))
}
