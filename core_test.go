package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"higress-rtk/filters"
)

func TestAutoDetectGitDiff(t *testing.T) {
	input := "diff --git a/main.go b/main.go\nindex abc..def 100644\n--- a/main.go\n+++ b/main.go\n@@ -1 +1 @@\n-old\n+new\n"
	df := autoDetectFilter(input)
	if df == nil || df.name != "git-diff" {
		t.Fatalf("expected git-diff filter, got %v", df)
	}
}

func TestAutoDetectGitDiffHunk(t *testing.T) {
	input := "@@ -1,5 +1,6 @@\n-old\n+new\n context\n"
	df := autoDetectFilter(input)
	if df == nil || df.name != "git-diff" {
		t.Fatalf("expected git-diff filter for hunk-only input, got %v", df)
	}
}

func TestAutoDetectGitStatus(t *testing.T) {
	input := "On branch main\nChanges to be committed:\n  new file: main.go\n"
	df := autoDetectFilter(input)
	if df == nil || df.name != "git-status" {
		t.Fatalf("expected git-status filter, got %v", df)
	}
}

func TestAutoDetectPorcelain(t *testing.T) {
	input := "M  main.go\nA  config.go\nD  old.go\n?? test.go\nR  a.go b.go\n"
	df := autoDetectFilter(input)
	if df == nil || df.name != "git-status" {
		t.Fatalf("expected git-status for porcelain, got %v", df)
	}
}

func TestAutoDetectGrep(t *testing.T) {
	input := "main.go:1:package main\nconfig.go:10:type Config struct\n"
	df := autoDetectFilter(input)
	if df == nil || df.name != "grep" {
		t.Fatalf("expected grep filter, got %v", df)
	}
}

func TestAutoDetectFind(t *testing.T) {
	input := "src/main.go\nsrc/config.go\nsrc/utils/helper.go\n"
	df := autoDetectFilter(input)
	if df == nil || df.name != "find" {
		t.Fatalf("expected find filter, got %v", df)
	}
}

func TestAutoDetectTree(t *testing.T) {
	input := ".\n├── main.go\n└── config.go\n\n2 directories, 2 files\n"
	df := autoDetectFilter(input)
	if df == nil || df.name != "tree" {
		t.Fatalf("expected tree filter, got %v", df)
	}
}

func TestAutoDetectLs(t *testing.T) {
	input := "total 24\n-rw-r--r--  1 user staff 1234 May 10 10:00 main.go\n-rw-r--r--  1 user staff 5678 May 10 09:00 config.go\n-rw-r--r--  1 user staff 999 May 10 08:00 utils.go\n"
	df := autoDetectFilter(input)
	if df == nil || df.name != "ls" {
		t.Fatalf("expected ls filter, got %v", df)
	}
}

func TestAutoDetectReadNumbered(t *testing.T) {
	input := strings.Repeat("1|x\n", 300)
	df := autoDetectFilter(input)
	if df == nil || df.name != "read-numbered" {
		t.Fatalf("expected read-numbered filter, got %v", df)
	}
}

func TestAutoDetectDedupLog(t *testing.T) {
	var lines []string
	for i := 0; i < 10; i++ {
		lines = append(lines, "unique line content "+strings.Repeat("x", 50))
	}
	input := strings.Join(lines, "\n")
	df := autoDetectFilter(input)
	if df == nil || df.name != "dedup-log" {
		t.Fatalf("expected dedup-log filter, got %v", df)
	}
}

func TestAutoDetectDedupLogFallsThrough(t *testing.T) {
	var lines []string
	for i := 0; i < 10; i++ {
		lines = append(lines, fmt.Sprintf("unique line %d %s", i, strings.Repeat("x", 50)))
	}
	input := strings.Join(lines, "\n")
	df := autoDetectFilter(input)
	if df == nil || df.name != "dedup-log" {
		t.Fatalf("expected dedup-log filter for unique lines, got %v", df)
	}
}

