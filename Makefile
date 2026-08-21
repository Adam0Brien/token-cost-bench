.PHONY: test test-coverage build fmt tidy clean help

test:
	go test -v ./...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

build:
	mkdir -p bin
	go build -o bin/tokencost ./cmd/tokencost

fmt:
	go fmt ./...

tidy:
	go mod tidy

clean:
	rm -rf bin coverage.out coverage.html

help:
	@echo "make test           Run tests"
	@echo "make test-coverage  Tests + coverage.html"
	@echo "make build          Build bin/tokencost"
	@echo "make fmt            Format"
	@echo "make tidy           go mod tidy"
	@echo "make clean          Remove build artifacts"
