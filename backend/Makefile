.PHONY: build run test coverage lint vet migrate-up migrate-down seed swagger docker-build

build:
	go build -o bin/api ./cmd/api
	go build -o bin/seed ./cmd/seed

run:
	go run ./cmd/api

test:
	go test ./...

coverage:
	go test -cover ./internal/auth/... ./internal/lead/... ./internal/promo/... ./internal/simulation/... ./internal/voucher/...

lint:
	golangci-lint run ./...

vet:
	go vet ./...

swagger:
	swag init -g cmd/api/main.go -o docs

migrate-up:
	migrate -path migrations -database "$$DATABASE_URL" up

migrate-down:
	migrate -path migrations -database "$$DATABASE_URL" down 1

seed:
	go run ./cmd/seed

docker-build:
	docker build -t suzuki-sales-api .
