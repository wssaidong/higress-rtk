FROM tinygo/tinygo:0.36.0 AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN tinygo build -o main.go.wasm -scheduler=none -target=wasi -no-debug .

FROM scratch
COPY --from=builder /src/main.go.wasm /main.go.wasm
