BINARY  := kubeflare
VERSION := v0.1.0
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

.PHONY: all build run clean test lint tidy

all: build

build:
	go build $(LDFLAGS) -o $(BINARY) .

run:
	go run .

test:
	go test ./...

lint:
	golangci-lint run ./...

tidy:
	go mod tidy

clean:
	rm -f $(BINARY)

install:
	go install $(LDFLAGS) .
