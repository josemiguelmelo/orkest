.DEFAULT_GOAL := help
.PHONY: help setup dev dev-once dev-agentctl dev-web db-up db-down db-logs auth-up lint-install lint fmt sqlc check build test-integration test-postgres test-recovery test-recovery-unit docker-agentctl-base docker-agentctl-opencode docker-agentctl-claude-code docker-agentctl-codex docker-agentctl-github-copilot docker-agentctl-kiro docker-agentctl-images docker-agentctl-push-local test-docker test-docker-session-restore test-docker-session-continuation check-runtime-boundaries

GOLANGCI_LINT_VERSION := v2.15.0
GOLANGCI_LINT := bin/tools/$(GOLANGCI_LINT_VERSION)/golangci-lint
SQLC_VERSION := v1.31.1
DOCKER ?= docker
REGISTRY_PORT ?= 5001
LOCAL_REGISTRY ?= localhost:$(REGISTRY_PORT)
CONTAINER_REGISTRY ?= registry:5000
AGENTCTL_REGISTRY_NAMESPACE ?= orkest
AGENTCTL_RUNTIME ?= opencode
AGENTCTL_ARGS ?=
QUALIFY_RUNTIME ?= .+
OPENCODE_VERSION = $(shell python3 -c 'import json; print(json.load(open("internal/contracts/runtimecatalog/versions.json"))["opencode"].removeprefix("opencode v"))')
CLAUDE_AGENT_ACP_VERSION = $(shell python3 -c 'import json; print(json.load(open("internal/contracts/runtimecatalog/versions.json"))["claude-code"])')
CODEX_ACP_VERSION = $(shell python3 -c 'import json; print(json.load(open("internal/contracts/runtimecatalog/versions.json"))["codex"])')
GITHUB_COPILOT_VERSION = $(shell python3 -c 'import json; print(json.load(open("internal/contracts/runtimecatalog/versions.json"))["github-copilot"])')
KIRO_VERSION = $(shell python3 -c 'import json; print(json.load(open("internal/contracts/runtimecatalog/versions.json"))["kiro"])')
AGENTCTL_BASE_IMAGE ?= orkest/agentctl-base:dev
AGENTCTL_OPENCODE_IMAGE ?= orkest/agentctl-opencode:$(OPENCODE_VERSION)
AGENTCTL_CLAUDE_CODE_IMAGE ?= orkest/agentctl-claude-code:$(CLAUDE_AGENT_ACP_VERSION)
AGENTCTL_CODEX_IMAGE ?= orkest/agentctl-codex:$(CODEX_ACP_VERSION)
AGENTCTL_GITHUB_COPILOT_IMAGE ?= orkest/agentctl-github-copilot:$(GITHUB_COPILOT_VERSION)
AGENTCTL_KIRO_IMAGE ?= orkest/agentctl-kiro:$(KIRO_VERSION)

help:
	@echo "setup             Install frontend dependencies"
	@echo "dev               Run backend with Air auto-reload"
	@echo "dev-once          Run backend once without auto-reload"
	@echo "dev-agentctl      Run agentctl (AGENTCTL_RUNTIME=opencode|claude-code|codex|github-copilot|kiro, AGENTCTL_ARGS=...)"
	@echo "dev-web           Run frontend (separate terminal)"
	@echo "db-up / db-down   Start / stop PostgreSQL (retains data)"
	@echo "db-logs           Follow PostgreSQL logs"
	@echo "auth-up           Start local Keycloak"
	@echo "fmt               Format Go code"
	@echo "lint-install      Install pinned golangci-lint locally (requires curl)"
	@echo "lint              Run Go linters and formatting checks"
	@echo "sqlc              Regenerate PostgreSQL query code"
	@echo "check             Check lint, tests, frontend types, builds"
	@echo "build             Build both Go binaries and frontend"
	@echo "test-runtime-conformance Run shared provider and recovery contracts with race detection"
	@echo "qualify-runtime   Run strict live provider qualification (requires credentials/test endpoints)"
	@echo "check-runtime-boundaries Enforce runtime profile and communication dependencies"
	@echo "test-recovery-unit Run deterministic session/queue/recovery tests with race detection"
	@echo "test-recovery      Also verify real OpenCode continuation (requires explicit model and credentials)"
	@echo "test-runtime-usage Verify real usage and same-session continuation for an explicitly selected runtime/model"
	@echo "test-task-cost-accounting Run connected worker/journal/PostgreSQL/API recovery qualification (DATABASE_URL required)"
	@echo "test-task-cost-accounting-browser Also verify recovered costs in desktop/mobile browsers"
	@echo "test-postgres     Test PostgreSQL repositories (requires DATABASE_URL or all POSTGRES_* settings)"
	@echo "docker-agentctl-images Build the agentctl base and separate runtime images"
	@echo "docker-agentctl-push-local Build and push runtime images to the local registry"
	@echo "test-docker       Run shared executor Docker lifecycle, restore and mount checks"
	@echo "test-docker-session-restore Run Docker session storage restore with an explicit model"
	@echo "test-docker-session-continuation Credentialed Docker restore/follow-up using an explicit model"

