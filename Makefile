# Makefile for the incident-go project

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOINSTALL=$(GOCMD) install
LINTCMD=golangci-lint

# Project variables
BINARY_NAME=incident-go-example
PROJECT_DIR=.
CMD_DIR=$(PROJECT_DIR)/cmd

# Linting
# Make sure you have golangci-lint installed:
# https://golangci-lint.run/usage/install/
LINT_TARGETS := $(shell find . -name '*.go' -not -path "./vendor/*")

.PHONY: all build test clean lint help

all: help

## --------------------------------------
## Development
## --------------------------------------

build: ## Build the project (if there's a main package)
	@echo "Building..."
	@# This target is a placeholder. Adapt if you have a main command.

test: ## Run tests
	@echo "Running tests..."
	@$(GOTEST) -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	@$(GOTEST) -cover -coverprofile=coverage.out ./...
	@$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint: ## Lint the code
	@echo "Linting code..."
	@$(LINTCMD) run ./...

## --------------------------------------
## Dependencies
## --------------------------------------

deps: ## Install dependencies
	@echo "Installing dependencies..."
	@$(GOGET) -v -t -d ./...

tidy: ## Tidy go.mod and go.sum
	@echo "Tidying go modules..."
	@$(GOCMD) mod tidy

## --------------------------------------
## Examples
## --------------------------------------

run-example-create-alert-source: ## Run the create_alert_source example
	@echo "Running create_alert_source example..."
	@echo "Ensure INCIDENTIO_API_KEY environment variable is set."
	@$(GOCMD) run ./examples/create_alert_source/main.go

run-example-list-alert-sources: ## Run the list_alert_sources example
	@echo "Running list_alert_sources example..."
	@echo "Ensure INCIDENTIO_API_KEY environment variable is set."
	@$(GOCMD) run ./examples/list_alert_sources/main.go

run-example-get-alert-source: ## Run the get_alert_source example
	@echo "Running get_alert_source example..."
	@echo "Ensure INCIDENTIO_API_KEY and ALERT_SOURCE_ID are set."
	@$(GOCMD) run ./examples/get_alert_source/main.go

run-example-update-alert-source: ## Run the update_alert_source example
	@echo "Running update_alert_source example..."
	@echo "Ensure INCIDENTIO_API_KEY and ALERT_SOURCE_ID are set."
	@$(GOCMD) run ./examples/update_alert_source/main.go

run-example-delete-alert-source: ## Run the delete_alert_source example
	@echo "Running delete_alert_source example..."
	@echo "Ensure INCIDENTIO_API_KEY and ALERT_SOURCE_ID are set."
	@$(GOCMD) run ./examples/delete_alert_source/main.go

## --------------------------------------
## Housekeeping
## --------------------------------------

clean: ## Clean up build artifacts
	@echo "Cleaning..."
	@$(GOCLEAN)
	@rm -f coverage.out coverage.html

help: ## Display this help screen
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'