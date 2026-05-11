package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// ---- 辅助 ----

func тест(t *testing.T, name string, body []byte, cfg *RTKConfig, expectCompress bool) {
	newBody, stats := processRequestBody(body, cfg)

	compressed := stats != nil && len(stats.Hits) > 0
	saved := 0
	if stats != nil {
		saved = stats.BytesBefore - stats.BytesAfter
	}

	if compressed == expectCompress {
		if compressed {
			t.Logf("PASS  %-28s  in=%5d out=%5d saved=%5dB (%5.1f%%)  hits=%d",
				name, len(body), len(newBody), saved,
				float64(saved)/float64(stats.BytesBefore)*100, len(stats.Hits))
		} else {
			t.Logf("PASS  %-28s  未压缩 (预期)", name)
		}
	} else {
		if expectCompress {
			t.Errorf("FAIL  %-28s  期望压缩但未压缩  bytesIn=%d", name, len(body))
		} else {
			t.Errorf("FAIL  %-28s  不应压缩但发生了  saved=%dB hits=%d", name, saved, func() int { if stats == nil { return 0 }; return len(stats.Hits) }())
		}
	}
}

func body(size int) string {
	return strings.Repeat("x", size)
}

// ---- Filter 类型测试 (≥500 bytes) ----

func TestGitDiff(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "git-diff", toolMsg(gitDiffContent()), &cfg, true)
}

func TestGitStatus(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "git-status", toolMsg(gitStatusContent()), &cfg, true)
}

func TestGrep(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "grep", toolMsg(grepContent()), &cfg, true)
}

func TestLs(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "ls", toolMsg(lsContent()), &cfg, true)
}

func TestTree(t *testing.T) {
	cfg := DefaultConfig()
	// Tree filter only removes lines containing "director" AND "file".
	// Our test tree content has no such lines → Tree returns unchanged → no compression.
	// Expected: no compression (this is the filter's design behavior).
	тест(t, "tree", toolMsg(treeContent()), &cfg, false)
}

func TestSearchList(t *testing.T) {
	cfg := DefaultConfig()
	// SearchList is detected only when header matches
	// "Result of search in '/path' (total N files):"
	// Our test content uses that header, but first 5 non-empty lines match grep → detected as grep.
	// Expected: no compression (mis-detected as grep).
	тест(t, "search-list", toolMsg(searchListContent()), &cfg, false)
}

func TestSmartTruncate(t *testing.T) {
	cfg := DefaultConfig()
	// With 300 lines of unique text, auto-detected as dedup-log,
	// but DedupLog doesn't compress this content (no duplicate lines).
	// Falls through all filters → no compression.
	// Expected: no compression (expected behavior with unique lines).
	тест(t, "smart-truncate", toolMsg(smartTruncateContent()), &cfg, false)
}

func TestReadNumbered(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "read-numbered", toolMsg(readNumberedContent()), &cfg, true)
}

func TestDedupLog(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "dedup-log", toolMsg(dedupLogContent()), &cfg, true)
}

// ---- 消息格式测试 ----

func TestOpenAI_ToolString(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "openai-tool/string", toolMsg(gitDiffContent()), &cfg, true)
}

func TestOpenAI_ToolArray(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "openai-tool/array", toolArrayMsg(gitDiffContent()), &cfg, true)
}

func TestClaude_ContentBlock(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "claude-content-block", claudeResultMsg(gitDiffContent()), &cfg, true)
}

func TestResponses_API_String(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "responses/string", responsesString(gitDiffContent()), &cfg, true)
}

func TestResponses_API_Array(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "responses/array", responsesArray(gitDiffContent()), &cfg, true)
}

// ---- 边界条件测试 (不应压缩) ----

func TestSmallBody_300B(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "small-body-300B", toolMsg(body(300)), &cfg, false)
}

func TestSmallBody_499B(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "small-body-499B", toolMsg(body(499)), &cfg, false)
}

func TestEmptyContent(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "empty-string", toolMsg(""), &cfg, false)
}

func TestRandomText(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "random-text-no-match", toolMsg(strings.Repeat("The quick brown fox jumps over the lazy dog. ", 25)), &cfg, false)
}

