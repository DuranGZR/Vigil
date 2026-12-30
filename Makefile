.PHONY: fmt vet test build clean

ifeq ($(OS),Windows_NT)
BINARY := bin/vigil.exe
else
BINARY := bin/vigil
endif

fmt:
	gofmt -s -w .

vet:
	go vet ./...

test:
	go test -race -v ./...

build:
	go build -o $(BINARY) ./cmd/vigil

clean:
ifeq ($(OS),Windows_NT)
	@if exist bin rmdir /s /q bin
	@if exist coverage.out del /q coverage.out
else
	rm -rf bin coverage.out
endif
