package filters

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var lsDateRe = regexp.MustCompile(`\s+(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\s+\d{1,2}\s+(\d{4}|\d{2}:\d{2})\s+`)

type fileEntry struct {
	ext   string
	count int
}

func humanSize(bytes int64) string {
	if bytes >= 1<<20 {
		return fmt.Sprintf("%.1fM", float64(bytes)/(1<<20))
	}
	if bytes >= 1024 {
		return fmt.Sprintf("%.1fK", float64(bytes)/1024)
	}
	return fmt.Sprintf("%dB", bytes)
}

func parseLsLine(line string) (fileType byte, size int64, name string, ok bool) {
	m := lsDateRe.FindStringIndex(line)
	if m == nil {
		return 0, 0, "", false
	}
	name = line[m[1]:]
	beforeDate := line[:m[0]]
	parts := strings.Fields(beforeDate)
	if len(parts) < 4 {
		return 0, 0, "", false
	}
	perms := parts[0]
	ft := perms[0]
	var sz int64
	for i := len(parts) - 1; i >= 0; i-- {
		if n, err := strconv.Atoi(parts[i]); err == nil {
			sz = int64(n)
			break
		}
	}
	return ft, sz, name, true
}

func containsString(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}

func Ls(input string) string {
	var dirs []string
	var files [][2]string
	byExt := make(map[string]int)

	for _, line := range strings.Split(input, "\n") {
		if strings.HasPrefix(line, "total ") || line == "" {
			continue
		}
		ft, size, name, ok := parseLsLine(line)
		if !ok {
			continue
		}
		if name == "." || name == ".." {
			continue
		}
		if containsString(LsNoiseDirs, name) {
			continue
		}

		if ft == 'd' {
			dirs = append(dirs, name)
		} else if ft == '-' || ft == 'l' {
			dot := strings.LastIndex(name, ".")
			var ext string
			if dot > 0 {
				ext = name[dot:]
			} else {
				ext = "no ext"
			}
			byExt[ext]++
			files = append(files, [2]string{name, humanSize(size)})
		}
	}

	if len(dirs) == 0 && len(files) == 0 {
		return input
	}

	var out strings.Builder
	for _, d := range dirs {
		out.WriteString(d + "/\n")
	}
	for _, f := range files {
		out.WriteString(f[0] + "  " + f[1] + "\n")
	}

	fmt.Fprintf(&out, "\nSummary: %d files, %d dirs", len(files), len(dirs))
	if len(byExt) > 0 {
		exts := make([]fileEntry, 0, len(byExt))
		for e, c := range byExt {
			exts = append(exts, fileEntry{e, c})
		}
		sort.Slice(exts, func(i, j int) bool { return exts[i].count > exts[j].count })
		show := exts
		if len(show) > LsExtSummaryTop {
			show = show[:LsExtSummaryTop]
		}
		var parts []string
		for _, e := range show {
			parts = append(parts, fmt.Sprintf("%d %s", e.count, e.ext))
		}
		out.WriteString(" (" + strings.Join(parts, ", "))
		if len(exts) > LsExtSummaryTop {
			fmt.Fprintf(&out, ", +%d more", len(exts)-LsExtSummaryTop)
		}
		out.WriteString(")")
	}

	return out.String()
}