setup:
	npm --prefix web ci

dev:
	go tool air -c .air.toml

dev-once:
	go run ./cmd/server

dev-agentctl:
	go run ./cmd/agentctl -runtime $(AGENTCTL_RUNTIME) $(AGENTCTL_ARGS)

dev-web:
	npm --prefix web run dev

db-up:
	docker compose up -d --wait postgres

db-down:
	docker compose down

db-logs:
	docker compose logs -f postgres

auth-up:
	docker compose up -d keycloak

$(GOLANGCI_LINT):
	mkdir -p bin/tools/$(GOLANGCI_LINT_VERSION)
	curl -sSfL https://golangci-lint.run/install.sh -o bin/tools/$(GOLANGCI_LINT_VERSION)/install.sh
	sh bin/tools/$(GOLANGCI_LINT_VERSION)/install.sh -b bin/tools/$(GOLANGCI_LINT_VERSION) $(GOLANGCI_LINT_VERSION)

lint-install: $(GOLANGCI_LINT)

lint: $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) run ./cmd/... ./internal/...

fmt: $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) fmt ./cmd/... ./internal/... ./db/...

sqlc:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate

check: check-runtime-boundaries lint
	go test ./cmd/... ./internal/... ./db/... -timeout=3m
	npm --prefix web run check:generated
	npm --prefix web run lint
	npm --prefix web run test
	npm --prefix web run typecheck
	$(MAKE) build

build:
	go build -o bin/orkest ./cmd/server
	go build -o bin/agentctl ./cmd/agentctl
	npm --prefix web run build

check-runtime-boundaries:
	python3 tools/runtime/check_runtime_boundaries.py
	python3 -m unittest discover -s tools/architecture -p '*_test.py'
	python3 tools/architecture/check_dependencies.py

test-integration:
	go test -tags=integration ./tests/integration -count=1 -timeout=5m

test-postgres:
	@{ test -n "$$DATABASE_URL" || { test -n "$$POSTGRES_HOST" && test -n "$$POSTGRES_PORT" && test -n "$$POSTGRES_USERNAME" && test -n "$$POSTGRES_PASSWORD" && test -n "$$POSTGRES_DB"; }; } || (echo "Set DATABASE_URL or all POSTGRES_HOST, POSTGRES_PORT, POSTGRES_USERNAME, POSTGRES_PASSWORD, and POSTGRES_DB values; start PostgreSQL with make db-up"; exit 1)
	go test ./internal/adapters/postgres -run 'TestPostgresRepositories|TestSessionMigrations|TestExecutionProfileMigration' -count=1 -timeout=3m

docker-agentctl-base:
	$(DOCKER) build -f build/docker/agentctl-base.Dockerfile -t $(AGENTCTL_BASE_IMAGE) .

docker-agentctl-opencode: docker-agentctl-base
	$(DOCKER) build -f build/docker/agentctl-opencode.Dockerfile --build-arg AGENTCTL_BASE_IMAGE=$(AGENTCTL_BASE_IMAGE) -t $(AGENTCTL_OPENCODE_IMAGE) .

docker-agentctl-claude-code: docker-agentctl-base
	$(DOCKER) build -f build/docker/agentctl-claude-code.Dockerfile --build-arg AGENTCTL_BASE_IMAGE=$(AGENTCTL_BASE_IMAGE) -t $(AGENTCTL_CLAUDE_CODE_IMAGE) .

docker-agentctl-codex: docker-agentctl-base
	$(DOCKER) build -f build/docker/agentctl-codex.Dockerfile --build-arg AGENTCTL_BASE_IMAGE=$(AGENTCTL_BASE_IMAGE) -t $(AGENTCTL_CODEX_IMAGE) .

docker-agentctl-github-copilot: docker-agentctl-base
	$(DOCKER) build -f build/docker/agentctl-github-copilot.Dockerfile --build-arg AGENTCTL_BASE_IMAGE=$(AGENTCTL_BASE_IMAGE) -t $(AGENTCTL_GITHUB_COPILOT_IMAGE) .