func TestAutoDetectNil(t *testing.T) {
	fn := autoDetectFilter("short text")
	if fn != nil {
		t.Errorf("short text should not match any filter, got %v", fn)
	}
}

func TestCompressTextTooSmall(t *testing.T) {
	cfg := DefaultConfig()
	stats := &Stats{}
	result := compressText("hi", &cfg, stats, "test")
	if result != "hi" {
		t.Errorf("small text should not be compressed, got: %s", result)
	}
}

func TestCompressTextTooLarge(t *testing.T) {
	cfg := DefaultConfig()
	cfg.RawCap = 100
	stats := &Stats{}
	text := strings.Repeat("x", 200)
	result := compressText(text, &cfg, stats, "test")
	if result != text {
		t.Errorf("text over RawCap should not be compressed")
	}
}

func TestCompressTextNoFilter(t *testing.T) {
	cfg := DefaultConfig()
	stats := &Stats{}
	text := "aaa\nbbb\nccc\nddd\n"
	for len(text) < 600 {
		text += "x"
	}
	result := compressText(text, &cfg, stats, "test")
	if result != text {
		t.Errorf("text with no matching filter should be unchanged")
	}
}

func TestCompressTextPanicRecovery(t *testing.T) {
	cfg := DefaultConfig()
	stats := &Stats{}
	input := "diff --git a/a b/b\n"
	for len(input) < 600 {
		input += "x"
	}
	result := compressText(input, &cfg, stats, "test")
	_ = result
}

func TestProcessRequestBodyOpenAITool(t *testing.T) {
	cfg := DefaultConfig()
	diffContent := "diff --git a/main.go b/main.go\nindex abc..def 100644\n--- a/main.go\n+++ b/main.go\n@@ -1,100 +1,100 @@\n"
	for i := 0; i < 200; i++ {
		diffContent += " context line " + strings.Repeat("padding ", 20) + "\n"
	}
	for i := 0; i < 200; i++ {
		diffContent += "+added line " + strings.Repeat("content ", 20) + "\n"
	}
	for i := 0; i < 200; i++ {
		diffContent += "-removed line " + strings.Repeat("data ", 20) + "\n"
	}
	bodyMap := map[string]interface{}{
		"messages": []interface{}{
			map[string]interface{}{
				"role":    "tool",
				"content": diffContent,
			},
		},
	}
	body, _ := json.Marshal(bodyMap)
	newBody, stats := processRequestBody(body, &cfg)
	if stats == nil || len(stats.Hits) == 0 {
		t.Errorf("expected compression hits, got stats=%v", stats)
	}
	if string(newBody) == string(body) {
		t.Errorf("body should have been modified")
	}
}

func TestProcessRequestBodyOpenAIToolArray(t *testing.T) {
	cfg := DefaultConfig()
	diffContent := "diff --git a/a.go b/a.go\n@@ -1,50 +1,50 @@\n"
	for i := 0; i < 200; i++ {
		diffContent += "+new code line " + strings.Repeat("padding ", 20) + "\n"
	}
	bodyMap := map[string]interface{}{
		"messages": []interface{}{
			map[string]interface{}{
				"role": "tool",
				"content": []interface{}{
					map[string]interface{}{
						"type": "text",
						"text": diffContent,
					},
				},
			},
		},
	}
	body, _ := json.Marshal(bodyMap)
	newBody, stats := processRequestBody(body, &cfg)
	if stats == nil || len(stats.Hits) == 0 {
		t.Errorf("expected compression hits for tool array content, got stats=%v", stats)
	}
	if string(newBody) == string(body) {
		t.Errorf("body should have been modified")
	}
}

