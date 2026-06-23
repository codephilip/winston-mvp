.PHONY: build run dev frontend all clean deps install-services uninstall-services test test-unit test-security test-cover lint setup

# Build the Go router
build:
	go build -o bin/polymr ./cmd/polymr

# First-time setup: create .env and install the demo agent for Claude Code.
setup:
	@test -f .env || (cp .env.example .env && echo "Created .env — now edit it with your Slack tokens.")
	@mkdir -p $$HOME/.claude/agents
	@cp -n agents/demo.md $$HOME/.claude/agents/demo.md 2>/dev/null && echo "Installed demo agent -> ~/.claude/agents/demo.md" || echo "demo agent already installed"
	@echo "Setup done. Edit .env, then run: make run"

# Run the Go router (loads .env automatically)
run: build
	./bin/polymr

# Run Go router in dev mode with hot reload (requires air)
dev:
	air -c .air.toml || go run ./cmd/polymr

# Run the Next.js frontend
frontend:
	cd web && npm run dev

# Run both router and frontend
all:
	@echo "Starting Polymr..."
	@make run &
	@make frontend

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf web/.next/

# Install dependencies
deps:
	go mod tidy
	cd web && npm install

# Install background services (macOS launchd or Linux systemd)
install-services: build
	@bash scripts/install-services.sh

# Uninstall background services
uninstall-services:
	@bash scripts/uninstall-services.sh

# Run all tests
test:
	go test -v -race -count=1 ./internal/...

# Run unit tests only (excludes Security and Integration prefixed tests)
test-unit:
	go test -v -race -run 'Test[^S][^e][^c]' ./internal/...

# Run security tests only
test-security:
	go test -v -race -run TestSecurity ./internal/...

# Run tests with coverage report
test-cover:
	go test -coverprofile=coverage.out -covermode=atomic ./internal/...
	go tool cover -func=coverage.out
	@echo ""
	@echo "HTML report: go tool cover -html=coverage.out"

# Run Go linter
lint:
	go vet ./...
	@which golangci-lint > /dev/null 2>&1 && golangci-lint run || echo "Install golangci-lint for full linting"