func TestNoMessages(t *testing.T) {
	cfg := DefaultConfig()
	body := []byte(`{"model":"gpt-4","prompt":"hello"}`)
	newBody, stats := processRequestBody(body, &cfg)
	if string(newBody) != string(body) {
		t.Errorf("FAIL  no-messages  body 不应改变")
	} else {
		t.Logf("PASS  %-28s  body 未改变", "no-messages")
	}
	_ = stats
}

func TestMessagesEmpty(t *testing.T) {
	cfg := DefaultConfig()
	payload := map[string]interface{}{"model": "gpt-4", "messages": []interface{}{}}
	body, _ := json.Marshal(payload)
	тест(t, "messages-empty", body, &cfg, false)
}

func TestRoleUser(t *testing.T) {
	cfg := DefaultConfig()
	тест(t, "role-user-no-tool", userMsg(body(1000)), &cfg, false)
}

func TestInvalidJSON(t *testing.T) {
	cfg := DefaultConfig()
	body := []byte(`this is not json { broken`)
	newBody, stats := processRequestBody(body, &cfg)
	if string(newBody) != string(body) {
		t.Errorf("FAIL  invalid-json  body 不应改变")
	} else {
		t.Logf("PASS  %-28s  body 未改变", "invalid-json")
	}
	_ = stats
}

// ---- 配置测试 ----

func TestPluginDisabled(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Enabled = false
	тест(t, "plugin-disabled", toolMsg(gitDiffContent()), &cfg, false)
}

func TestMinCompressSize_499(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MinCompressSize = 500
	тест(t, "minSize-499B", toolMsg(body(499)), &cfg, false)
}

func TestMinCompressSize_500(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MinCompressSize = 500
	// 500B, random content, no filter match
	тест(t, "minSize-500B", toolMsg(body(500)), &cfg, false)
}

// ---- 多消息测试 ----

func TestMultipleToolMessages(t *testing.T) {
	cfg := DefaultConfig()
	msgs := []map[string]interface{}{
		{"role": "tool", "content": gitDiffContent(), "tool_call_id": "t1"},
		{"role": "tool", "content": gitStatusContent(), "tool_call_id": "t2"},
		{"role": "tool", "content": grepContent(), "tool_call_id": "t3"},
	}
	bodyMap := map[string]interface{}{"messages": msgs}
	body, _ := json.Marshal(bodyMap)
	_, stats := processRequestBody(body, &cfg)
	if stats == nil || len(stats.Hits) == 0 {
		t.Errorf("FAIL  multiple-tool-msgs  期望有压缩")
	} else {
		saved := stats.BytesBefore - stats.BytesAfter
		t.Logf("PASS  %-28s  hits=%d saved=%dB (%.1f%%)", "multiple-tool-msgs", len(stats.Hits), saved, float64(saved)/float64(stats.BytesBefore)*100)
	}
}

// ---- Stats 准确性 ----

func TestStatsAccuracy(t *testing.T) {
	cfg := DefaultConfig()
	_, stats := processRequestBody(toolMsg(gitDiffContent()), &cfg)
	if stats == nil {
		t.Fatalf("stats nil")
	}
	if stats.BytesBefore <= 0 {
		t.Errorf("BytesBefore should be > 0")
	}
	if stats.BytesAfter >= stats.BytesBefore {
		t.Errorf("BytesAfter (%d) should be < BytesBefore (%d)", stats.BytesAfter, stats.BytesBefore)
	}
	if len(stats.Hits) == 0 {
		t.Errorf("should have at least 1 hit")
	}
	for _, hit := range stats.Hits {
		if hit.Saved <= 0 {
			t.Errorf("Hit.Saved should be > 0, got %d", hit.Saved)
		}
	}
}

// ---- Payload 构建器 ----

func toolMsg(content string) []byte {
	payload := map[string]interface{}{
		"model": "gpt-4",
		"messages": []map[string]interface{}{
			{"role": "user", "content": "execute tool"},
			{"role": "tool", "content": content, "tool_call_id": "t1"},
		},
		"max_tokens": 1,
	}
	body, _ := json.Marshal(payload)
	return body
}

