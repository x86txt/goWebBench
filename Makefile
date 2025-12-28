APP := goWebBench
CMD_DIR := ./cmd/$(APP)
BUILD_DIR := ./build
BIN := $(BUILD_DIR)/$(APP)

.PHONY: help deps tidy fmt vet test build-cli build-gui clean

help:
	@echo "Targets:"
	@echo "  deps       Download Go dependencies"
	@echo "  tidy       go mod tidy"
	@echo "  fmt        go fmt ./..."
	@echo "  vet        go vet ./..."
	@echo "  test       go test ./..."
	@echo "  build-cli  Build CLI binary to $(BIN) (requires $(CMD_DIR)/main.go)"
	@echo "  build-gui  wails build (requires Wails + frontend)"
	@echo "  clean      Remove build artifacts"

deps:
	go mod download

tidy:
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...

test:
	go test ./...

build-cli:
	@mkdir -p $(BUILD_DIR)
	@if [ ! -f "$(CMD_DIR)/main.go" ]; then \
		echo "Missing CLI entrypoint: $(CMD_DIR)/main.go (Agent D will add this)."; \
		exit 1; \
	fi
	go build -o $(BIN) $(CMD_DIR)

build-gui:
	wails build

clean:
	rm -rf $(BUILD_DIR)

