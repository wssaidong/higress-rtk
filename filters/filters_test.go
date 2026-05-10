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

func TestGitDiffMultiFile(t *testing.T) {
	input := `diff --git a/main.go b/main.go
index abc..def 100644
--- a/main.go
+++ b/main.go
@@ -1,3 +1,4 @@
 package main
+import "log"
 func main() {
}
diff --git a/config.go b/config.go
index 111..222 100644
--- a/config.go
+++ b/config.go
@@ -1,3 +1,4 @@
 package main
+import "fmt"
 type Config struct {
}
`
	result := GitDiff(input)
	if !strings.Contains(result, "main.go") {
		t.Errorf("should contain main.go, got: %s", result)
	}
	if !strings.Contains(result, "config.go") {
		t.Errorf("should contain config.go, got: %s", result)
	}
	if !strings.Contains(result, "+1 -0") {
		t.Errorf("should show per-file counts, got: %s", result)
	}
}

func TestGitDiffHunkTruncation(t *testing.T) {
	var buf strings.Builder
	buf.WriteString("diff --git a/big.go b/big.go\n")
	buf.WriteString("index abc..def 100644\n")
	buf.WriteString("--- a/big.go\n")
	buf.WriteString("+++ b/big.go\n")
	buf.WriteString("@@ -1,100 +1,100 @@\n")
	for i := 0; i < 200; i++ {
		fmt.Fprintf(&buf, "+added line %d\n", i)
	}
	result := GitDiff(buf.String())
	if !strings.Contains(result, "truncated") {
		t.Errorf("should show truncation for large hunks, got len=%d", len(result))
	}
}

func TestGitDiffMaxLines(t *testing.T) {
	var buf strings.Builder
	for f := 0; f < 20; f++ {
		fmt.Fprintf(&buf, "diff --git a/file%d.go b/file%d.go\n", f, f)
		fmt.Fprintf(&buf, "--- a/file%d.go\n", f)
		fmt.Fprintf(&buf, "+++ b/file%d.go\n", f)
		fmt.Fprintf(&buf, "@@ -1,50 +1,50 @@\n")
		for i := 0; i < 50; i++ {
			fmt.Fprintf(&buf, "+line %d content here %s\n", i, strings.Repeat("x", 30))
		}
	}
	result := GitDiff(buf.String())
	if !strings.Contains(result, "more changes truncated") {
		t.Errorf("should show overall truncation for maxLines, got len=%d", len(result))
	}
}

func TestGitDiffNoDiffPrefix(t *testing.T) {
	input := "some random text\nwithout diff markers\n"
	result := GitDiff(input)
	if result != "" {
		t.Errorf("non-diff input should produce empty result, got: %s", result)
	}
}

func TestGitDiffContextLines(t *testing.T) {
	input := `diff --git a/main.go b/main.go
index abc..def 100644
--- a/main.go
+++ b/main.go
@@ -1,5 +1,5 @@
 line1
-old
+new
 line3
 line4
 line5
`
	result := GitDiff(input)
	if !strings.Contains(result, "line3") {
		t.Errorf("should include context lines, got: %s", result)
	}
}

