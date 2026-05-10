# RTK 架构文档

## 1. 概述

RTK（Reduce Token Kilo）是一个 Higress WASM 插件，以旁路方式拦截发往 LLM API 的请求，自动识别并压缩 `tool_result` / `function_call_output` 中的文本内容，降低 20–40% 的 token 消耗。

### 核心能力

- **透明压缩**：对 LLM 调用方无侵入，在网关层完成内容压缩
- **智能检测**：基于正则 + 启发式规则自动识别文本类型（git diff、grep 输出、目录列表等）
- **多 API 兼容**：支持 OpenAI Chat / Claude Messages / OpenAI Responses 三种请求格式
- **Caveman 模式**：可选地向 system prompt 注入简洁回复指令，进一步减少输出 token

## 2. 系统架构

```
┌─────────────┐     ┌──────────────────────────────┐     ┌──────────────┐
│  AI Agent   │────▶│       Higress Gateway        │────▶│  LLM API     │
│  / Client   │     │  ┌────────────────────────┐  │     │  (OpenAI /   │
│             │◀────│  │    RTK WASM Plugin      │  │◀────│   Claude)   │
└─────────────┘     │  │  request body 阶段介入   │  │     └──────────────┘
                    │  └────────────────────────┘  │
                    └──────────────────────────────┘
```

RTK 在 HTTP 请求处理管道的 **request body** 阶段介入：

1. `onHttpRequestHeaders` — 判断是否需要处理（POST/PUT/PATCH + JSON）
2. `onHttpRequestBody` — 解析 JSON → 检测文本类型 → 压缩 → 替换 body

## 3. 模块结构

```
higress-rtk/
├── main.go              # 入口：WASM 生命周期注册、配置解析、请求拦截
├── config.go            # RTKConfig 结构体与默认值
├── rtk.go               # 压缩管线：遍历消息 → 分发到各 content shape
├── compress.go          # compressText 核心：检测 → 过滤 → 统计
├── autodetect.go        # 自动检测引擎：正则匹配 + 启发式分类
├── caveman.go           # Caveman 模式：向 system prompt 注入简洁回复指令
├── filters/             # 压缩过滤器集合（每个文件一个过滤器）
│   ├── constants.go     # 过滤器共享常量（阈值、上限）
│   ├── git_diff.go      # git diff 压缩
│   ├── git_status.go    # git status 压缩
│   ├── grep.go          # grep 输出压缩
│   ├── find.go          # find 路径列表压缩
│   ├── ls.go            # ls -la 输出压缩
│   ├── tree.go          # tree 命令输出压缩
│   ├── dedup_log.go     # 日志去重压缩
│   ├── smart_truncate.go # 通用长文本截断
│   ├── read_numbered.go  # cat -n 风格编号行截断
│   ├── search_list.go    # IDE 搜索结果压缩
│   └── filters_test.go  # 过滤器单元测试
├── core_test.go         # 核心管线集成测试
├── Dockerfile           # 多阶段构建：编译 WASM → 打包 OCI 镜像
└── Makefile             # 构建、测试、部署命令
```

### 模块职责

| 模块 | 职责 | 依赖方向 |
|------|------|----------|
| `main.go` | WASM 入口，生命周期管理 | 调用 rtk.go, compress.go, caveman.go |
| `config.go` | 配置结构定义 | 被所有模块引用 |
| `rtk.go` | 消息遍历与 content shape 分发 | 调用 compress.go, caveman.go |
| `compress.go` | 单个文本块的压缩决策与统计 | 调用 autodetect.go, filters/ |
| `autodetect.go` | 文本类型自动识别 | 调用 filters/ 常量 |
| `caveman.go` | system prompt 注入 | 独立，无其他内部依赖 |
| `filters/*` | 各类型文本的具体压缩实现 | 仅依赖 filters/constants.go |

## 4. 请求处理管线

