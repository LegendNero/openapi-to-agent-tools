VERSION ?= 0.1.0
LDFLAGS := -X github.com/legendnero/openapi-to-agent-tools/internal/model.Version=$(VERSION)

.PHONY: build test vet lint install clean

build:
	go build -ldflags "$(LDFLAGS)" -o bin/o2t ./cmd/o2t

test:
	go test ./...

vet:
	go vet ./...

lint: vet
	go test ./...

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/o2t

clean:
	rm -rf bin dist