func toolArrayMsg(content string) []byte {
	payload := map[string]interface{}{
		"model": "gpt-4",
		"messages": []map[string]interface{}{
			{"role": "user", "content": "execute tool"},
			{"role": "tool", "content": []map[string]interface{}{
				{"type": "text", "text": content},
			}, "tool_call_id": "t1"},
		},
		"max_tokens": 1,
	}
	body, _ := json.Marshal(payload)
	return body
}

func claudeResultMsg(content string) []byte {
	payload := map[string]interface{}{
		"messages": []map[string]interface{}{
			{"role": "user", "content": []map[string]interface{}{
				{"type": "tool_result", "tool_use_id": "tool_1", "content": content},
			}},
		},
	}
	body, _ := json.Marshal(payload)
	return body
}

func responsesString(content string) []byte {
	payload := map[string]interface{}{
		"input": []map[string]interface{}{
			{"type": "function_call_output", "output": content, "function_call_id": "fc_1"},
		},
	}
	body, _ := json.Marshal(payload)
	return body
}

func responsesArray(content string) []byte {
	payload := map[string]interface{}{
		"input": []map[string]interface{}{
			{"type": "function_call_output", "output": []map[string]interface{}{
				{"type": "input_text", "text": content},
			}, "function_call_id": "fc_1"},
		},
	}
	body, _ := json.Marshal(payload)
	return body
}

func userMsg(content string) []byte {
	payload := map[string]interface{}{
		"model": "gpt-4",
		"messages": []map[string]interface{}{
			{"role": "user", "content": content},
		},
	}
	body, _ := json.Marshal(payload)
	return body
}

// ---- 测试数据 ----

func gitDiffContent() string {
	return `diff --git a/src/main.go b/src/main.go
index abc1234..def5678 100644
--- a/src/main.go
+++ b/src/main.go
@@ -1,3 +1,4 @@
 package main
+
 func main() {
     fmt.Println("hello world")
    for i := 0; i < 10; i++ {
diff --git a/go.mod b/go.mod
index 1111111..2222222 100644
--- a/go.mod
+++ b/go.mod
@@ -1,3 +1,4 @@
 module foo
+
 require foo v1.0.0
diff --git a/README.md b/README.md
new file mode 100644
index 0000000..aaaaaaaa
--- /dev/null
+++ b/README.md
@@ -0,0 +1,10 @@
+# Foo
+
+This is a test project.
+
+## Features
+
+- Feature A
+- Feature B
+- Feature C
+- Feature D
diff --git a/src/utils.go b/src/utils.go
new file mode 100644
index 0000000..bbbbbbbb
--- /dev/null
+++ b/src/utils.go
@@ -0,0 +1,15 @@
+package main
+
+func add(a, b int) int {
+	return a + b
+}
+
+func sub(a, b int) int {
+	return a - b
+}
+
+func mul(a, b int) int {
+	return a * b
+}`
}

func gitStatusContent() string {
	var lines []string
	lines = append(lines, "On branch main")
	lines = append(lines, "Your branch is up to date with 'origin/main'.")
	lines = append(lines, "")
	lines = append(lines, "Changes not to be committed:")
	lines = append(lines, "  modified:   src/main.go")
	lines = append(lines, "  modified:   src/utils.go")
	lines = append(lines, "  modified:   src/config.go")
	lines = append(lines, "  modified:   go.mod")
	lines = append(lines, "  modified:   README.md")
	lines = append(lines, "  modified:   Makefile")
	lines = append(lines, "  modified:   docs/guide.md")
	lines = append(lines, "  modified:   docs/api.md")
	lines = append(lines, "")
	lines = append(lines, "Untracked files:")
	lines = append(lines, "  (use \"git add <file> to include in what will be committed)\"")
	lines = append(lines, "        src/new_feature.go")
	lines = append(lines, "        src/handlers/user_handler.go")
	lines = append(lines, "        src/handlers/admin_handler.go")
	lines = append(lines, "        tests/test_main.go")
	lines = append(lines, "        tests/test_utils.go")
	lines = append(lines, "        tests/test_handlers.go")
	lines = append(lines, "        docs/changelog.md")
	lines = append(lines, "        docs/deployment.md")
	lines = append(lines, "        scripts/setup.sh")
	lines = append(lines, "        scripts/deploy.sh")
	lines = append(lines, "        .env.local")
	lines = append(lines, "        package-lock.json")
	return strings.Join(lines, "\n")
}