```
HTTP Request (POST/PUT/PATCH + application/json)
         │
         ▼
  onHttpRequestHeaders()
    ├─ 非 JSON body ──────────────────────▶ ActionContinue（放行）
    ├─ 非 POST/PUT/PATCH ────────────────▶ ActionContinue（放行）
    └─ 通过 ──▶ 设置 ctx["rtk_enabled"] = true
         │
         ▼
  onHttpRequestBody(body)
    ├─ rtk_enabled 未设置 ───────────────▶ ActionContinue
    ├─ body 为空 ────────────────────────▶ ActionContinue
    └─ 通过 ──▶ processRequestBody(body, cfg)
                    │
                    ▼
              json.Unmarshal → bodyMap
                    │
                    ├─ compressMessages(bodyMap, cfg)
                    │     │
                    │     ▼
                    │  getMessagesArray() ──▶ messages[] 或 input[]
                    │     │
                    │     ▼ 遍历每个 message
                    │  processMessage(msg, cfg, stats)
                    │     ├─ type=function_call_output → processFunctionCallOutput()
                    │     ├─ role=tool              → processToolMessage()
                    │     └─ 含 tool_result block   → processToolResultBlock()
                    │              │
                    │              ▼
                    │        compressText(text, cfg, stats, shape)
                    │           ├─ < MinCompressSize  → 跳过
                    │           ├─ > RawCap           → 跳过
                    │           ├─ autoDetectFilter() → 无匹配 → 跳过
                    │           └─ 有匹配 → filter.fn(text)
                    │              ├─ panic → recover, 返回原文
                    │              ├─ 结果 ≥ 原文 → 跳过
                    │              └─ 结果 < 原文 → 记录 Hit, 返回压缩结果
                    │
                    ├─ Caveman 注入（如果启用）
                    │     injectCaveman(bodyMap, level)
                    │       ├─ OpenAI Responses: instructions 字段
                    │       ├─ OpenAI Chat: messages[] 中的 system/developer
                    │       └─ Claude: body.system 字段
                    │
                    └─ json.Marshal → newBody
                       ├─ 无变化 → 返回原 body
                       └─ 有变化 → ReplaceHttpRequestBody(newBody)
```

## 5. 自动检测引擎

`autodetect.go` 实现了一个基于优先级的检测链，对文本前 1024 字节（`DetectWindow`）进行分析：

```
输入文本（前 1024 字节）
     │
     ▼
  ┌─ diff --git 或 @@ hunk ────────▶ git-diff
  │
  ├─ On branch / porcelain ≥60% ───▶ git-status
  │
  ├─ 前 5 非空行含 file:line: ──────▶ grep
  │
  ├─ ≥3 非空行都是路径 ────────────▶ find
  │
  ├─ 含 tree 字形字符 ─────────────▶ tree
  │
  ├─ total \d 或 ≥3 行 ls 格式 ────▶ ls
  │
  ├─ Search list header 正则 ──────▶ search-list
  │
  ├─ ≥250 行 + 编号行 ≥70% ────────▶ read-numbered
  │
  ├─ ≥5 非空行（兜底） ────────────▶ dedup-log
  │
  ├─ 总行数 ≥250 ─────────────────▶ smart-truncate
  │
  └─ 不匹配任何规则 ──────────────▶ nil（不压缩）
```

**设计原则**：
- 高置信度优先（git diff/status 在前，因为正则匹配精确）
- 兜底过滤器在后（dedup-log、smart-truncate 适用面广但压缩率低）
- 返回 `nil` 表示不压缩，保证安全回退

## 6. 过滤器详解

### 6.1 git-diff

**检测**：`diff --git a/` 或 `@@ ` hunk 头

**压缩策略**：
- 保留每个文件的 `+added -removed` 计数
- 每个 hunk 最多展示 `GitDiffHunkMaxLines`（100）行
- 输出总行数上限 `GitDiffMaxLines`（500）
- 截断处标注 `... (N lines truncated)`
- 跳过 `\ No newline at end of file` 标记

### 6.2 git-status

**检测**：`On branch` / `Changes to be committed` / porcelain 格式（≥60% 行匹配 `^[ MADRCU?!][ MADRCU?!] \S`）

**压缩策略**：
- 解析分支名、staged / modified / untracked / conflict 文件
- 每类最多展示 `StatusMaxFiles`（10）个文件
- 支持长格式（`modified:`, `new file:`）和 porcelain 格式（`M `, `??`）

### 6.3 grep

**检测**：前 5 非空行中包含 `file:line_number:content` 格式