func TestProcessRequestBodyClaudeString(t *testing.T) {
	cfg := DefaultConfig()
	diffContent := "diff --git a/main.go b/main.go\n@@ -1,50 +1,50 @@\n"
	for i := 0; i < 200; i++ {
		diffContent += "+added " + strings.Repeat("content ", 20) + "\n"
	}
	bodyMap := map[string]interface{}{
		"messages": []interface{}{
			map[string]interface{}{
				"role": "user",
				"content": []interface{}{
					map[string]interface{}{
						"type":      "tool_result",
						"tool_use_id": "tool_123",
						"content":   diffContent,
					},
				},
			},
		},
	}
	body, _ := json.Marshal(bodyMap)
	newBody, stats := processRequestBody(body, &cfg)
	if stats == nil || len(stats.Hits) == 0 {
		t.Errorf("expected compression hits for Claude string content, got stats=%v", stats)
	}
	if string(newBody) == string(body) {
		t.Errorf("body should have been modified")
	}
}

func TestProcessRequestBodyClaudeArray(t *testing.T) {
	cfg := DefaultConfig()
	diffContent := "diff --git a/a.go b/a.go\n@@ -1,50 +1,50 @@\n"
	for i := 0; i < 200; i++ {
		diffContent += "+new code " + strings.Repeat("padding ", 20) + "\n"
	}
	bodyMap := map[string]interface{}{
		"messages": []interface{}{
			map[string]interface{}{
				"role": "user",
				"content": []interface{}{
					map[string]interface{}{
						"type":       "tool_result",
						"tool_use_id": "tool_456",
						"content": []interface{}{
							map[string]interface{}{
								"type": "text",
								"text": diffContent,
							},
						},
					},
				},
			},
		},
	}
	body, _ := json.Marshal(bodyMap)
	newBody, stats := processRequestBody(body, &cfg)
	if stats == nil || len(stats.Hits) == 0 {
		t.Errorf("expected compression hits for Claude array content, got stats=%v", stats)
	}
	_ = newBody
}

func TestProcessRequestBodyResponsesString(t *testing.T) {
	cfg := DefaultConfig()
	diffContent := "diff --git a/a.go b/a.go\n@@ -1,50 +1,50 @@\n"
	for i := 0; i < 200; i++ {
		diffContent += "+code " + strings.Repeat("padding ", 20) + "\n"
	}
	bodyMap := map[string]interface{}{
		"input": []interface{}{
			map[string]interface{}{
				"type":   "function_call_output",
				"output": diffContent,
			},
		},
	}
	body, _ := json.Marshal(bodyMap)
	newBody, stats := processRequestBody(body, &cfg)
	if stats == nil || len(stats.Hits) == 0 {
		t.Errorf("expected compression hits for Responses string, got stats=%v", stats)
	}
	_ = newBody
}

func TestProcessRequestBodyResponsesArray(t *testing.T) {
	cfg := DefaultConfig()
	diffContent := "diff --git a/a.go b/a.go\n@@ -1,50 +1,50 @@\n"
	for i := 0; i < 200; i++ {
		diffContent += "+new " + strings.Repeat("content ", 20) + "\n"
	}
	bodyMap := map[string]interface{}{
		"input": []interface{}{
			map[string]interface{}{
				"type": "function_call_output",
				"output": []interface{}{
					map[string]interface{}{
						"type": "input_text",
						"text": diffContent,
					},
				},
			},
		},
	}
	body, _ := json.Marshal(bodyMap)
	newBody, stats := processRequestBody(body, &cfg)
	if stats == nil || len(stats.Hits) == 0 {
		t.Errorf("expected compression hits for Responses array, got stats=%v", stats)
	}
	_ = newBody
}

