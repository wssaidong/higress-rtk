# RTK — Reduce Token Kilo

Higress WASM 插件，自动压缩 LLM API 请求中 `tool_result` 内容，节省 20-40% token 消耗。

## 工作原理

RTK 拦截发往 LLM 的 API 请求，识别 `tool_result` / `function_call_output` 中的文本内容，自动检测其类型并应用对应的压缩 filter：

| Filter | 识别内容 | 压缩方式 |
|--------|---------|---------|
| `git-diff` | unified diff | 紧凑格式 + hunk 截断 |
| `git-status` | porcelain / long-form | 汇总文件状态 |
| `grep` | `file:line:content` | 按文件分组 + 限条数 |
| `find` | 路径列表 | 按目录分组 |
| `ls` | `ls -la` 输出 | 去权限/日期 + 按扩展名汇总 |
| `tree` | `tree` 命令输出 | 去摘要 + 限行数 |
| `dedup-log` | 重复日志行 | 折叠连续重复行 |
| `smart-truncate` | 长文本 | head + tail 截断 |
| `read-numbered` | `cat -n` 风格 | 编号行 head + tail |
| `search-list` | Cursor 搜索结果 | 按目录分组 |

支持三种 API 格式：OpenAI Chat、Claude Messages、OpenAI Responses。

## 构建

需要 Docker：

```bash
# Docker build（推荐）
docker build -t rtk-wasm .
# 提取 wasm 文件
docker create --name rtk-extract rtk-wasm
docker cp rtk-extract:/main.go.wasm ./main.go.wasm
docker rm rtk-extract

# 或通过 Makefile
make build
```

## 部署

### 1. 推送 OCI 镜像

```bash
docker build -t higress-registry.cn-hangzhou.cr.aliyuncs.com/plugins/rtk:1.0.0 .
docker push higress-registry.cn-hangzhou.cr.aliyuncs.com/plugins/rtk:1.0.0
```

### 2. 配置 WasmPlugin CRD

```yaml
apiVersion: extensions.higress.io/v1alpha1
kind: WasmPlugin
metadata:
  name: rtk
  namespace: higress-system
spec:
  # 全局默认配置
  defaultConfig:
    enabled: true
    minCompressSize: 500
    rawCap: 10485760
    caveman:
      enabled: false
      level: "lite"
  # 路由级配置（可选，覆盖默认配置）
  matchRules:
    - ingress:
        - default/my-route
      config:
        enabled: true
  url: oci://higress-registry.cn-hangzhou.cr.aliyuncs.com/plugins/rtk:1.0.0
```

### 3. 路由配置

确保 RTK 插件挂在目标路由上，且路由指向 LLM API 后端服务。

## 配置说明

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `enabled` | bool | `true` | 是否启用压缩 |
| `minCompressSize` | int | `500` | 最小压缩阈值（字节），低于此值跳过 |
| `rawCap` | int | `10485760` | 最大处理上限（10MB），超过直接透传 |
| `caveman.enabled` | bool | `false` | 是否注入 caveman 精简回复提示 |
| `caveman.level` | string | `"lite"` | caveman 级别：`lite` / `full` / `ultra` |

### Caveman 模式

可选的回复压缩功能，向 system prompt 追加指令让 LLM 用更简洁的风格回复：

- **lite**：保留完整句子，去除填充词和客套话
- **full**：电报体，去除冠词和修饰词
- **ultra**：极限压缩，缩写 + 箭头因果表达

## 日志

启用后，插件在 Info 级别输出压缩统计：

```
[RTK] saved 15234B / 42356B (35.9%) via [git-diff,grep] hits=3
```

## 测试

```bash
make test
```
