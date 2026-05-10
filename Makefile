.PHONY: build clean vet test help

TINYGO_IMAGE := tinygo/tinygo:0.36.0
WASM_OUTPUT  := main.go.wasm

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

vet: ## Run go vet
	go vet ./...

test: vet ## Run tests with race detection
	go test -race -cover ./...

build: vet ## Build WASM plugin via Docker
	docker run --rm -v $(PWD):/src -w /src $(TINYGO_IMAGE) \
		tinygo build -o $(WASM_OUTPUT) -scheduler=none -target=wasi -no-debug .

clean: ## Remove build artifacts
	rm -f $(WASM_OUTPUT)
