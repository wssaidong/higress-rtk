package filters

import (
	"fmt"
	"strings"
	"testing"
)

func TestGitDiff(t *testing.T) {
	input := `diff --git a/main.go b/main.go
index abc123..def456 100644
--- a/main.go
+++ b/main.go
@@ -1,5 +1,6 @@
 package main

 import "fmt"
+import "log"

 func main() {
`
	result := GitDiff(input)
	if !strings.Contains(result, "main.go") {
		t.Errorf("GitDiff should contain file name, got: %s", result)
	}
	if !strings.Contains(result, "+1") {
		t.Errorf("GitDiff should show added count, got: %s", result)
	}
}

func TestGitStatus(t *testing.T) {
	input := `On branch main
Changes to be committed:
  new file:   main.go

Changes not staged for commit:
  modified:   config.go

Untracked files:
  test.go
`
	result := GitStatus(input)
	if !strings.Contains(result, "* main") {
		t.Errorf("GitStatus should contain branch, got: %s", result)
	}
	if !strings.Contains(result, "Staged") {
		t.Errorf("GitStatus should show staged files, got: %s", result)
	}
	if !strings.Contains(result, "Modified") {
		t.Errorf("GitStatus should show modified files, got: %s", result)
	}
}

func TestGitStatusClean(t *testing.T) {
	result := GitStatus("")
	if result != "Clean working tree" {
		t.Errorf("Empty status should be clean, got: %s", result)
	}
}

func TestGrep(t *testing.T) {
	input := `main.go:1:package main
main.go:5:func main()
config.go:10:type Config struct
config.go:20:func New() *Config
`
	result := Grep(input)
	if !strings.Contains(result, "4 matches") {
		t.Errorf("Grep should count matches, got: %s", result)
	}
	if !strings.Contains(result, "[file] config.go") {
		t.Errorf("Grep should group by file, got: %s", result)
	}
}

func TestGrepNoMatch(t *testing.T) {
	input := "no grep format here"
	result := Grep(input)
	if result != input {
		t.Errorf("Grep should pass through non-matching input, got: %s", result)
	}
}

func TestFind(t *testing.T) {
	input := `src/main.go
src/config.go
src/utils/helper.go
README.md
`
	result := Find(input)
	if !strings.Contains(result, "4 files") {
		t.Errorf("Find should count files, got: %s", result)
	}
	if !strings.Contains(result, "src/") {
		t.Errorf("Find should group by directory, got: %s", result)
	}
}

func TestLs(t *testing.T) {
	input := `total 24
drwxr-xr-x  5 user  staff  160 May 10 10:00 .
drwxr-xr-x  3 user  staff   96 May 10 09:00 ..
-rw-r--r--  1 user  staff  1234 May 10 10:00 main.go
-rw-r--r--  1 user  staff  5678 May 10 09:00 config.go
`
	result := Ls(input)
	if !strings.Contains(result, "main.go") {
		t.Errorf("Ls should contain file names, got: %s", result)
	}
	if !strings.Contains(result, "Summary") {
		t.Errorf("Ls should contain summary, got: %s", result)
	}
}

func TestTree(t *testing.T) {
	input := `.
├── main.go
├── config.go
└── utils/
    └── helper.go

2 directories, 3 files
`
	result := Tree(input)
	if !strings.Contains(result, "main.go") {
		t.Errorf("Tree should contain entries, got: %s", result)
	}
	if strings.Contains(result, "directories") {
		t.Errorf("Tree should strip summary line, got: %s", result)
	}
}

func TestDedupLog(t *testing.T) {
	input := "line1\nline1\nline1\nline2\nline3\n"
	result := DedupLog(input)
	if !strings.Contains(result, "2 duplicate lines") {
		t.Errorf("DedupLog should collapse duplicates, got: %s", result)
	}
}

func TestSmartTruncate(t *testing.T) {
	var lines []string
	for i := 0; i < 300; i++ {
		lines = append(lines, "line content here")
	}
	input := strings.Join(lines, "\n")

	result := SmartTruncate(input)
	if !strings.Contains(result, "lines truncated") {
		t.Errorf("SmartTruncate should truncate long input, got len=%d", len(result))
	}
	if len(result) >= len(input) {
		t.Errorf("SmartTruncate should reduce size, got %d >= %d", len(result), len(input))
	}
}

func TestSmartTruncateSkip(t *testing.T) {
	input := "short\ninput\n"
	result := SmartTruncate(input)
	if result != input {
		t.Errorf("SmartTruncate should skip short input, got: %s", result)
	}
}

func TestReadNumbered(t *testing.T) {
	var inputLines []string
	for i := 1; i <= 300; i++ {
		inputLines = append(inputLines, fmt.Sprintf("    %d|content here", i))
	}
	input := strings.Join(inputLines, "\n")
	result := ReadNumbered(input)
	if !strings.Contains(result, "truncated") {
		t.Errorf("ReadNumbered should truncate, got: %s", result[:200])
	}
	if !strings.Contains(result, "    1|content here") {
		t.Errorf("ReadNumbered should keep head, got: %s", result[:200])
	}
	if !strings.Contains(result, "  300|content here") {
		t.Errorf("ReadNumbered should keep tail, got: %s", result[len(result)-200:])
	}
}

func TestSearchList(t *testing.T) {
	input := `Result of search in '/src' (total 3 files):
- src/main.go
- src/config.go
- src/utils/helper.go
`
	result := SearchList(input)
	if !strings.Contains(result, "3 files") {
		t.Errorf("SearchList should count files, got: %s", result)
	}
	if !strings.Contains(result, "src/") {
		t.Errorf("SearchList should group by directory, got: %s", result)
	}
}
