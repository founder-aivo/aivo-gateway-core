# AIVO Gateway Core — Makefile
# Usage: make <target>

.PHONY: build test cover lint docker-build docker-run deps

GO_MODULE := aivo-gateway-core
SERVER_PORT ?= 3000

# ─── Dependencies ─────────────────────────────────────────────
deps:
	go mod download
	go mod tidy
	@echo ""
	@echo "=== Phase 1 Locked Dependencies ==="
	@echo "github.com/gofiber/fiber/v2         :  $$(go list -m github.com/gofiber/fiber/v2)"
	@echo "github.com/dbos-inc/dbos-transact-golang  :  $$(go list -m github.com/dbos-inc/dbos-transact-golang)"
	@echo "github.com/jackc/pgx/v5            :  $$(go list -m github.com/jackc/pgx/v5)"
	@echo "github.com/redis/go-redis/v9      :  $$(go list -m github.com/redis/go-redis/v9)"
	@echo "github.com/shopspring/decimal     :  $$(go list -m github.com/shopspring/decimal)"
	@echo "github.com/go-playground/validator/v10  :  $$(go list -m github.com/go-playground/validator/v10)"
	@echo "github.com/getsentry/sentry-go    :  $$(go list -m github.com/getsentry/sentry-go)"
	@echo "google.golang.org/grpc            :  $$(go list -m google.golang.org/grpc)"
	@echo "google.golang.org/protobuf        :  $$(go list -m google.golang.org/protobuf)"

# ─── Build ───────────────────────────────────────────────────
build:
	CGO_ENABLED=0 go build -ldflags="-w -s" \
		-o bin/aivo-core-engine ./cmd/api/main.go

# ─── Testing ──────────────────────────────────────────────────
test:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

# ─── Coverage ────────────────────────────────────────────────
cover: test
	COVERAGE=$$(go tool cover -func=coverage.out | grep 'total:' | awk '{print $$3}' | tr -d '%'); \
	echo "Coverage: $$COVERAGE%"; \
	if (( $$(echo "$$COVERAGE < 85" | bc -l) )); then \
		echo "FAIL: coverage $$COVERAGE% < 85%"; exit 1; \
	fi

# ─── Lint ────────────────────────────────────────────────────
lint:
	go vet ./...

# ─── Docker ──────────────────────────────────────────────────
docker-build:
	docker build -t $(GO_MODULE):latest .

docker-run:
	docker run --rm -p $(SERVER_PORT):3000 \
		-e UPSTASH_REDIS_URL="$(UPSTASH_REDIS_URL)" \
		-e NEON_DATABASE_URL="$(NEON_DATABASE_URL)" \
		-e SENTRY_DSN="$(SENTRY_DSN)" \
		-e XENDIT_API_KEY="$(XENDIT_API_KEY)" \
		-e JWT_SECRET="$(JWT_SECRET)" \
		$(GO_MODULE):latest

# ─── Database migrations ─────────────────────────────────────
migrate-up:
	psql "$$NEON_DATABASE_URL" -f db/migrations/000001_init_schema.up.sql

migrate-down:
	psql "$$NEON_DATABASE_URL" -f db/migrations/000001_init_schema.down.sql

# ─── Dev helpers ─────────────────────────────────────────────
dev:
	UPSTASH_REDIS_URL="rediss://..." NEON_DATABASE_URL="postgres://..." \
	XENDIT_API_KEY="..." JWT_SECRET="changeme" APP_ENV=development \
		go run ./cmd/api/main.go

# ─── Clean ───────────────────────────────────────────────────
clean:
	rm -rf bin/
	rm -f coverage.out
