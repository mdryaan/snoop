BINARY     := snoop
BUILD_DIR  := bin
MAIN       := ./main.go

VERSION    := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT     := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS    := -X github.com/mdryaan/snoop/pkg/version.Version=$(VERSION) \
              -X github.com/mdryaan/snoop/pkg/version.Commit=$(COMMIT) \
              -X github.com/mdryaan/snoop/pkg/version.BuildDate=$(BUILD_DATE)

.PHONY: build test lint fmt install clean run tidy

build:
	mkdir -p $(BUILD_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY) $(MAIN)

test:
	go test ./... -v -cover

lint:
	golangci-lint run

fmt:
	gofmt -w .

install:
	go install -ldflags "$(LDFLAGS)" ./...

clean:
	rm -rf $(BUILD_DIR)/

run:
	go run $(MAIN) serve --port 9000

tidy:
	go mod tidy
