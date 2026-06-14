.PHONY: run build sqlc tidy test vet check

run:
	cd backend && go run ./cmd/server

build:
	cd backend && go build -o bin/server ./cmd/server

sqlc:
	cd backend && sqlc generate

tidy:
	cd backend && go mod tidy

test:
	cd backend && go test ./...

vet:
	cd backend && go vet ./...

check: vet build
