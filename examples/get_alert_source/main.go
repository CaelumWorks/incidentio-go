package main

import (
	"context"
	"fmt"
	"log"
	"os"

	incidentio "github.com/CaelumWorks/incidentio-go"
)

func main() {
	apiKey := os.Getenv("INCIDENTIO_API_KEY")
	// The ID of the alert source to fetch.
	alertSourceID := os.Getenv("ALERT_SOURCE_ID")

	if apiKey == "" || alertSourceID == "" {
		log.Fatal("INCIDENTIO_API_KEY and ALERT_SOURCE_ID must be set")
	}

	client := incidentio.NewClient(apiKey)

	fmt.Printf("Fetching alert source %s...\n", alertSourceID)
	resp, err := client.AlertSource.Get(context.Background(), alertSourceID)
	if err != nil {
		log.Fatalf("Error getting alert source: %v", err)
	}

	fmt.Printf("Alert source details:\n")
	fmt.Printf("- ID: %s\n- Name: %s\n- SourceType: %s",
		resp.AlertSource.ID,
		resp.AlertSource.Name,
		resp.AlertSource.SourceType)
}
