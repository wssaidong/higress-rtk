package filters

import (
	"fmt"
	"sort"
	"strings"
)

func Find(input string) string {
	var lines []string
	for _, l := range strings.Split(input, "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 {
		return input
	}

	byDir := make(map[string][]string)
	for _, path := range lines {
		lastSlash := strings.LastIndex(path, "/")
		var dir, basename string
		if lastSlash == -1 {
			dir = "."
			basename = path
		} else {
			dir = path[:lastSlash]
			if dir == "" {
				dir = "/"
			}
			basename = path[lastSlash+1:]
		}
		byDir[dir] = append(byDir[dir], basename)
	}

	dirs := make([]string, 0, len(byDir))
	for d := range byDir {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)

	var out strings.Builder
	fmt.Fprintf(&out, "%d files in %d dirs:\n\n", len(lines), len(dirs))

	showDirs := dirs
	if len(showDirs) > FindTotalDirMax {
		showDirs = showDirs[:FindTotalDirMax]
	}
	for _, dir := range showDirs {
		files := byDir[dir]
		fmt.Fprintf(&out, "%s/ (%d):\n", dir, len(files))
		showFiles := files
		if len(showFiles) > FindPerDirMax {
			showFiles = showFiles[:FindPerDirMax]
		}
		for _, f := range showFiles {
			out.WriteString("  " + f + "\n")
		}
		if len(files) > FindPerDirMax {
			fmt.Fprintf(&out, "  +%d\n", len(files)-FindPerDirMax)
		}
		out.WriteString("\n")
	}
	if len(dirs) > FindTotalDirMax {
		fmt.Fprintf(&out, "+%d more dirs\n", len(dirs)-FindTotalDirMax)
	}

	return out.String()
}