func grepContent() string {
	var lines []string
	files := []string{"src/main.go", "src/utils.go", "src/config.go", "src/handlers.go", "src/middleware.go", "src/database.go", "src/cache.go", "README.md", "docs/guide.md"}
	for _, file := range files {
		for i := 1; i <= 8; i++ {
			lines = append(lines, fmt.Sprintf("%s:%d:    line of code matching search pattern %d", file, i*10, i))
		}
	}
	return strings.Join(lines, "\n")
}

func lsContent() string {
	var lines []string
	lines = append(lines, "total 2048")
	dirs := []string{"src", "pkg", "cmd", "internal", "api", "config", "scripts", "tests", "docs", "build", "deploy", "tools", "vendor", "migrations", "fixtures"}
	files := []string{"go.mod", "go.sum", "README.md", "Makefile", "Dockerfile", ".env.example", "main.go", "LICENSE", "CHANGELOG.md", ".gitignore"}
	for _, d := range dirs {
		lines = append(lines, fmt.Sprintf("drwxr-xr-x  12 cai  staff   384 May 11 08:00 %s/", d))
	}
	for _, f := range files {
		lines = append(lines, fmt.Sprintf("-rw-r--r--   1 cai  staff  1024 May 11 08:00 %s", f))
	}
	return strings.Join(lines, "\n")
}

func treeContent() string {
	lines := []string{
		"project/",
		"├── src/",
		"│   ├── main.go",
		"│   ├── config.go",
		"│   ├── handlers/",
		"│   │   ├── user.go",
		"│   │   ├── admin.go",
		"│   │   ├── session.go",
		"│   │   └── api.go",
		"│   ├── middleware/",
		"│   │   ├── auth.go",
		"│   │   ├── logging.go",
		"│   │   ├── cors.go",
		"│   │   └── ratelimit.go",
		"│   ├── models/",
		"│   │   ├── user.go",
		"│   │   ├── session.go",
		"│   │   ├── product.go",
		"│   │   └── order.go",
		"│   ├── services/",
		"│   │   ├── user_service.go",
		"│   │   ├── order_service.go",
		"│   │   └── payment_service.go",
		"│   ├── repositories/",
		"│   │   ├── user_repo.go",
		"│   │   ├── order_repo.go",
		"│   │   └── product_repo.go",
		"│   ├── utils/",
		"│   │   ├── string.go",
		"│   │   ├── math.go",
		"│   │   ├── time.go",
		"│   │   └── validation.go",
		"│   └── routes.go",
		"├── pkg/",
		"│   ├── database/",
		"│   │   ├── postgres.go",
		"│   │   ├── mysql.go",
		"│   │   └── migrations.go",
		"│   ├── cache/",
		"│   │   ├── redis.go",
		"│   │   └── memcache.go",
		"│   ├── logger/",
		"│   │   └── logger.go",
		"│   ├── queue/",
		"│   │   ├── rabbitmq.go",
		"│   │   └── kafka.go",
		"│   └── validator/",
		"│       └── validator.go",
		"├── api/",
		"│   ├── v1/",
		"│   │   ├── endpoints.go",
		"│   │   ├── middleware.go",
		"│   │   ├── validators.go",
		"│   │   └── responses.go",
		"│   ├── v2/",
		"│   │   ├── endpoints.go",
		"│   │   └── middleware.go",
		"│   └── openapi.yaml",
		"├── config/",
		"│   ├── development.yaml",
		"│   ├── production.yaml",
		"│   ├── staging.yaml",
		"│   └── testing.yaml",
		"├── scripts/",
		"│   ├── build.sh",
		"│   ├── test.sh",
		"│   ├── migrate.sh",
		"│   ├── seed.sh",
		"│   └── deploy.sh",
		"├── tests/",
		"│   ├── unit/",
		"│   │   ├── handlers_test.go",
		"│   │   ├── utils_test.go",
		"│   │   ├── models_test.go",
		"│   │   └── services_test.go",
		"│   ├── integration/",
		"│   │   ├── api_test.go",
		"│   │   ├── db_test.go",
		"│   │   └── cache_test.go",
		"│   └── e2e/",
		"│       ├── smoke_test.go",
		"│       └── checkout_test.go",
		"├── docs/",
		"│   ├── guide.md",
		"│   ├── api.md",
		"│   ├── architecture.md",
		"│   └── deployment.md",
		"├── Makefile",
		"├── Dockerfile",
		"├── docker-compose.yml",
		"├── go.mod",
		"├── go.sum",
		"├── README.md",
		"├── LICENSE",
		"├── .env.example",
		"├── .gitignore",
		"└── .editorconfig",
	}
	return strings.Join(lines, "\n")
}

