package main

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"higress-rtk/filters"
)

var (
	reGitDiff     = regexp.MustCompile(`(?m)^diff --git `)
	reGitDiffHunk = regexp.MustCompile(`(?m)^@@ `)
	reGitStatus   = regexp.MustCompile(`(?m)^On branch |^nothing to commit|^Changes (not |to be )|^Untracked files:`)
	rePorcelain   = regexp.MustCompile(`(?m)^[ MADRCU?!][ MADRCU?!] \S`)
	reTreeGlyph   = regexp.MustCompile(`[├└]──|│  `)
	reLsRow       = regexp.MustCompile(`(?m)^[-dlbcps][rwx-]{9}`)
	reLsTotal     = regexp.MustCompile(`(?m)^total \d+$`)
)

func autoDetectFilter(text string) *detectedFilter {
	head := text
	if len(head) > filters.DetectWindow {
		head = head[:filters.DetectWindow]
		for len(head) > 0 && !utf8.RuneStart(head[len(head)-1]) {
			head = head[:len(head)-1]
		}
	}

	if reGitDiff.MatchString(head) || reGitDiffHunk.MatchString(head) {
		return &detectedFilter{filters.GitDiff, "git-diff"}
	}
	if reGitStatus.MatchString(head) || isMostlyPorcelain(head) {
		return &detectedFilter{filters.GitStatus, "git-status"}
	}

	lines := strings.Split(head, "\n")
	nonEmpty := nonEmptyLines(lines)

	first5 := nonEmpty
	if len(first5) > 5 {
		first5 = first5[:5]
	}
	for _, l := range first5 {
		if isGrepLine(l) {
			return &detectedFilter{filters.Grep, "grep"}
		}
	}

	if len(nonEmpty) >= 3 {
		allPaths := true
		for _, l := range nonEmpty {
			if !isPathLike(l) {
				allPaths = false
				break
			}
		}
		if allPaths {
			return &detectedFilter{filters.Find, "find"}
		}
	}

	if reTreeGlyph.MatchString(head) {
		return &detectedFilter{filters.Tree, "tree"}
	}

	if reLsTotal.MatchString(head) || countMatches(head, reLsRow) >= 3 {
		return &detectedFilter{filters.Ls, "ls"}
	}

	if filters.SearchListHeaderRe.MatchString(head) {
		return &detectedFilter{filters.SearchList, "search-list"}
	}

	if len(lines) >= filters.SmartTruncateMinLines && isLineNumbered(lines) {
		return &detectedFilter{filters.ReadNumbered, "read-numbered"}
	}

	if len(nonEmpty) >= 5 {
		return &detectedFilter{filters.DedupLog, "dedup-log"}
	}

	totalLines := strings.Count(text, "\n") + 1
	if totalLines >= filters.SmartTruncateMinLines {
		return &detectedFilter{filters.SmartTruncate, "smart-truncate"}
	}

	return nil
}

func nonEmptyLines(lines []string) []string {
	var result []string
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			result = append(result, l)
		}
	}
	return result
}

func isGrepLine(line string) bool {
	first := strings.Index(line, ":")
	if first == -1 {
		return false
	}
	second := strings.Index(line[first+1:], ":")
	if second == -1 {
		return false
	}
	lineNumStr := line[first+1 : first+1+second]
	return filters.IsDigits(lineNumStr)
}

func isPathLike(line string) bool {
	t := strings.TrimSpace(line)
	if len(t) == 0 || strings.Contains(t, ":") {
		return false
	}
	if !strings.Contains(t, "/") {
		return false
	}
	// Must have a path separator with content on both sides, or start with ./ or /
	parts := strings.SplitN(t, "/", 2)
	if len(parts) < 2 || len(parts[1]) == 0 {
		return strings.HasPrefix(t, "./") || strings.HasPrefix(t, "/")
	}
	// Exclude URLs (contain ://), dates (only digits and /)
	if strings.Contains(t, "://") {
		return false
	}
	return true
}

func isMostlyPorcelain(head string) bool {
	lines := strings.Split(head, "\n")
	nonBlank := nonEmptyLines(lines)
	if len(nonBlank) < 3 {
		return false
	}
	hits := 0
	for _, l := range nonBlank {
		if rePorcelain.MatchString(l) {
			hits++
		}
	}
	return float64(hits)/float64(len(nonBlank)) >= 0.6
}

func isLineNumbered(lines []string) bool {
	hits, nonEmpty := 0, 0
	sample := lines
	if len(sample) > 100 {
		sample = sample[:100]
	}
	for _, l := range sample {
		if l == "" {
			continue
		}
		nonEmpty++
		if filters.ReadNumberedLineRe.MatchString(l) {
			hits++
		}
	}
	if nonEmpty < 5 {
		return false
	}
	return float64(hits)/float64(nonEmpty) >= filters.ReadNumberedMinHitRatio
}

func countMatches(text string, re *regexp.Regexp) int {
	return len(re.FindAllStringIndex(text, -1))
}
