run:
	go run ./cmd/snake
test:
	go test ./...
vet:
	go vet ./...
build:
	go build -o bin/snake ./cmd/snake
lint:
	golangci-lint run