func TestProcessRequestBodyClaudeErrorSkipped(t *testing.T) {
	cfg := DefaultConfig()
	diffContent := "diff --git a/a.go b/a.go\n@@ -1,50 +1,50 @@\n"
	for i := 0; i < 200; i++ {
		diffContent += "+code " + strings.Repeat("padding ", 20) + "\n"
	}
	bodyMap := map[string]interface{}{
		"messages": []interface{}{
			map[string]interface{}{
				"role": "user",
				"content": []interface{}{
					map[string]interface{}{
						"type":      "tool_result",
						"is_error":  true,
						"content":   diffContent,
					},
				},
			},
		},
	}
	body, _ := json.Marshal(bodyMap)
	newBody, stats := processRequestBody(body, &cfg)
	if stats != nil && len(stats.Hits) > 0 {
		t.Errorf("error tool_result should not be compressed")
	}
	_ = newBody
}

func TestProcessRequestBodyDisabled(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Enabled = false
	body := []byte(`{"messages": []}`)
	newBody, stats := processRequestBody(body, &cfg)
	if stats != nil {
		t.Errorf("disabled config should return nil stats")
	}
	_ = newBody
}

func TestProcessRequestBodyInvalidJSON(t *testing.T) {
	cfg := DefaultConfig()
	body := []byte(`not json`)
	newBody, stats := processRequestBody(body, &cfg)
	if stats != nil {
		t.Errorf("invalid JSON should return nil stats")
	}
	if string(newBody) != string(body) {
		t.Errorf("invalid JSON should not modify body")
	}
}

func TestProcessRequestBodyNilBodyMap(t *testing.T) {
	cfg := DefaultConfig()
	stats := compressMessages(nil, &cfg)
	if stats != nil {
		t.Errorf("nil bodyMap should return nil stats")
	}
}

func TestProcessRequestBodyNoMessages(t *testing.T) {
	cfg := DefaultConfig()
	body := []byte(`{"model": "gpt-4"}`)
	newBody, stats := processRequestBody(body, &cfg)
	if stats != nil {
		t.Errorf("no messages should return nil stats")
	}
	_ = newBody
}

func TestIsLineNumbered(t *testing.T) {
	var lines []string
	for i := 1; i <= 50; i++ {
		lines = append(lines, fmt.Sprintf("    %d|content", i))
	}
	if !isLineNumbered(lines) {
		t.Errorf("numbered lines should be detected")
	}
}

func TestIsLineNumberedTooFew(t *testing.T) {
	lines := []string{"    1|content", "    2|content", "    3|content"}
	if isLineNumbered(lines) {
		t.Errorf("too few lines should not be detected as numbered")
	}
}

func TestIsLineNumberedNotNumbered(t *testing.T) {
	var lines []string
	for i := 1; i <= 50; i++ {
		lines = append(lines, "just regular text")
	}
	if isLineNumbered(lines) {
		t.Errorf("regular text should not be detected as numbered")
	}
}