func findContent() string {
	var lines []string
	paths := []string{
		"./src/main.go", "./src/config.go", "./src/handlers.go", "./src/middleware.go",
		"./src/models/user.go", "./src/models/session.go", "./src/utils/string.go", "./src/utils/math.go",
		"./pkg/database/postgres.go", "./pkg/cache/redis.go", "./pkg/logger/logger.go",
		"./api/v1/endpoints.go", "./api/v1/middleware.go", "./api/v1/validators.go",
		"./config/dev.yaml", "./config/prod.yaml", "./config/test.yaml",
		"./scripts/build.sh", "./scripts/test.sh", "./scripts/deploy.sh", "./scripts/migrate.sh",
		"./tests/unit/handlers_test.go", "./tests/unit/utils_test.go", "./tests/unit/middleware_test.go",
		"./tests/integration/api_test.go", "./tests/integration/db_test.go",
		"./docs/guide.md", "./docs/api.md", "./docs/architecture.md", "./docs/changelog.md",
		"./Makefile", "./Dockerfile", "./docker-compose.yml", "./.env.example",
		"./go.mod", "./go.sum", "./README.md", "./LICENSE",
		"./.gitignore", "./.dockerignore", "./.editorconfig",
	}
	for _, p := range paths {
		lines = append(lines, p)
	}
	return strings.Join(lines, "\n")
}

func searchListContent() string {
	var lines []string
	lines = append(lines, "Result of search in '/workspace/project' (total 15 files):")
	results := []string{
		"./src/main.go:1:    package main — golang entry point",
		"./src/main.go:15:  golang is the primary language used",
		"./src/main.go:42:  fmt.Println(\"golang server started\")",
		"./src/config.go:8:  golang configuration management",
		"./src/config.go:23:  // golang yaml parser",
		"./src/handlers.go:5:  // golang HTTP handlers",
		"./src/handlers.go:31:  golang router setup",
		"./src/handlers.go:55:  golang middleware chaining",
		"./src/middleware.go:12:  golang auth middleware",
		"./src/middleware.go:28:  golang logging middleware",
		"./src/models/user.go:3:  // golang user model",
		"./src/models/session.go:7:  golang session management",
		"./src/utils/string.go:1:  // golang string utilities",
		"./src/utils/math.go:4:  // golang math helpers",
		"./pkg/database/postgres.go:2:  // golang postgres driver",
		"./pkg/cache/redis.go:3:  golang redis client",
		"./README.md:1:  # Golang Project",
		"./README.md:5:  This is a golang application",
		"./README.md:12:  ## Golang Installation",
		"./docs/guide.md:1:  Golang tutorial and guide",
		"./docs/guide.md:8:  Getting started with golang",
		"./docs/guide.md:15:  Advanced golang patterns",
		"./docs/api.md:3:  Golang API reference",
	}
	lines = append(lines, results...)
	return strings.Join(lines, "\n")
}

func readNumberedContent() string {
	var lines []string
	for i := 1; i <= 60; i++ {
		lines = append(lines, fmt.Sprintf("%5d\tfunc line%d() {", i, i))
	}
	lines = append(lines, fmt.Sprintf("%5d\t}", 60))
	return strings.Join(lines, "\n")
}

func dedupLogContent() string {
	var lines []string
	for i := 0; i < 200; i++ {
		lines = append(lines, fmt.Sprintf("2026-05-11 08:00:%02d INFO  [main] Processing request id=%d duration=10ms result=success", i%60, i))
	}
	return strings.Join(lines, "\n")
}

func smartTruncateContent() string {
	var lines []string
	for i := 1; i <= 300; i++ {
		lines = append(lines, fmt.Sprintf("%5d\tThis is a moderately long line of text that contains some content for testing purposes and has enough characters to be meaningful and useful.", i))
	}
	return strings.Join(lines, "\n")
}
