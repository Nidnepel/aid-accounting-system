-include .env.demo.local

APP_BIN := ./bin/aid-accounting-system
TOOLS_BIN_DIR := $(CURDIR)/bin
TOOLS_CACHE_DIR := $(CURDIR)/.cache
GO_PATH_DIR := $(TOOLS_CACHE_DIR)/gopath
GO_BUILD_CACHE := $(TOOLS_CACHE_DIR)/go-build
GO_MOD_CACHE := $(TOOLS_CACHE_DIR)/gomod
GOLANGCI_LINT_CACHE := $(TOOLS_CACHE_DIR)/golangci-lint
GOLANGCI_LINT_VERSION ?= v1.64.8
GOLANGCI_LINT_PACKAGE := github.com/golangci/golangci-lint/cmd/golangci-lint
GOLANGCI_LINT ?= $(TOOLS_BIN_DIR)/golangci-lint
MOCKERY ?= $(HOME)/go/bin/mockery
MOCKERY_PACKAGE ?=
MOCKERY_INTERFACE ?=
MOCKERY_OUTPUT ?=
TEST_COVER_PROFILE ?= $(TOOLS_CACHE_DIR)/coverage.out
TOOLS_GOPROXY ?= https://proxy.golang.org,direct
GO_TOOL_ENV = GOPROXY=$(TOOLS_GOPROXY) GOPATH=$(GO_PATH_DIR) GOCACHE=$(GO_BUILD_CACHE) GOMODCACHE=$(GO_MOD_CACHE)
GO_DIRS := cmd internal tests
GOFILES := $(shell find $(GO_DIRS) -type f -name '*.go' 2>/dev/null)
DEMO_SLICE ?= s1
DEMO_APP_PORT ?= 8080
DEMO_DATABASE_DSN ?= postgres://aid_accounting:aid_accounting@localhost:5432/aid_accounting?sslmode=disable
DEMO_SESSION_SECRET ?= demo-session-secret
DEMO_STORAGE_ROOT ?= ./storage/uploads
DEMO_APP_TIMEZONE ?= Europe/Moscow
DEMO_VK_API_TOKEN ?=
DEMO_VK_PEER_ID ?=
DEMO_VK_ENABLED ?= $(if $(strip $(DEMO_VK_API_TOKEN)),true,false)

.PHONY: tooling-dirs build run test test-cover test-smoke vet lint lint-install fmt fmt-check verify verify-slice quality mocks compose-up compose-down compose-logs demo-db-up demo-db-down demo-reset demo-seed demo-info demo-run demo-smoke demo-s0 demo-s1 demo-s2 demo-s3 demo-s4 demo-s5 demo-s6 demo-s7

tooling-dirs:
	@mkdir -p $(TOOLS_BIN_DIR) $(GO_PATH_DIR) $(GO_BUILD_CACHE) $(GO_MOD_CACHE) $(GOLANGCI_LINT_CACHE)

$(GOLANGCI_LINT): tooling-dirs
	env $(GO_TOOL_ENV) GOBIN=$(TOOLS_BIN_DIR) go install $(GOLANGCI_LINT_PACKAGE)@$(GOLANGCI_LINT_VERSION)

build: tooling-dirs
	env $(GO_TOOL_ENV) go build -o $(APP_BIN) ./cmd/server

run: tooling-dirs
	env $(GO_TOOL_ENV) go run ./cmd/server

test: tooling-dirs
	env $(GO_TOOL_ENV) go test ./...

test-cover: tooling-dirs
	@mkdir -p $(dir $(TEST_COVER_PROFILE))
	env $(GO_TOOL_ENV) go test -coverprofile=$(TEST_COVER_PROFILE) ./...
	env $(GO_TOOL_ENV) go tool cover -func=$(TEST_COVER_PROFILE)

test-smoke: tooling-dirs
	env $(GO_TOOL_ENV) go test ./tests/smoke

vet: tooling-dirs
	env $(GO_TOOL_ENV) go vet ./...

lint-install: $(GOLANGCI_LINT)

lint: $(GOLANGCI_LINT)
	env $(GO_TOOL_ENV) GOLANGCI_LINT_CACHE=$(GOLANGCI_LINT_CACHE) $(GOLANGCI_LINT) run

fmt:
	@if [ -n "$(GOFILES)" ]; then \
		gofmt -w $(GOFILES); \
	fi

fmt-check:
	@if [ -n "$(GOFILES)" ]; then \
		out="$$(gofmt -l $(GOFILES))"; \
		if [ -n "$$out" ]; then \
			echo "$$out"; \
			exit 1; \
		fi; \
	fi

verify: fmt-check vet build lint test-smoke test

mocks:
	@if [ -z "$(MOCKERY_PACKAGE)" ] || [ -z "$(MOCKERY_INTERFACE)" ]; then \
		echo 'Usage: make mocks MOCKERY_PACKAGE=internal/messaging MOCKERY_INTERFACE=RecipientRepository [MOCKERY_OUTPUT=internal/messaging/mocks]'; \
		exit 1; \
	fi
	@out="$${MOCKERY_OUTPUT:-$(MOCKERY_PACKAGE)/mocks}"; \
	$(MOCKERY) --config .mockery.yaml --dir $(MOCKERY_PACKAGE) --output "$$out" --name $(MOCKERY_INTERFACE)