**压缩策略**：
- 按文件分组，统计每文件匹配数
- 每文件最多展示 `GrepPerFileMax`（10）条
- 输出格式：`N matches in MF:`

### 6.4 find

**检测**：≥3 非空行都是类路径字符串（含 `/`，非 URL）

**压缩策略**：
- 按目录分组
- 每目录最多 `FindPerDirMax`（10）个文件
- 最多展示 `FindTotalDirMax`（20）个目录

### 6.5 ls

**检测**：`total \d+` 行或 ≥3 行匹配 `[-dlbcps][rwx-]{9}` 格式

**压缩策略**：
- 过滤噪声目录（node_modules, .git, target 等）
- 按扩展名汇总（top 5）
- 人类可读文件大小

### 6.6 tree

**检测**：含 `├──` / `└──` / `│  ` 字形字符

**压缩策略**：
- 去除尾部统计行（"N directories, M files"）
- 行数上限 `TreeMaxLines`（200）

### 6.7 dedup-log

**检测**：≥5 非空行（兜底检测器）

**压缩策略**：
- 合并连续重复行为 `... (N duplicate lines)`
- 连续空行只保留 1 个
- 总行数上限 `DedupLineMax`（2000）

### 6.8 smart-truncate

**检测**：总行数 ≥ `SmartTruncateMinLines`（250）

**压缩策略**：
- 保留前 `SmartTruncateHead`（120）行 + 后 `SmartTruncateTail`（60）行
- 中间用 `... +N lines truncated` 替代

### 6.9 read-numbered

**检测**：≥250 行且 ≥70% 非空行匹配 `^\s*\d+\|` 编号格式

**压缩策略**：与 smart-truncate 相同的 head + tail 策略

### 6.10 search-list

**检测**：匹配 `^Result of search in '[^']*' \(total (\d+) files?\):`

**压缩策略**：类似 find，按目录分组，每目录上限 `SearchListPerDirMax`（10）

## 7. API 格式适配

RTK 支持三种 LLM API 请求格式，通过消息结构自动区分：

### OpenAI Chat Completions

```json
{
  "messages": [
    {"role": "system", "content": "..."},
    {"role": "tool", "content": "压缩目标"}           // ← processToolMessage
    {"role": "user", "content": [
      {"type": "tool_result", "content": "压缩目标"}  // ← processToolResultBlock
    ]}
  ]
}
```

### Claude Messages

```json
{
  "system": "...",        // ← caveman 注入点
  "messages": [
    {"role": "user", "content": [
      {"type": "tool_result", "content": "压缩目标"}  // ← processToolResultBlock
    ]}
  ]
}
```

### OpenAI Responses

```json
{
  "instructions": "...",  // ← caveman 注入点
  "input": [
    {"type": "function_call_output", "output": "压缩目标"}  // ← processFunctionCallOutput
  ]
}
```

各 content shape 的处理映射：

| Shape 名称 | 来源 | 处理函数 |
|-----------|------|----------|
| `openai-tool` | OpenAI `role:tool` + `content: string` | `processToolMessage` |
| `openai-tool-array` | OpenAI `role:tool` + `content: [{type:text}]` | `processToolMessage` |
| `claude-string` | Claude `tool_result` + `content: string` | `processToolResultBlock` |
| `claude-array` | Claude `tool_result` + `content: [{type:text}]` | `processToolResultBlock` |
| `openai-responses-string` | Responses `function_call_output` + `output: string` | `processFunctionCallOutput` |
| `openai-responses-array` | Responses `function_call_output` + `output: [{type:input_text}]` | `processFunctionCallOutput` |

## 8. Caveman 模式

Caveman 是一个可选功能，向请求中的 system prompt 注入简洁回复指令，减少 LLM 输出 token。

### 注入优先级

```
1. bodyMap["instructions"] 存在（OpenAI Responses API）
   → 追加到 instructions 字段

2. messages[] / input[] 中存在 system/developer 角色
   → 追加到该消息的 content（支持 string 和 array 格式）

3. bodyMap["system"] 存在（Claude API）
   → string: 追加
   → array: 在 cache_control 块之前插入（保证缓存有效性）

4. 无 system 消息
   → 在数组头部插入新的 system 消息
```

### 级别

