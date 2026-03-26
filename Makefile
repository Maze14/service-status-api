run:
	go run ./cmd/api

test:
	go test ./...

build:
	go build ./cmd/api

vet:
	go vet ./...

format:
	go fmt ./...