# Go Client Library for incident.io API

`incidentio-go` is a Go client library for interacting with the [incident.io](https://incident.io) v2 API. It provides a convenient and idiomatic way to work with incident.io API resources within your Go applications.

This client is designed to be robust, flexible, and easy to use, featuring fully-typed Go models for API objects and a clean service architecture.

## ✨ Features

- **Service-based Architecture**: Access different parts of the incident.io API through dedicated services (e.g., `client.AlertSource`).
- **Typed Go Models**: All API requests and responses are modeled with Go structs, providing type safety and auto-completion.
- **Configurable HTTP Client**: Customize the underlying HTTP client, set timeouts, or even override the base API URL for testing or enterprise environments.
- **Detailed Error Handling**: API errors are returned as a `incidentio.APIError`, containing the HTTP status code and response body for easier debugging.
- **Comprehensive Alerting Coverage**: Full CRUD support for Alert Sources.

## 🛠️ Installation

To install `incidentio-go`, use `go get`:

```bash
go get github.com/CaelumWorks/incidentio-go
```

## 🚀 Getting Started

### Authentication

First, you'll need an incident.io API key. You can generate one from your incident.io settings dashboard.

It is recommended to load the API key from an environment variable.

```bash
export INCIDENTIO_API_KEY="your-api-key-here"
```

### Initializing the Client

Create a new incident.io client using your API key.

```go
package main

import (
    "log"
    "os"
    "github.com/CaelumWorks/incidentio-go"
)

func main() {
    apiKey := os.Getenv("INCIDENTIO_API_KEY")
    if apiKey == "" {
        log.Fatal("INCIDENTIO_API_KEY environment variable not set")
    }

    client := incidentio.NewClient(apiKey)

    // You can now use the client to interact with the API.
    // e.g., client.AlertSource.List(context.Background())
}
```

### Client Options

You can configure the client with various options, such as providing a custom `http.Client` or setting a timeout.

```go
client := incidentio.NewClient(
    apiKey,
    incidentio.WithBaseURL("https://api.incident.io/v2/"), // Default
    incidentio.WithTimeout(30*time.Second),
)
```

## 📖 Usage

The following examples demonstrate how to use the AlertSource service.

### List Alert Sources

Retrieve a list of all alert sources in your organization.

```go
resp, err := client.AlertSource.List(context.Background())
if err != nil {
    log.Fatalf("Error listing alert sources: %v", err)
}

fmt.Printf("Found %d alert source(s):\n", len(resp.AlertSources))
for _, source := range resp.AlertSources {
    fmt.Printf("- ID: %s, Name: %s, Type: %s\n", source.ID, source.Name, source.SourceType)
}
```

### Get a Single Alert Source

Retrieve a specific alert source by its ID.

```go
alertSourceID := "01HPAJ8JV8CR6X55N1B1S6G8D8" // Replace with a real ID
resp, err := client.AlertSource.Get(context.Background(), alertSourceID)
if err != nil {
    log.Fatalf("Error getting alert source: %v", err)
}

fmt.Printf("Alert source details:\n")
fmt.Printf("- ID: %s\n- Name: %s\n- SourceType: %s\n",
    resp.AlertSource.ID,
    resp.AlertSource.Name,
    resp.AlertSource.SourceType)
```

### Create an Alert Source

Create a new alert source with a complex template. This example creates an alertmanager type alert source.

```go
createReq := incidentio.CreateAlertSourceRequest{
    Name:       "My API Alert",
    SourceType: "alertmanager",
    Template:   &incidentio.Template{
        // ... (define your template here)
    },
}

resp, err := client.AlertSource.Create(context.Background(), createReq)
if err != nil {
    if apiErr, ok := err.(*incidentio.APIError); ok {
        log.Fatalf("API Error creating alert source: StatusCode=%d, Body=%s", apiErr.StatusCode, string(apiErr.Body))
    }
    log.Fatalf("Error creating alert source: %v", err)
}

fmt.Printf("Successfully created alert source:\n")
fmt.Printf("- ID: %s\n- Name: %s\n", resp.AlertSource.ID, resp.AlertSource.Name)
```

### Update an Alert Source

Update an existing alert source. You only need to provide the fields you want to change.

```go
alertSourceID := "01HPAJ8JV8CR6X55N1B1S6G8D8" // Replace with a real ID
updateReq := incidentio.UpdateAlertSourceRequest{
    Name: "[UPDATED] My API Alert",
    // ... include other fields to update
}

resp, err := client.AlertSource.Update(context.Background(), alertSourceID, updateReq)
if err != nil {
    log.Fatalf("Error updating alert source: %v", err)
}

fmt.Printf("Successfully updated alert source:\n")
fmt.Printf("- ID: %s\n- Name: %s\n", resp.AlertSource.ID, resp.AlertSource.Name)
```

### Delete an Alert Source

Delete an alert source by its ID.

```go
alertSourceID := "01HPAJ8JV8CR6X55N1B1S6G8D8" // Replace with a real ID
err := client.AlertSource.Delete(context.Background(), alertSourceID)
if err != nil {
    log.Fatalf("Error deleting alert source: %v", err)
}

fmt.Printf("Successfully deleted alert source %s.\n", alertSourceID)
```

## 🗺️ API Coverage

This library is under active development. Current API coverage includes:

- [x] Alert Sources (`AlertSourceService`)
  - [x] List
  - [x] Get
  - [x] Create
  - [x] Update
  - [x] Delete

## 🤝 Contributing

Contributions are welcome! If you'd like to add a new API endpoint, fix a bug, or improve documentation, please feel free to:

1. Open an issue to discuss your idea.
2. Fork the repository and create your feature branch (`git checkout -b feature/my-new-feature`).
3. Commit your changes (`git commit -am 'Add some feature'`).
4. Push to the branch (`git push origin feature/my-new-feature`).
5. Open a Pull Request.

## 📜 License

This project is licensed under the MIT License. See the [LICENSE](./LICENSE) file for details.
