PROJECT_NAME ?= rangine
GO_BIN := bin

.PHONY: build build-osx build-windows dev test clean help
build:
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o $(GO_BIN)/$(PROJECT_NAME) .

build-osx:
	CGO_ENABLED=1 GOOS=darwin go build -o $(GO_BIN)/$(PROJECT_NAME)_osx .

build-windows:
	CGO_ENABLED=1 GOOS=windows go build -o $(GO_BIN)/$(PROJECT_NAME).exe .

dev:
	go run . server:start

test:
	go test ./...

clean:
	go clean

help:
	@echo "make build | build-osx | build-windows | dev | test | clean"