docker-agentctl-kiro: docker-agentctl-base
	$(DOCKER) build -f build/docker/agentctl-kiro.Dockerfile --build-arg AGENTCTL_BASE_IMAGE=$(AGENTCTL_BASE_IMAGE) -t $(AGENTCTL_KIRO_IMAGE) .

docker-agentctl-images: docker-agentctl-opencode docker-agentctl-claude-code docker-agentctl-codex docker-agentctl-github-copilot docker-agentctl-kiro

docker-agentctl-push-local: docker-agentctl-images
	$(DOCKER) compose up -d registry
	$(DOCKER) tag $(AGENTCTL_OPENCODE_IMAGE) $(LOCAL_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-opencode:$(OPENCODE_VERSION)
	$(DOCKER) push $(LOCAL_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-opencode:$(OPENCODE_VERSION)
	$(DOCKER) tag $(AGENTCTL_OPENCODE_IMAGE) $(CONTAINER_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-opencode:$(OPENCODE_VERSION)
	$(DOCKER) tag $(AGENTCTL_CLAUDE_CODE_IMAGE) $(LOCAL_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-claude-code:$(CLAUDE_AGENT_ACP_VERSION)
	$(DOCKER) push $(LOCAL_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-claude-code:$(CLAUDE_AGENT_ACP_VERSION)
	$(DOCKER) tag $(AGENTCTL_CLAUDE_CODE_IMAGE) $(CONTAINER_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-claude-code:$(CLAUDE_AGENT_ACP_VERSION)
	$(DOCKER) tag $(AGENTCTL_CODEX_IMAGE) $(LOCAL_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-codex:$(CODEX_ACP_VERSION)
	$(DOCKER) push $(LOCAL_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-codex:$(CODEX_ACP_VERSION)
	$(DOCKER) tag $(AGENTCTL_CODEX_IMAGE) $(CONTAINER_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-codex:$(CODEX_ACP_VERSION)
	$(DOCKER) tag $(AGENTCTL_GITHUB_COPILOT_IMAGE) $(LOCAL_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-github-copilot:$(GITHUB_COPILOT_VERSION)
	$(DOCKER) push $(LOCAL_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-github-copilot:$(GITHUB_COPILOT_VERSION)
	$(DOCKER) tag $(AGENTCTL_GITHUB_COPILOT_IMAGE) $(CONTAINER_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-github-copilot:$(GITHUB_COPILOT_VERSION)
	$(DOCKER) tag $(AGENTCTL_KIRO_IMAGE) $(LOCAL_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-kiro:$(KIRO_VERSION)
	$(DOCKER) push $(LOCAL_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-kiro:$(KIRO_VERSION)
	$(DOCKER) tag $(AGENTCTL_KIRO_IMAGE) $(CONTAINER_REGISTRY)/$(AGENTCTL_REGISTRY_NAMESPACE)/agentctl-kiro:$(KIRO_VERSION)

test-docker: docker-agentctl-images
	AGENTCTL_OPENCODE_IMAGE=$(AGENTCTL_OPENCODE_IMAGE) go test -tags=docker ./tests/integration -run '^(TestDockerEngineSharedAgentctlLifecycle|TestDockerEngineSharedAgentctlHostMounts)$$' -count=1 -timeout=3m

.PHONY: test-docker-session-restore
test-docker-session-restore: docker-agentctl-images
	@{ test -n "$$ORKEST_DOCKER_TEST_MODEL_PROVIDER" && test -n "$$ORKEST_DOCKER_TEST_MODEL_ID"; } || (echo "Set ORKEST_DOCKER_TEST_MODEL_PROVIDER and ORKEST_DOCKER_TEST_MODEL_ID to a model available to OpenCode"; exit 1)
	AGENTCTL_OPENCODE_IMAGE=$(AGENTCTL_OPENCODE_IMAGE) go test -tags=docker ./tests/integration -run '^TestDockerSessionRestore$$' -count=1 -timeout=5m -v

.PHONY: test-docker-session-continuation
test-docker-session-continuation: docker-agentctl-images
	@{ test -n "$$ORKEST_DOCKER_TEST_MODEL_PROVIDER" && test -n "$$ORKEST_DOCKER_TEST_MODEL_ID"; } || (echo "Set ORKEST_DOCKER_TEST_MODEL_PROVIDER and ORKEST_DOCKER_TEST_MODEL_ID to explicitly select the model used by the continuation test"; exit 1)
	AGENTCTL_OPENCODE_IMAGE=$(AGENTCTL_OPENCODE_IMAGE) go test -tags=docker ./tests/integration -run '^TestDockerLegacyCheckoutContinuation$$' -count=1 -timeout=5m -v

test-recovery-unit:
	go test -race ./cmd/agentctl ./internal/agentctl/... ./internal/adapters/runtime/... ./internal/adapters/http/agentctl/... ./internal/adapters/runnerclient/... ./internal/server/orchestration -run 'Restore|Recovery|Queue|Session|Delivery|Claim' -count=1 -timeout=3m

test-recovery: test-recovery-unit
	@{ test -n "$$ORKEST_OPENCODE_BINARY" && test -n "$$ORKEST_TEST_MODEL_PROVIDER" && test -n "$$ORKEST_TEST_MODEL_ID"; } || (echo "Set ORKEST_OPENCODE_BINARY, ORKEST_TEST_MODEL_PROVIDER, ORKEST_TEST_MODEL_ID and grant credentials with ORKEST_TEST_PROVIDER_ENV; real continuation is unverified without them"; exit 1)
	go test -tags=integration ./tests/integration -run 'TestOpenCodeHandshake|TestOpenCodeStdioMCPHandshake|TestOpenCodeContinuation' -count=1 -timeout=5m -v

.PHONY: test-runtime-usage
# Sends real prompts only to the explicitly selected pinned runtime/model.
test-runtime-usage:
	@{ test -n "$$ORKEST_USAGE_TEST_RUNTIME" && test -n "$$ORKEST_USAGE_TEST_BINARY" && test -n "$$ORKEST_TEST_MODEL_PROVIDER" && test -n "$$ORKEST_TEST_MODEL_ID"; } || (echo "Set ORKEST_USAGE_TEST_RUNTIME, ORKEST_USAGE_TEST_BINARY, ORKEST_TEST_MODEL_PROVIDER, ORKEST_TEST_MODEL_ID and explicitly grant credential names with ORKEST_TEST_PROVIDER_ENV"; exit 1)
	go test ./tests/integration -run '^TestRuntimeUsageContinuation$$' -count=1 -timeout=4m -v

.PHONY: test-task-cost-accounting test-task-cost-accounting-browser
test-task-cost-accounting:
	@test -n "$$DATABASE_URL" || (echo "Set DATABASE_URL to a PostgreSQL test database; this target creates and removes an isolated schema"; exit 1)
	go test -race ./tests/integration -run '^TestTaskCostAccountingRecovery$$' -count=1 -timeout=3m -v

test-task-cost-accounting-browser: build
	@test -n "$$DATABASE_URL" || (echo "Set DATABASE_URL to a PostgreSQL test database and install pinned Playwright Chromium"; exit 1)
	ORKEST_COST_BROWSER=1 go test -race ./tests/integration -run '^TestTaskCostAccountingRecovery$$' -count=1 -timeout=3m -v

.PHONY: test-runtime-conformance qualify-runtime
test-runtime-conformance:
	python3 -m unittest discover -s tools/runtime -p '*_test.py'
	$(MAKE) check-runtime-boundaries
	go test -race ./cmd/agentctl ./internal/agentctl/... ./internal/adapters/runtime/... ./internal/adapters/http/agentctl/... ./internal/adapters/runnerclient/... ./internal/server/orchestration ./internal/contracts/runtimecatalog -count=1 -timeout=3m

# Intentionally strict: credentials, test prompts, and external MCP evidence are
# prerequisites; this target never substitutes fixture tests or skips a runtime.
qualify-runtime:
	ORKEST_RUNTIME_CONFORMANCE=live go test ./internal/agentctl/runtime -run '^TestRuntimeConformance/$(QUALIFY_RUNTIME)$$' -count=1 -timeout=5m -v

.PHONY: test-image-composition
# Requires buildctl, built agentctl-base, registry:3, and moby/buildkit:v0.34.1.
test-image-composition:
	go test -tags=docker ./internal/adapters/imagebuild/docker -run '^TestDockerImageComposition$$' -count=1 -v

.PHONY: docker-task-editor-images test-task-editor-backend
docker-task-editor-images:
	$(DOCKER) build -f build/docker/task-editor.Dockerfile --target editor -t orkest/task-editor:4.145.2 .
	$(DOCKER) build -f build/docker/task-editor.Dockerfile --target readonly -t orkest/task-editor:4.145.2-ro .

test-task-editor-backend: docker-task-editor-images
	go test -tags=docker ./tests/integration -run '^TestDockerEngineSharedEditorLifecycle$$' -count=1 -timeout=3m -v
	go test -tags=docker ./internal/adapters/http/server -run '^TestDockerEditorGatewayBrowser$$' -count=1 -timeout=4m -v

.PHONY: test-task-editor-security
test-task-editor-security: docker-task-editor-images
	go test -tags=docker ./tests/integration -run '^TestDockerEngineEditorsUsePrivateNetworksAndRelayTokens$$' -count=1 -timeout=3m -v
