run:
	go run ./cmd/snake
test:
	go test ./...
build:
	go build -o bin/snake ./cmd/snake
lint:
	golangci-lint run