| 级别 | 风格 | 效果 |
|------|------|------|
| `lite` | 完整句子，去除填充词 | 减少约 15-20% 输出 |
| `full` | 电报体，去冠词和修饰 | 减少约 25-35% 输出 |
| `ultra` | 极致压缩，缩写 + 箭头 | 减少约 35-50% 输出 |

所有级别都保留：代码块、文件路径、命令、错误信息、URL、安全警告的原文。

## 9. 配置

```go
type RTKConfig struct {
    Enabled         bool          // 总开关，默认 true
    MinCompressSize int           // 最小压缩阈值（字节），默认 500
    RawCap          int           // 最大处理上限（字节），默认 10MB
    Caveman         CavemanConfig
}

type CavemanConfig struct {
    Enabled bool    // 默认 false
    Level   string  // "lite" | "full" | "ultra"，默认 "lite"
}
```

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `enabled` | `true` | 全局开关 |
| `minCompressSize` | `500` | 低于此大小的文本不处理 |
| `rawCap` | `10485760` | 超过此大小的文本直接放行 |
| `caveman.enabled` | `false` | 是否注入简洁回复指令 |
| `caveman.level` | `"lite"` | 简洁程度 |

配置通过 Higress `WasmPlugin` CRD 的 `defaultConfig` / `matchRules[].config` 注入，使用 gjson 解析。

## 10. 构建与部署

### 构建

```bash
make local-build    # 本地编译 plugin.wasm（需要 Go 1.24+）
make docker-build   # Docker 内编译（推荐，保证环境一致）
make build-image    # 构建 OCI 镜像
make build-push     # 构建并推送 OCI 镜像
```

WASM 编译目标：`GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared`

### 部署

1. 推送 OCI 镜像到 Higress 插件仓库
2. 创建 `WasmPlugin` CRD，指定 `url: oci://...`
3. 通过 `matchRules` 将插件绑定到目标路由

### 镜像结构

```
Dockerfile（多阶段构建）
├── Stage 1: builder
│   ├── 基础镜像：wasm-go-builder:go1.24.4-oras1.0.0
│   ├── 依赖缓存：COPY go.mod go.sum → go mod download
│   └── 编译：COPY . → GOOS=wasip1 go build
└── Stage 2: scratch
    └── 仅包含 /plugin.wasm
```

## 11. 测试策略

### 测试结构

```
core_test.go         # 集成测试：完整管线 + 自动检测 + Caveman
filters_test.go      # 单元测试：每个过滤器的独立功能验证
```

### 测试覆盖

| 测试类别 | 覆盖内容 |
|----------|----------|
| 自动检测 | 10 种过滤器 + 无匹配 + 边界条件 |
| 压缩管线 | 6 种 content shape × (压缩/跳过) |
| Caveman | 6 种注入路径 + 空/缺省 system |
| 过滤器 | 每个 filter 的正常/边界/空输入 |
| 配置 | 默认值验证 |
| 统计日志 | 空统计、单 filter、多 filter 去重 |

运行命令：`make test`（包含 `go vet` + `go test -race -cover ./...`）

## 12. 关键设计决策

### 为什么在 request body 阶段而不是 response 阶段

RTK 压缩的是**输入给 LLM 的上下文**（tool_result），不是 LLM 的输出。压缩输入上下文可以减少 prompt token 计费和延迟。

### 为什么使用 panic recovery

WASM 运行环境中，单个插件崩溃会影响整个网关。`compressText` 中的 `defer recover` 保证任何过滤器异常都回退到原文。

### 为什么 auto-detect 只看前 1024 字节

性能考虑。在 WASM 沙箱中对大文本做正则匹配代价高，前 1024 字节足以高置信度判断文本类型。

### 为什么 Caveman 注入要在 cache_control 之前

Claude API 的 prompt caching 要求 `cache_control` 标记在 system prompt 的最后一个块。如果追加到后面，会导致缓存失效，增加成本。

## 13. 依赖关系

```
higress-rtk
├── github.com/higress-group/proxy-wasm-go-sdk  # WASM 宿主接口
├── github.com/higress-group/wasm-go             # Higress 插件 SDK（wrapper）
├── github.com/tidwall/gjson                     # JSON 配置解析
└── (间接) github.com/tidwall/sjson, match, pretty, resp
```

无外部服务依赖，纯计算型插件。
