package filters

import (
	"fmt"
	"regexp"
	"strings"
)

var ReadNumberedLineRe = regexp.MustCompile(`^\s*\d+\|`)

func ReadNumbered(input string) string {
	lines := strings.Split(input, "\n")
	if len(lines) < SmartTruncateMinLines {
		return input
	}

	head := lines[:SmartTruncateHead]
	tail := lines[len(lines)-SmartTruncateTail:]
	cut := len(lines) - len(head) - len(tail)

	result := make([]string, 0, len(head)+len(tail)+1)
	result = append(result, head...)
	result = append(result, fmt.Sprintf("... +%d lines truncated (file continues)", cut))
	result = append(result, tail...)
	return strings.Join(result, "\n")
}
