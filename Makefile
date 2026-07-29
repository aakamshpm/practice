.DEFAULT_GOAL := build

fmt:
	go fmt ./...
.PHONY: fmt

lint:
	golangci-lint run
.PHONY: lint

build: fmt lint
	go build convert.go
.PHONY: build
