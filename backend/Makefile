.PHONY: build run test lint clean docker-build docker-up docker-down migrate-up migrate-down swagger

# ── Variables ────────────────────────────────────
APP_NAME=bengkel-api
MAIN_PATH=./cmd/api
DSN=postgres://postgres:postgres@localhost:5432/bengkel_db?sslmode=disable

# ── Build & Run ──────────────────────────────────
build:
	go build -ldflags="-w -s" -o bin/$(APP_NAME) $(MAIN_PATH)

run:
	go run $(MAIN_PATH)

# ── Testing ──────────────────────────────────────
test:
	go test ./... -v -cover -race

test-coverage:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

# ── Linting ──────────────────────────────────────
lint:
	golangci-lint run ./...

vet:
	go vet ./...

# ── Database ─────────────────────────────────────
migrate-up:
	migrate -path migrations -database "$(DSN)" up

migrate-down:
	migrate -path migrations -database "$(DSN)" down

migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

# ── Docker ───────────────────────────────────────
docker-build:
	docker-compose build

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f api

# ── Swagger ──────────────────────────────────────
swagger:
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

# ── Clean ────────────────────────────────────────
clean:
	rm -rf bin/ coverage.out coverage.html docs/
