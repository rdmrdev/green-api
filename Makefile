.PHONY: run build clean test swagger jaeger docker-build docker-up docker-down

run:
	go run cmd/main.go

build:
	go build -o bin/green-api-test cmd/main.go

clean:
	rm -rf bin/

test:
	go test -v ./...

install:
	go mod download

swagger:
	swag init -g cmd/main.go -o docs

docker-build:
	docker build -t green-api .

docker-run:
	docker run --rm -p 8080:8080 green-api

## Linting
.PHONY: lint
lint:
	@echo "Running linter..."
	@golangci-lint run --timeout=5m || true

.PHONY: lint-fix
lint-fix:
	@echo "Running linter with auto-fix..."
	@golangci-lint run --fix

.PHONY: fmt
fmt:
	@echo "Formatting code..."
	@gofmt -s -w .
	@goimports -w .
