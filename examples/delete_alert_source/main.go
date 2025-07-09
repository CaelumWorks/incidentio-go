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
	alertSourceID := os.Getenv("ALERT_SOURCE_ID")

	if apiKey == "" || alertSourceID == "" {
		log.Fatal("INCIDENTIO_API_KEY and ALERT_SOURCE_ID must be set")
	}

	client := incidentio.NewClient(apiKey)

	fmt.Printf("Deleting alert source %s...\n", alertSourceID)
	err := client.AlertSource.Delete(context.Background(), alertSourceID)
	if err != nil {
		log.Fatalf("Error deleting alert source: %v", err)
	}

	fmt.Printf("Successfully deleted alert source %s.\n", alertSourceID)
}
