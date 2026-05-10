.PHONY: build clean vet test

TINYGO_IMAGE := tinygo/tinygo:0.36.0
WASM_OUTPUT := main.go.wasm

vet:
	go vet ./...

test:
	go test -race ./...

build: vet
	docker run --rm -v $(PWD):/src -w /src $(TINYGO_IMAGE) \
		tinygo build -o $(WASM_OUTPUT) -scheduler=none -target=wasi -no-debug .

clean:
	rm -f $(WASM_OUTPUT)
