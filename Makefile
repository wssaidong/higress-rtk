PLUGIN_NAME ?= rtk
PLUGIN_NAME_LOWER := $(shell echo $(PLUGIN_NAME) | tr '[:upper:]' '[:lower:]')
REGISTRY ?= higress-registry.cn-hangzhou.cr.aliyuncs.com/plugins/
BUILD_TIME := $(shell date "+%Y%m%d-%H%M%S")
COMMIT_ID := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
IMAGE_TAG = $(if $(strip $(PLUGIN_VERSION)),${PLUGIN_VERSION},${BUILD_TIME}-${COMMIT_ID})
IMG ?= ${REGISTRY}${PLUGIN_NAME_LOWER}:${IMAGE_TAG}
WASM_OUTPUT ?= plugin.wasm

.PHONY: build-image build-push local-build docker-build clean test vet help

build-image:
	docker build -t ${IMG} .
	@echo ""
	@echo "image: ${IMG}"

build-push: build-image
	docker push ${IMG}
	@echo ""
	@echo "pushed: ${IMG}"

local-build:
	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o ${WASM_OUTPUT} .
	@echo ""
	@echo "wasm file: ${WASM_OUTPUT}"

docker-build:
	docker run --rm -v $(PWD):/workspace -w /workspace \
		-e GOPROXY=https://goproxy.cn,direct \
		higress-registry.cn-hangzhou.cr.aliyuncs.com/plugins/wasm-go-builder:go1.24.4-oras1.0.0 \
		sh -c 'GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o ${WASM_OUTPUT} .'
	@echo ""
	@echo "wasm file: ${WASM_OUTPUT}"

clean:
	rm -f ${WASM_OUTPUT}
	@echo "cleaned ${WASM_OUTPUT}"

vet:
	go vet ./...

test: vet
	go test -race -cover ./...

help:
	@echo "Usage:"
	@echo "  make build-image   - Build plugin OCI image"
	@echo "  make build-push    - Build and push plugin OCI image"
	@echo "  make local-build   - Build plugin.wasm locally"
	@echo "  make docker-build  - Build plugin.wasm in Docker"
	@echo "  make test          - Run tests with race detection"
	@echo "  make clean         - Remove generated wasm file"
	@echo ""
	@echo "Examples:"
	@echo "  make build-image PLUGIN_VERSION=1.0.0"
	@echo "  make build-push PLUGIN_VERSION=1.0.0 REGISTRY=your-registry.com/path/"
