# Ardan-style rbac service makefile
SHELL := /bin/bash

# ==============================================================================
# Go
# ==============================================================================
GOLANG := golang:1.22
APP_NAME := rbac
API_SERVICE_RBAC := api/services/rbac

# ==============================================================================
# Build
# ==============================================================================
build:
	go build -o bin/$(APP_NAME) ./$(API_SERVICE_RBAC)

# ==============================================================================
# Run
# ==============================================================================
run:
	go run ./$(API_SERVICE_RBAC)

# ==============================================================================
# Test and lint
# ==============================================================================
test:
	go test -count=1 ./...

test-race:
	CGO_ENABLED=1 go test -race -count=1 ./...

lint:
	go vet ./...
	staticcheck -checks=all ./...

vuln-check:
	govulncheck ./...

test-all: test lint vuln-check

# ==============================================================================
# Dependencies
# ==============================================================================
tidy:
	go mod tidy
	go mod vendor

deps-reset:
	git checkout -- go.mod go.sum
	go mod tidy
	go mod vendor

deps-list:
	go list -m -u -mod=readonly all

# ==============================================================================
# Dev tooling
# ==============================================================================
dev-gotooling:
	go install honnef.co/go/tools/cmd/staticcheck@latest
	go install golang.org/x/vuln/cmd/govulncheck@latest
	go install golang.org/x/tools/cmd/goimports@latest

# ==============================================================================
# Docker and Compose
# ==============================================================================
docker-build:
	docker build -f zarf/docker/Dockerfile.rbac -t rbac:latest .

compose-up:
	cd zarf/compose && docker compose up -d

compose-down:
	cd zarf/compose && docker compose down

compose-logs:
	cd zarf/compose && docker compose logs -f

# ==============================================================================
# Help
# ==============================================================================
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "  build         Build binary to bin/$(APP_NAME)"
	@echo "  run           Run RBAC service"
	@echo "  test          Run tests"
	@echo "  lint          Run vet and staticcheck"
	@echo "  tidy          go mod tidy and vendor"
	@echo "  docker-build  Build Docker image"
	@echo "  compose-up    Start stack with Docker Compose"
	@echo "  compose-down  Stop Docker Compose stack"
	@echo "  dev-gotooling Install linters and tools"
