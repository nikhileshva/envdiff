.PHONY: build test install clean lint

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

build:
	go build $(LDFLAGS) -o bin/envdiff ./cmd/envdiff

test:
	go test -v ./...

install:
	go install $(LDFLAGS) ./cmd/envdiff

clean:
	rm -rf bin/

lint:
	golangci-lint run

# Development helpers
.PHONY: demo
demo: build
	@echo "=== Demo: Comparing env files ==="
	./bin/envdiff diff testdata/simple.env testdata/example.env
	@echo ""
	@echo "=== Demo: With values shown ==="
	./bin/envdiff diff testdata/simple.env testdata/example.env --show-values

# Release helpers
.PHONY: release-snapshot
release-snapshot:
	goreleaser release --snapshot --clean
