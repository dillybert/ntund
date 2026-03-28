# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
BINARY_NAME := ntund
SRC := ./cmd/ntund

# Build flags for static binary
BUILD_FLAGS := -a -ldflags '-extldflags "-static"' -tags netgo
CGO_ENABLED := 0
GOOS := linux
GOARCH := amd64

.PHONY: all build clean run test

# Default target
all: build

# Build ntund binary
build:
	@echo "Building $(BINARY_NAME)..."
	CGO_ENABLED=$(CGO_ENABLED) GOOS=$(GOOS) GOARCH=$(GOARCH) \
		$(GOBUILD) $(BUILD_FLAGS) -o ./bin/$(BINARY_NAME) $(SRC)
	@echo "Build complete: ./bin/$(BINARY_NAME)"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -rf ./bin
	@echo "Clean complete."

# Run the binary (for local testing)
run: build
	@echo "Running $(BINARY_NAME)..."
	./bin/$(BINARY_NAME)

# Run tests
test:
	@echo "Running tests..."
	$(GOCMD) test ./... -v
