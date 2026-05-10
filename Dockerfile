FROM higress-registry.cn-hangzhou.cr.aliyuncs.com/plugins/wasm-go-builder:go1.24.4-oras1.0.0 AS builder

WORKDIR /workspace

COPY go.mod go.sum ./
ENV GOPROXY=https://goproxy.cn,direct
RUN go mod download

COPY . .
RUN GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o /plugin.wasm .

FROM scratch

LABEL org.opencontainers.image.title="rtk-wasm-plugin"
LABEL org.opencontainers.image.description="RTK - Reduce Token Kilo: WASM plugin for Higress that compresses tool_result content in LLM API requests"

COPY --from=builder /plugin.wasm /plugin.wasm
