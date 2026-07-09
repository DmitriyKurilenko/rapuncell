.PHONY: build run test lint vet clean validate

APP=rapuncell
BUILD_DIR=build

GO ?= go
GOFLAGS ?=

build:
	$(GO) build $(GOFLAGS) -o $(BUILD_DIR)/$(APP) ./cmd/$(APP)

run:
	$(GO) run ./cmd/$(APP)

test:
	$(GO) test ./... -count=1 -timeout 30s

lint:
	golangci-lint run ./...

vet:
	$(GO) vet ./...

clean:
	rm -rf $(BUILD_DIR)

validate: vet test build
	@echo "Validation OK"