func TestIsPathLike(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"src/main.go", true},
		{"./relative/path", true},
		{"/absolute/path", true},
		{"no-path", false},
		{"has:colon", false},
		{"http://example.com", false},
		{"", false},
		{"/", true},
	}
	for _, tt := range tests {
		got := isPathLike(tt.input)
		if got != tt.want {
			t.Errorf("isPathLike(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestIsMostlyPorcelain(t *testing.T) {
	input := "M  main.go\nA  config.go\nD  old.go\n?? test.go\nR  a.go b.go\n"
	if !isMostlyPorcelain(input) {
		t.Errorf("should detect porcelain format")
	}
	if isMostlyPorcelain("just regular text\nline2\nline3") {
		t.Errorf("should not detect porcelain in regular text")
	}
}

func TestNonEmptyLines(t *testing.T) {
	lines := []string{"hello", "", "  ", "world"}
	result := nonEmptyLines(lines)
	if len(result) != 2 {
		t.Errorf("expected 2 non-empty lines, got %d", len(result))
	}
}

func TestCountMatches(t *testing.T) {
	re := filters.SearchListHeaderRe
	text := "Result of search in '/src' (total 3 files):\n- a.go\n- b.go\n"
	n := countMatches(text, re)
	if n != 1 {
		t.Errorf("expected 1 match, got %d", n)
	}
}

func TestCavemanInjection(t *testing.T) {
	bodyMap := map[string]interface{}{
		"messages": []interface{}{
			map[string]interface{}{
				"role":    "system",
				"content": "You are helpful.",
			},
		},
	}
	injectCaveman(bodyMap, "lite")

	msgs := bodyMap["messages"].([]interface{})
	sysMsg := msgs[0].(map[string]interface{})
	content := sysMsg["content"].(string)
	if len(content) <= len("You are helpful.") {
		t.Errorf("caveman prompt should be appended to system message")
	}
}

func TestCavemanClaudeSystem(t *testing.T) {
	bodyMap := map[string]interface{}{
		"system": "You are a coding assistant.",
	}
	injectCaveman(bodyMap, "full")

	sys, ok := bodyMap["system"].(string)
	if !ok {
		t.Fatal("system should still be a string")
	}
	if len(sys) <= len("You are a coding assistant.") {
		t.Errorf("caveman prompt should be appended")
	}
}

func TestCavemanClaudeSystemArray(t *testing.T) {
	bodyMap := map[string]interface{}{
		"system": []interface{}{
			map[string]interface{}{"type": "text", "text": "You are helpful."},
		},
	}
	injectCaveman(bodyMap, "lite")

	sys, ok := bodyMap["system"].([]interface{})
	if !ok {
		t.Fatal("system should still be array")
	}
	if len(sys) != 2 {
		t.Errorf("caveman should append a block, got %d blocks", len(sys))
	}
}

func TestCavemanClaudeSystemArrayWithCache(t *testing.T) {
	bodyMap := map[string]interface{}{
		"system": []interface{}{
			map[string]interface{}{
				"type":          "text",
				"text":          "You are helpful.",
				"cache_control": map[string]interface{}{"type": "ephemeral"},
			},
		},
	}
	injectCaveman(bodyMap, "lite")

	sys, ok := bodyMap["system"].([]interface{})
	if !ok {
		t.Fatal("system should still be array")
	}
	if len(sys) != 2 {
		t.Errorf("caveman should insert block before cache_control, got %d blocks", len(sys))
	}
}

func TestCavemanResponsesInstructions(t *testing.T) {
	bodyMap := map[string]interface{}{
		"instructions": "Be helpful.",
		"input":        []interface{}{},
	}
	injectCaveman(bodyMap, "lite")

	inst, ok := bodyMap["instructions"].(string)
	if !ok {
		t.Fatal("instructions should still be a string")
	}
	if len(inst) <= len("Be helpful.") {
		t.Errorf("caveman prompt should be appended to instructions")
	}
}

func TestCavemanNoSystemMessage(t *testing.T) {
	bodyMap := map[string]interface{}{
		"messages": []interface{}{
			map[string]interface{}{
				"role":    "user",
				"content": "Hello",
			},
		},
	}
	injectCaveman(bodyMap, "lite")

	msgs := bodyMap["messages"].([]interface{})
	if len(msgs) != 2 {
		t.Errorf("should prepend system message, got %d messages", len(msgs))
	}
	sysMsg := msgs[0].(map[string]interface{})
	if sysMsg["role"] != "system" {
		t.Errorf("first message should be system, got role=%v", sysMsg["role"])
	}
}

func TestCavemanInvalidLevel(t *testing.T) {
	bodyMap := map[string]interface{}{
		"messages": []interface{}{},
	}
	injectCaveman(bodyMap, "nonexistent")
	msgs := bodyMap["messages"].([]interface{})
	if len(msgs) != 0 {
		t.Errorf("invalid level should not modify body")
	}
}

func TestCavemanNilBodyMap(t *testing.T) {
	injectCaveman(nil, "lite")
}

func TestCavemanSystemArrayContent(t *testing.T) {
	bodyMap := map[string]interface{}{
		"system": []interface{}{
			map[string]interface{}{
				"type": "text",
				"text": "You are helpful.",
			},
		},
	}
	injectCaveman(bodyMap, "full")

	sys := bodyMap["system"].([]interface{})
	lastBlock := sys[len(sys)-1].(map[string]interface{})
	if lastBlock["type"] != "text" {
		t.Errorf("appended block should be text type")
	}
	text, _ := lastBlock["text"].(string)
	if len(text) == 0 {
		t.Errorf("appended block should have text content")
	}
}

func TestFormatRtkLog(t *testing.T) {
	stats := &Stats{
		BytesBefore: 1000,
		BytesAfter:  600,
		Hits: []Hit{
			{Shape: "test", Filter: "git-diff", Saved: 400},
		},
	}
	log := formatRtkLog(stats)
	if len(log) == 0 {
		t.Errorf("expected log output")
	}
	if !strings.Contains(log, "[RTK]") {
		t.Errorf("log should contain [RTK] prefix")
	}
	if !strings.Contains(log, "40.0%") {
		t.Errorf("log should contain percentage, got: %s", log)
	}
}

func TestFormatRtkLogEmpty(t *testing.T) {
	log := formatRtkLog(nil)
	if log != "" {
		t.Errorf("nil stats should produce empty log")
	}
	log = formatRtkLog(&Stats{})
	if log != "" {
		t.Errorf("empty stats should produce empty log")
	}
}

func TestFormatRtkLogMultipleFilters(t *testing.T) {
	stats := &Stats{
		BytesBefore: 2000,
		BytesAfter:  1000,
		Hits: []Hit{
			{Shape: "a", Filter: "git-diff", Saved: 500},
			{Shape: "b", Filter: "grep", Saved: 300},
			{Shape: "c", Filter: "git-diff", Saved: 200},
		},
	}
	log := formatRtkLog(stats)
	if !strings.Contains(log, "git-diff,grep") {
		t.Errorf("log should list unique filter names, got: %s", log)
	}
	if !strings.Contains(log, "hits=3") {
		t.Errorf("log should show total hits count, got: %s", log)
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if !cfg.Enabled {
		t.Errorf("default config should be enabled")
	}
	if cfg.MinCompressSize != 500 {
		t.Errorf("default MinCompressSize should be 500")
	}
	if cfg.RawCap != 10*1024*1024 {
		t.Errorf("default RawCap should be 10MB")
	}
	if cfg.Caveman.Enabled {
		t.Errorf("default Caveman should be disabled")
	}
}

func TestCavemanOpenAISystemArrayContent(t *testing.T) {
	bodyMap := map[string]interface{}{
		"messages": []interface{}{
			map[string]interface{}{
				"role": "system",
				"content": []interface{}{
					map[string]interface{}{
						"type": "text",
						"text": "You are helpful.",
					},
				},
			},
		},
	}
	injectCaveman(bodyMap, "lite")
	msgs := bodyMap["messages"].([]interface{})
	sysMsg := msgs[0].(map[string]interface{})
	content := sysMsg["content"].([]interface{})
	if len(content) != 2 {
		t.Errorf("should append input_text block to array content, got %d items", len(content))
	}
}

func TestCavemanOpenAISystemNilContent(t *testing.T) {
	bodyMap := map[string]interface{}{
		"messages": []interface{}{
			map[string]interface{}{
				"role":    "system",
				"content": nil,
			},
		},
	}
	injectCaveman(bodyMap, "lite")
	msgs := bodyMap["messages"].([]interface{})
	sysMsg := msgs[0].(map[string]interface{})
	content, ok := sysMsg["content"].(string)
	if !ok || len(content) == 0 {
		t.Errorf("should set content to prompt string for nil content, got: %v", sysMsg["content"])
	}
}

func TestCavemanInputArray(t *testing.T) {
	bodyMap := map[string]interface{}{
		"input": []interface{}{
			map[string]interface{}{
				"role":    "system",
				"content": "You are helpful.",
			},
		},
	}
	injectCaveman(bodyMap, "full")
	input := bodyMap["input"].([]interface{})
	sysMsg := input[0].(map[string]interface{})
	content := sysMsg["content"].(string)
	if len(content) <= len("You are helpful.") {
		t.Errorf("should append to system message in input array")
	}
}

func TestCavemanInputArrayNoSystem(t *testing.T) {
	bodyMap := map[string]interface{}{
		"input": []interface{}{
			map[string]interface{}{
				"role":    "user",
				"content": "Hello",
			},
		},
	}
	injectCaveman(bodyMap, "lite")
	input := bodyMap["input"].([]interface{})
	if len(input) != 2 {
		t.Errorf("should prepend system message to input array, got %d items", len(input))
	}
	sysMsg := input[0].(map[string]interface{})
	if sysMsg["role"] != "system" {
		t.Errorf("first item should be system, got role=%v", sysMsg["role"])
	}
}

func TestCavemanClaudeEmptySystemString(t *testing.T) {
	bodyMap := map[string]interface{}{
		"system": "",
	}
	injectCaveman(bodyMap, "lite")
	sys := bodyMap["system"].(string)
	if len(sys) == 0 {
		t.Errorf("should set prompt for empty system string")
	}
}

func TestCavemanNoSystemField(t *testing.T) {
	bodyMap := map[string]interface{}{}
	injectCaveman(bodyMap, "lite")
	if bodyMap["system"] == nil {
		t.Errorf("should set system field when no messages/system exist")
	}
	sys := bodyMap["system"].(string)
	if len(sys) == 0 {
		t.Errorf("system field should have prompt content")
	}
}

func TestCavemanResponsesEmptyInstructions(t *testing.T) {
	bodyMap := map[string]interface{}{
		"instructions": "",
		"input":        []interface{}{},
	}
	injectCaveman(bodyMap, "lite")
	inst := bodyMap["instructions"].(string)
	if len(inst) == 0 {
		t.Errorf("should set prompt for empty instructions")
	}
}

func TestProcessRequestBodyWithCaveman(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Caveman.Enabled = true
	cfg.Caveman.Level = "lite"
	diffContent := "diff --git a/a.go b/a.go\n@@ -1,50 +1,50 @@\n"
	for i := 0; i < 200; i++ {
		diffContent += "+code " + strings.Repeat("padding ", 20) + "\n"
	}
	bodyMap := map[string]interface{}{
		"messages": []interface{}{
			map[string]interface{}{
				"role":    "system",
				"content": "You are helpful.",
			},
			map[string]interface{}{
				"role":    "tool",
				"content": diffContent,
			},
		},
	}
	body, _ := json.Marshal(bodyMap)
	newBody, stats := processRequestBody(body, &cfg)
	if stats == nil || len(stats.Hits) == 0 {
		t.Errorf("expected compression hits with caveman enabled")
	}
	var result map[string]interface{}
	json.Unmarshal(newBody, &result)
	msgs := result["messages"].([]interface{})
	sysMsg := msgs[0].(map[string]interface{})
	content := sysMsg["content"].(string)
	if !strings.Contains(content, "terse") {
		t.Errorf("caveman prompt should be injected into system message")
	}
}

func TestProcessRequestBodyCavemanOnly(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Caveman.Enabled = true
	cfg.Caveman.Level = "full"
	bodyMap := map[string]interface{}{
		"messages": []interface{}{
			map[string]interface{}{
				"role":    "system",
				"content": "You are helpful.",
			},
		},
	}
	body, _ := json.Marshal(bodyMap)
	newBody, stats := processRequestBody(body, &cfg)
	if stats != nil && len(stats.Hits) > 0 {
		t.Errorf("no compression hits should happen, only caveman injection")
	}
	if string(newBody) == string(body) {
		t.Errorf("body should be modified by caveman injection")
	}
}

