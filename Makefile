.PHONY: fmt vet test build clean

BINARY := bin/vigil.exe

fmt:
	gofmt -s -w .

vet:
	go vet ./...

test:
	go test -race -v ./...

build:
	go build -o $(BINARY) ./cmd/vigil

clean:
	rm -rf bin coverage.out
