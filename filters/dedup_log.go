package filters

import (
	"fmt"
	"strings"
)

func DedupLog(input string) string {
	lines := strings.Split(input, "\n")
	var out []string
	prev := ""
	runCount := 0
	blankStreak := 0

	flushRun := func() {
		if prev != "" && runCount > 1 {
			out = append(out, fmt.Sprintf("  ... (%d duplicate lines)", runCount-1))
		}
	}

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			if blankStreak < 1 {
				out = append(out, line)
			}
			blankStreak++
			flushRun()
			prev = ""
			runCount = 0
			continue
		}
		blankStreak = 0
		if line == prev {
			runCount++
			continue
		}
		flushRun()
		out = append(out, line)
		prev = line
		runCount = 1
		if len(out) >= DedupLineMax {
			out = append(out, fmt.Sprintf("... (truncated at %d lines)", DedupLineMax))
			return strings.Join(out, "\n")
		}
	}
	flushRun()
	return strings.Join(out, "\n")
}
