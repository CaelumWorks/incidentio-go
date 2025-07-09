package main

import (
	"context"
	"fmt"
	"log"
	"os"

	incidentio "github.com/CaelumWorks/incidentio-go"
)

func main() {
	// For security, we get the API key from an environment variable.
	apiKey := os.Getenv("INCIDENTIO_API_KEY")
	if apiKey == "" {
		log.Fatal("INCIDENTIO_API_KEY environment variable not set")
	}

	// Create a new client.
	client := incidentio.NewClient(apiKey)

	// List all alert sources.
	fmt.Println("Fetching alert sources...")
	resp, err := client.AlertSource.List(context.Background())
	if err != nil {
		// Example of handling a specific API error.
		if apiErr, ok := err.(*incidentio.APIError); ok {
			log.Fatalf("API Error: StatusCode=%d, Body=%s", apiErr.StatusCode, string(apiErr.Body))
		}
		log.Fatalf("Error listing alert sources: %v", err)
	}

	// Print the results.
	if len(resp.AlertSources) == 0 {
		fmt.Println("No alert sources found.")
		return
	}

	fmt.Printf("Found %d alert source(s):\n", len(resp.AlertSources))
	for _, source := range resp.AlertSources {
		fmt.Printf("- ID: %s, Name: %s, Source: %s\n", source.ID, source.Name, source.SourceType)
	}
}