func TestGitDiffSkipNoNewlineMarker(t *testing.T) {
	input := `diff --git a/main.go b/main.go
index abc..def 100644
--- a/main.go
+++ b/main.go
@@ -1,3 +1,3 @@
 line1
-old
+new
\ No newline at end of file
`
	result := GitDiff(input)
	if strings.Contains(result, "\\ No newline") {
		t.Errorf("should skip \\ No newline markers, got: %s", result)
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

func TestGitStatusPorcelainBranch(t *testing.T) {
	input := "## main\nM  main.go\nA  config.go\n"
	result := GitStatus(input)
	if !strings.Contains(result, "* main") {
		t.Errorf("should parse ## branch format, got: %s", result)
	}
	if !strings.Contains(result, "Staged") {
		t.Errorf("should show staged files, got: %s", result)
	}
}

func TestGitStatusConflicts(t *testing.T) {
	input := "UU conflict.go\n"
	result := GitStatus(input)
	if !strings.Contains(result, "conflicts") {
		t.Errorf("should detect conflicts, got: %s", result)
	}
}

func TestGitStatusPorcelainModifiedUnstaged(t *testing.T) {
	input := " M main.go\n D deleted.go\n"
	result := GitStatus(input)
	if !strings.Contains(result, "Modified") {
		t.Errorf("should detect unstaged modifications, got: %s", result)
	}
}

func TestGitStatusLongFormRenamed(t *testing.T) {
	input := "On branch develop\nChanges to be committed:\n  renamed:   old.go -> new.go\n"
	result := GitStatus(input)
	if !strings.Contains(result, "Staged") {
		t.Errorf("should show renamed as staged, got: %s", result)
	}
}

func TestGitStatusLongFormBothModified(t *testing.T) {
	input := "Unmerged paths:\n  both modified: merge.go\n"
	result := GitStatus(input)
	if !strings.Contains(result, "conflicts") {
		t.Errorf("should detect both modified as conflict, got: %s", result)
	}
}

func TestGitStatusLongFormDeleted(t *testing.T) {
	input := "Changes not staged for commit:\n  deleted:    old.go\n"
	result := GitStatus(input)
	if !strings.Contains(result, "Modified") {
		t.Errorf("should detect deleted as modified, got: %s", result)
	}
}

func TestGitStatusManyFiles(t *testing.T) {
	var lines []string
	lines = append(lines, "## main")
	for i := 0; i < 20; i++ {
		lines = append(lines, fmt.Sprintf("M  file%d.go", i))
	}
	input := strings.Join(lines, "\n")
	result := GitStatus(input)
	if !strings.Contains(result, "more") {
		t.Errorf("should show truncation for many files, got: %s", result)
	}
}

func TestGitStatusManyUntracked(t *testing.T) {
	var lines []string
	lines = append(lines, "## main")
	for i := 0; i < 20; i++ {
		lines = append(lines, fmt.Sprintf("?? untracked%d.go", i))
	}
	input := strings.Join(lines, "\n")
	result := GitStatus(input)
	if !strings.Contains(result, "Untracked") {
		t.Errorf("should show untracked, got: %s", result)
	}
	if !strings.Contains(result, "more") {
		t.Errorf("should show truncation for many untracked, got: %s", result)
	}
}

func TestGitStatusCleanWithBranch(t *testing.T) {
	input := "## main\n"
	result := GitStatus(input)
	if !strings.Contains(result, "* main") {
		t.Errorf("should show branch, got: %s", result)
	}
	if !strings.Contains(result, "clean") {
		t.Errorf("should show clean, got: %s", result)
	}
}

func TestHumanSize(t *testing.T) {
	tests := []struct {
		bytes int64
		want  string
	}{
		{0, "0B"},
		{100, "100B"},
		{1024, "1.0K"},
		{1536, "1.5K"},
		{1048576, "1.0M"},
		{1572864, "1.5M"},
	}
	for _, tt := range tests {
		got := humanSize(tt.bytes)
		if got != tt.want {
			t.Errorf("humanSize(%d) = %q, want %q", tt.bytes, got, tt.want)
		}
	}
}

func TestLsNoFiles(t *testing.T) {
	input := "total 0\n"
	result := Ls(input)
	if result != input {
		t.Errorf("empty ls should pass through, got: %s", result)
	}
}

func TestLsNoiseDirs(t *testing.T) {
	input := `total 24
drwxr-xr-x  5 user  staff  160 May 10 10:00 node_modules
-rw-r--r--  1 user  staff  1234 May 10 10:00 main.go
`
	result := Ls(input)
	if strings.Contains(result, "node_modules") {
		t.Errorf("should filter noise dirs, got: %s", result)
	}
	if !strings.Contains(result, "main.go") {
		t.Errorf("should keep regular files, got: %s", result)
	}
}

func TestLsManyExtensions(t *testing.T) {
	var lines []string
	lines = append(lines, "total 24")
	exts := []string{".go", ".js", ".ts", ".py", ".rs", ".java", ".c", ".cpp"}
	for i, ext := range exts {
		lines = append(lines, fmt.Sprintf("-rw-r--r--  1 user  staff  100 May 10 10:00 file%d%s", i, ext))
	}
	input := strings.Join(lines, "\n")
	result := Ls(input)
	if !strings.Contains(result, "more") {
		t.Errorf("should truncate extension summary, got: %s", result)
	}
}

func TestSliceMax(t *testing.T) {
	s := []string{"a", "b", "c"}
	got := sliceMax(s, 5)
	if len(got) != 3 {
		t.Errorf("should return full slice when under limit")
	}
	got = sliceMax(s, 2)
	if len(got) != 2 {
		t.Errorf("should truncate slice when over limit")
	}
}
