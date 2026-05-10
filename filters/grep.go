package filters

import (
	"fmt"
	"sort"
	"strings"
)

func Grep(input string) string {
	byFile := make(map[string][][2]string)
	total := 0

	for _, line := range strings.Split(input, "\n") {
		first := strings.Index(line, ":")
		if first == -1 {
			continue
		}
		second := strings.Index(line[first+1:], ":")
		if second == -1 {
			continue
		}
		second += first + 1
		file := line[:first]
		lineNumStr := line[first+1 : second]
		content := line[second+1:]
		if !IsDigits(lineNumStr) {
			continue
		}
		total++
		byFile[file] = append(byFile[file], [2]string{lineNumStr, content})
	}

	if total == 0 {
		return input
	}

	files := make([]string, 0, len(byFile))
	for f := range byFile {
		files = append(files, f)
	}
	sort.Strings(files)

	var out strings.Builder
	fmt.Fprintf(&out, "%d matches in %dF:\n\n", total, len(files))

	for _, file := range files {
		matches := byFile[file]
		fmt.Fprintf(&out, "[file] %s (%d):\n", file, len(matches))
		show := matches
		if len(show) > GrepPerFileMax {
			show = show[:GrepPerFileMax]
		}
		for _, m := range show {
			fmt.Fprintf(&out, "  %4s: %s\n", m[0], strings.TrimSpace(m[1]))
		}
		if len(matches) > GrepPerFileMax {
			fmt.Fprintf(&out, "  +%d\n", len(matches)-GrepPerFileMax)
		}
		out.WriteString("\n")
	}

	return out.String()
}

func IsDigits(s string) bool {
	if len(s) == 0 {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
