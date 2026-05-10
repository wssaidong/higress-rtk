package filters

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var SearchListHeaderRe = regexp.MustCompile(`^Result of search in '[^']*' \(total (\d+) files?\):`)

func SearchList(input string) string {
	lines := strings.Split(input, "\n")
	if len(lines) == 0 {
		return input
	}

	header := lines[0]
	rest := lines[1:]

	var paths []string
	for _, raw := range rest {
		t := strings.TrimSpace(raw)
		if !strings.HasPrefix(t, "- ") {
			continue
		}
		paths = append(paths, t[2:])
	}
	if len(paths) == 0 {
		return input
	}

	byDir := make(map[string][]string)
	for _, p := range paths {
		slash := strings.LastIndex(p, "/")
		var dir, name string
		if slash == -1 {
			dir = "."
			name = p
		} else {
			dir = p[:slash]
			if dir == "" {
				dir = "/"
			}
			name = p[slash+1:]
		}
		byDir[dir] = append(byDir[dir], name)
	}

	dirs := make([]string, 0, len(byDir))
	for d := range byDir {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)

	var out strings.Builder
	fmt.Fprintf(&out, "%s\n%d files in %d dirs:\n\n", header, len(paths), len(dirs))

	showDirs := dirs
	if len(showDirs) > SearchListTotalDirMax {
		showDirs = showDirs[:SearchListTotalDirMax]
	}
	for _, dir := range showDirs {
		names := byDir[dir]
		fmt.Fprintf(&out, "%s/ (%d):\n", dir, len(names))
		showNames := names
		if len(showNames) > SearchListPerDirMax {
			showNames = showNames[:SearchListPerDirMax]
		}
		for _, n := range showNames {
			out.WriteString("  " + n + "\n")
		}
		if len(names) > SearchListPerDirMax {
			fmt.Fprintf(&out, "  +%d\n", len(names)-SearchListPerDirMax)
		}
		out.WriteString("\n")
	}
	if len(dirs) > SearchListTotalDirMax {
		fmt.Fprintf(&out, "+%d more dirs\n", len(dirs)-SearchListTotalDirMax)
	}

	return strings.TrimRight(out.String(), "\n")
}
