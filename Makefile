.PHONY: build run test test-repo test-service test-all test-race test-coverage test-coverage-repo test-coverage-service test-full clean security

APP_NAME=blog-api
COVERAGE_FILE=coverage.out
COVERAGE_HTML=coverage.html
COVERAGE_REPO=coverage_repo.out
COVERAGE_SERVICE=coverage_service.out

build:
	go build -o $(APP_NAME) ./cmd/api/main.go

run: build
	./$(APP_NAME)

run-docker:
	docker-compose up -d --build

stop-docker:
	docker-compose down

test-repo:
	go test -v ./internal/repository/...

test-service:
	go test -v ./internal/service/...

test-all: test-repo test-service
	@echo "All tests passed"

test: test-all

test-race:
	@echo "Running tests with race detector..."
	@echo "Running repository tests..."
	go test -race -v ./internal/repository/...
	@echo "Running service tests..."
	go test -race -v ./internal/service/...
	@echo "Race tests passed"

test-coverage-repo:
	@echo "Generating coverage for repository..."
	go test -coverprofile=$(COVERAGE_REPO) -covermode=atomic ./internal/repository/...
	go tool cover -func=$(COVERAGE_REPO)
	go tool cover -html=$(COVERAGE_REPO) -o coverage_repo.html
	@echo "Repository coverage:"
	@go tool cover -func=$(COVERAGE_REPO) | grep total

test-coverage-service:
	@echo "Generating coverage for service..."
	go test -coverprofile=$(COVERAGE_SERVICE) -covermode=atomic ./internal/service/...
	go tool cover -func=$(COVERAGE_SERVICE)
	go tool cover -html=$(COVERAGE_SERVICE) -o coverage_service.html
	@echo "Service coverage:"
	@go tool cover -func=$(COVERAGE_SERVICE) | grep total

test-coverage: test-coverage-repo test-coverage-service
	@echo "Generating combined coverage report..."
	@echo "mode: atomic" > $(COVERAGE_FILE)
	@tail -n +2 $(COVERAGE_REPO) >> $(COVERAGE_FILE) 2>/dev/null || true
	@tail -n +2 $(COVERAGE_SERVICE) >> $(COVERAGE_FILE) 2>/dev/null || true
	go tool cover -func=$(COVERAGE_FILE)
	go tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	@echo "Combined coverage report generated: $(COVERAGE_HTML)"
	@echo "Total coverage:"
	@go tool cover -func=$(COVERAGE_FILE) | grep total

test-full: test-race test-coverage
	@echo "All tests with coverage and race detection completed"

test-quick: test-repo test-service
	@echo "Quick tests passed"

security:
	@echo "Running full security check..."
	gosec ./...

clean:
	rm -f $(APP_NAME)
	rm -f $(COVERAGE_FILE)
	rm -f $(COVERAGE_HTML)
	rm -f $(COVERAGE_REPO)
	rm -f $(COVERAGE_SERVICE)
	rm -f coverage_repo.html
	rm -f coverage_service.html
	go clean -cache
	go clean -testcache