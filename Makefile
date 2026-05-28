.PHONY: build run test lint clean docker-build docker-up docker-down fmt tidy-check rename-module

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_WEB=web
BINARY_WORKER=worker
BUILD_DIR=./bin

## build: Build both binaries
build:
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_WEB) ./cmd/web
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_WORKER) ./cmd/worker

## build-web: Build web binary
build-web:
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_WEB) ./cmd/web

## build-worker: Build worker binary
build-worker:
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_WORKER) ./cmd/worker

## run: Run the web server
run:
	$(GOCMD) run ./cmd/web -env .env

## test: Run all tests
test:
	$(GOTEST) -v -race -cover ./...

## test-coverage: Run tests with coverage report
test-coverage:
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

## lint: Run golangci-lint
lint:
	golangci-lint run ./...

## lint-fix: Run golangci-lint with auto-fix
lint-fix:
	golangci-lint run ./... --fix

## fmt: Format code
fmt:
	gofmt -w .
	goimports -w .

## tidy: Clean up go modules
tidy:
	$(GOMOD) tidy

## tidy-check: Check if go mod is tidy
tidy-check:
	$(GOMOD) tidy
	@git diff --exit-code go.mod go.sum

## rename-module: Rename the module path (usage: make rename-module NEW_MODULE=github.com/you/repo)
rename-module:
ifndef NEW_MODULE
	@echo "Error: NEW_MODULE is required. Usage: make rename-module NEW_MODULE=github.com/you/repo"
	@exit 1
endif
	@echo "Renaming module to $(NEW_MODULE)..."
	find . -name "*.go" -exec sed -i '' 's|github.com/choiruladamm/new-clean-arch|$(NEW_MODULE)|g' {} +
	sed -i '' 's|module github.com/choiruladamm/new-clean-arch|module $(NEW_MODULE)|g' go.mod
	@echo "Done! Run 'make tidy' to update dependencies."

## clean: Remove build artifacts
clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

## docker-build: Build Docker images
docker-build:
	docker-compose build

## docker-up: Start Docker containers
docker-up:
	docker-compose up --build

## docker-down: Stop Docker containers
docker-down:
	docker-compose down

## docker-logs: View Docker logs
docker-logs:
	docker-compose logs -f

## help: Show this help
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Build:"
	@echo "  build        - Build both binaries to ./bin/"
	@echo "  build-web    - Build web binary"
	@echo "  build-worker - Build worker binary"
	@echo ""
	@echo "Run:"
	@echo "  run          - Run web server (go run ./cmd/web -env .env)"
	@echo ""
	@echo "Test:"
	@echo "  test         - Run all tests (-v -race -cover)"
	@echo "  test-coverage- Run tests with HTML coverage report"
	@echo ""
	@echo "Lint:"
	@echo "  lint         - Run golangci-lint"
	@echo "  lint-fix     - Run golangci-lint with --fix"
	@echo "  fmt          - Format code (gofmt + goimports)"
	@echo ""
	@echo "Modules:"
	@echo "  tidy         - go mod tidy"
	@echo "  tidy-check   - Check if go mod is tidy"
	@echo "  rename-module- Rename module path (NEW_MODULE=github.com/you/repo)"
	@echo ""
	@echo "Docker:"
	@echo "  docker-build - docker-compose build"
	@echo "  docker-up    - docker-compose up --build"
	@echo "  docker-down  - docker-compose down"
	@echo "  docker-logs  - docker-compose logs -f"
	@echo ""
	@echo "Clean:"
	@echo "  clean        - Remove bin/ and coverage files"
