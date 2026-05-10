# RTK — Reduce Token Kilo

[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/user/higress-rtk)](https://goreportcard.com/report/github.com/user/higress-rtk)

Higress WASM plugin that automatically compresses `tool_result` content in LLM API requests, reducing token consumption by 20–40%.

**[English](#how-it-works)** | **[中文](#工作原理)**

---

## How It Works

RTK intercepts outgoing LLM API requests, identifies text content within `tool_result` / `function_call_output` fields, auto-detects its type, and applies the corresponding compression filter:

| Filter | Detects | Compression |
|--------|---------|-------------|
| `git-diff` | unified diff | compact format + hunk truncation |
| `git-status` | porcelain / long-form | file status summary |
| `grep` | `file:line:content` | group by file + limit matches |
| `find` | path listings | group by directory |
| `ls` | `ls -la` output | strip permissions/dates + summarize by extension |
| `tree` | `tree` command output | strip summary + line limit |
| `dedup-log` | repeated log lines | collapse consecutive duplicates |
| `smart-truncate` | long text | head + tail truncation |
| `read-numbered` | `cat -n` style | numbered line head + tail |
| `search-list` | Cursor search results | group by directory |

Supports three API formats: OpenAI Chat, Claude Messages, and OpenAI Responses.

## Quick Start

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) (for building)
- A Higress gateway instance

### Build

```bash
make build
```

Or manually with Docker:

```bash
docker build -t rtk-wasm .
docker create --name rtk-extract rtk-wasm
docker cp rtk-extract:/main.go.wasm ./main.go.wasm
docker rm rtk-extract
```

### Deploy

#### 1. Push OCI image

```bash
docker build -t higress-registry.cn-hangzhou.cr.aliyuncs.com/plugins/rtk:1.0.0 .
docker push higress-registry.cn-hangzhou.cr.aliyuncs.com/plugins/rtk:1.0.0
```

#### 2. Configure WasmPlugin CRD

```yaml
apiVersion: extensions.higress.io/v1alpha1
kind: WasmPlugin
metadata:
  name: rtk
  namespace: higress-system
spec:
  defaultConfig:
    enabled: true
    minCompressSize: 500
    rawCap: 10485760
    caveman:
      enabled: false
      level: "lite"
  matchRules:
    - ingress:
        - default/my-route
      config:
        enabled: true
  url: oci://higress-registry.cn-hangzhou.cr.aliyuncs.com/plugins/rtk:1.0.0
```

#### 3. Route configuration

Ensure the RTK plugin is attached to the target route, and the route points to your LLM API backend.

## Configuration

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `enabled` | bool | `true` | Enable compression |
| `minCompressSize` | int | `500` | Minimum size threshold (bytes); content below this is skipped |
| `rawCap` | int | `10485760` | Maximum processing cap (10 MB); content above this is passed through |
| `caveman.enabled` | bool | `false` | Inject caveman concise-reply prompt |
| `caveman.level` | string | `"lite"` | Caveman level: `lite` / `full` / `ultra` |

### Caveman Mode

Optional reply compression that appends instructions to the system prompt for more concise LLM responses:

- **lite**: Full sentences, no filler or pleasantries
- **full**: Telegraphic style, no articles or modifiers
- **ultra**: Maximum compression, abbreviations + arrow causality

## Logging

When enabled, the plugin outputs compression statistics at Info level:

```
[RTK] saved 15234B / 42356B (35.9%) via [git-diff,grep] hits=3
```

## Development

```bash
make test    # run tests
make vet     # static analysis
make build   # build WASM
make clean   # remove build artifacts
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for contribution guidelines.

## License

[Apache License 2.0](LICENSE)
