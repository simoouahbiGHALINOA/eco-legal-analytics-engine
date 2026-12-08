package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-legal-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "filing", Priority: 5},
		{ID: "secondary", Action: "filing", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Legal operations: %v\n", result.Accepted)
}