verify-slice:
	@if [ -z "$(PACKAGES)" ]; then \
		echo 'Usage: make verify-slice PACKAGES="./internal/access ./internal/web" [SMOKE="-run TestName -v"]'; \
		exit 1; \
	fi
	@$(MAKE) fmt-check
	env $(GO_TOOL_ENV) go test $(PACKAGES)
	env $(GO_TOOL_ENV) go vet ./...
	env $(GO_TOOL_ENV) go build ./cmd/server
	@$(MAKE) lint
	@if [ -n "$(SMOKE)" ]; then \
		env $(GO_TOOL_ENV) go test ./tests/smoke $(SMOKE); \
	else \
		echo 'SMOKE not set: run a relevant smoke test or document a manual smoke check in docs/acceptance-checklist.md.'; \
	fi
	env $(GO_TOOL_ENV) go test ./...

quality: verify

compose-up:
	docker compose up --build

compose-down:
	docker compose down

compose-logs:
	docker compose logs -f

demo-db-up:
	docker compose up -d --wait db

demo-db-down:
	docker compose stop db

demo-reset:
	env $(GO_TOOL_ENV) AAS_DATABASE_DSN=$(DEMO_DATABASE_DSN) AAS_DEMO_CENTRAL_VK_PEER_ID=$(DEMO_VK_PEER_ID) AAS_DEMO_REGIONAL_VK_PEER_ID=$(DEMO_VK_PEER_ID) go run ./cmd/demo-seed --slice $(DEMO_SLICE) --reset --migrate

demo-seed:
	env $(GO_TOOL_ENV) AAS_DATABASE_DSN=$(DEMO_DATABASE_DSN) AAS_DEMO_CENTRAL_VK_PEER_ID=$(DEMO_VK_PEER_ID) AAS_DEMO_REGIONAL_VK_PEER_ID=$(DEMO_VK_PEER_ID) go run ./cmd/demo-seed --slice $(DEMO_SLICE)

demo-info:
	env $(GO_TOOL_ENV) AAS_DEMO_CENTRAL_VK_PEER_ID=$(DEMO_VK_PEER_ID) AAS_DEMO_REGIONAL_VK_PEER_ID=$(DEMO_VK_PEER_ID) go run ./cmd/demo-seed --slice $(DEMO_SLICE) --info

demo-run:
	env $(GO_TOOL_ENV) \
	AAS_APP_PORT=$(DEMO_APP_PORT) \
	AAS_DATABASE_DSN=$(DEMO_DATABASE_DSN) \
	AAS_SESSION_SECRET=$(DEMO_SESSION_SECRET) \
	AAS_STORAGE_ROOT=$(DEMO_STORAGE_ROOT) \
	AAS_APP_TIMEZONE=$(DEMO_APP_TIMEZONE) \
	AAS_VK_ENABLED=$(DEMO_VK_ENABLED) \
	AAS_VK_API_TOKEN=$(DEMO_VK_API_TOKEN) \
	go run ./cmd/server

demo-smoke:
	@if [ "$(DEMO_SLICE)" = "s0" ]; then \
		env $(GO_TOOL_ENV) go test ./tests/smoke -run TestS0RoleRoutingSmoke -v; \
	elif [ "$(DEMO_SLICE)" = "s1" ]; then \
		env $(GO_TOOL_ENV) go test ./tests/smoke -run TestS1CentralIntakeSmoke -v; \
	elif [ "$(DEMO_SLICE)" = "s2" ]; then \
		env $(GO_TOOL_ENV) go test ./tests/smoke -run TestS2ShipmentCreationSmoke -v; \
	elif [ "$(DEMO_SLICE)" = "s3" ]; then \
		env $(GO_TOOL_ENV) go test ./tests/smoke -run TestS3ShipmentReceptionSmoke -v; \
	elif [ "$(DEMO_SLICE)" = "s4" ]; then \
		env $(GO_TOOL_ENV) go test ./tests/smoke -run TestS4RegionalDistributionAndAlertsSmoke -v; \
	elif [ "$(DEMO_SLICE)" = "s5" ]; then \
		env $(GO_TOOL_ENV) go test ./tests/smoke -run TestS5ReplenishmentRequestSmoke -v; \
	elif [ "$(DEMO_SLICE)" = "s6" ]; then \
		env $(GO_TOOL_ENV) go test ./tests/smoke -run TestS6ReferenceDataManagementSmoke -v; \
	elif [ "$(DEMO_SLICE)" = "s7" ]; then \
		env $(GO_TOOL_ENV) go test ./tests/smoke -run TestS7AdminAccountManagementSmoke -v; \
	else \
		echo "Unsupported DEMO_SLICE=$(DEMO_SLICE). Use s0, s1, s2, s3, s4, s5, s6 or s7."; \
		exit 1; \
	fi

demo-s0:
	@$(MAKE) demo-db-up
	@$(MAKE) demo-reset DEMO_SLICE=s0
	@$(MAKE) demo-run

demo-s1:
	@$(MAKE) demo-db-up
	@$(MAKE) demo-reset DEMO_SLICE=s1
	@$(MAKE) demo-run

demo-s2:
	@$(MAKE) demo-db-up
	@$(MAKE) demo-reset DEMO_SLICE=s2
	@$(MAKE) demo-run

demo-s3:
	@$(MAKE) demo-db-up
	@$(MAKE) demo-reset DEMO_SLICE=s3
	@$(MAKE) demo-run

demo-s4:
	@$(MAKE) demo-db-up
	@$(MAKE) demo-reset DEMO_SLICE=s4
	@$(MAKE) demo-run

demo-s5:
	@$(MAKE) demo-db-up
	@$(MAKE) demo-reset DEMO_SLICE=s5
	@$(MAKE) demo-run

demo-s6:
	@$(MAKE) demo-db-up
	@$(MAKE) demo-reset DEMO_SLICE=s6
	@$(MAKE) demo-run

demo-s7:
	@$(MAKE) demo-db-up
	@$(MAKE) demo-reset DEMO_SLICE=s7
	@$(MAKE) demo-run
