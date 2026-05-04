# Simple Makefile for a Go project

# Build the application
all: build test

build:
	@echo "Building..."
	
	
	@go build -o main cmd/forum/main.go

# Run the application
run:
	@go run cmd/forum/main.go

# Test the application
test:
	@echo "Testing..."
	@go test ./... -v

# Clean the binary
clean:
	@echo "Cleaning..."
	@rm -f main

# Live Reload
watch:
	@if command -v air > /dev/null; then \
            air; \
            echo "Watching...";\
        else \
            read -p "Go's 'air' is not installed on your machine. Do you want to install it? [Y/n] " choice; \
            if [ "$$choice" != "n" ] && [ "$$choice" != "N" ]; then \
                go install github.com/air-verse/air@latest; \
                air; \
                echo "Watching...";\
            else \
                echo "You chose not to install air. Exiting..."; \
                exit 1; \
            fi; \
        fi

# Docker build
docker-build:
	@echo "Building Docker image..."
	@docker build -t forum:latest .
	@echo "Docker image built successfully!"

# Docker run
docker-run:
	@echo "Running Docker container..."
	@docker run -p 8080:8080 --name forum-container forum:latest

# Docker up (build and run)
docker-up: docker-build docker-run
	@echo "Forum is running on http://localhost:8080"

# Docker stop
docker-stop:
	@echo "Stopping Docker container..."
	@docker stop forum-container
	@docker rm forum-container
	@echo "Container stopped and removed!"

# Docker clean (remove image)
docker-clean:
	@echo "Removing Docker image..."
	@docker rmi forum:latest
	@echo "Docker image removed!"

.PHONY: all build run test clean watch docker-build docker-run docker-up docker-stop docker-clean
