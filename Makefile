BINARY  := proxychecker
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)
E2E_RUN := ^TestTunnelRoundTrip$$|^TestStartLifecycle$$

.PHONY: build test test-unit test-e2e lint clean

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/proxychecker

test: test-unit test-e2e

test-unit:
	go test ./... -count=1 -skip '$(E2E_RUN)'

test-e2e:
	go test ./internal/engine/ -count=1 -run '$(E2E_RUN)' -v

lint:
	go vet ./...
	@test -z "$$(gofmt -l .)" || { echo "gofmt needed:"; gofmt -l .; exit 1; }

clean:
	rm -rf bin/
