package filters

import (
	"fmt"
	"regexp"
	"strings"
)

var rePorcelainLine = regexp.MustCompile(`^[ MADRCU?!][ MADRCU?!] `)
var reBranch = regexp.MustCompile(`^On branch (\S+)`)
var reLongForm = regexp.MustCompile(`^\s*(modified|new file|deleted|renamed|both modified):\s+(.+)$`)

func GitStatus(input string) string {
	lines := strings.Split(input, "\n")
	if len(lines) == 0 || (len(lines) == 1 && strings.TrimSpace(lines[0]) == "") {
		return "Clean working tree"
	}

	branch := ""
	var stagedFiles, modifiedFiles, untrackedFiles []string
	staged, modified, untracked, conflicts := 0, 0, 0, 0

	for _, raw := range lines {
		if strings.TrimSpace(raw) == "" {
			continue
		}

		if m := reBranch.FindStringSubmatch(raw); m != nil {
			branch = m[1]
			continue
		}
		if strings.HasPrefix(raw, "## ") {
			branch = strings.TrimPrefix(raw, "## ")
			continue
		}

		if len(raw) >= 3 && rePorcelainLine.MatchString(raw) {
			x := raw[0]
			y := raw[1]
			file := raw[3:]

			if raw[:2] == "??" {
				untracked++
				untrackedFiles = append(untrackedFiles, file)
				continue
			}

			if strings.ContainsRune("MADRC", rune(x)) {
				staged++
				stagedFiles = append(stagedFiles, file)
			} else if x == 'U' {
				conflicts++
			}

			if y == 'M' || y == 'D' {
				modified++
				modifiedFiles = append(modifiedFiles, file)
			}
			continue
		}

		if m := reLongForm.FindStringSubmatch(raw); m != nil {
			kind := m[1]
			path := strings.TrimSpace(m[2])
			switch kind {
			case "both modified":
				conflicts++
			case "modified", "deleted":
				modified++
				modifiedFiles = append(modifiedFiles, path)
			case "new file", "renamed":
				staged++
				stagedFiles = append(stagedFiles, path)
			}
		}
	}

	var out strings.Builder
	if branch != "" {
		out.WriteString("* " + branch + "\n")
	}

	if staged > 0 {
		fmt.Fprintf(&out, "+ Staged: %d files\n", staged)
		for _, f := range sliceMax(stagedFiles, StatusMaxFiles) {
			out.WriteString("   " + f + "\n")
		}
		if len(stagedFiles) > StatusMaxFiles {
			fmt.Fprintf(&out, "   ... +%d more\n", len(stagedFiles)-StatusMaxFiles)
		}
	}

	if modified > 0 {
		fmt.Fprintf(&out, "~ Modified: %d files\n", modified)
		for _, f := range sliceMax(modifiedFiles, StatusMaxFiles) {
			out.WriteString("   " + f + "\n")
		}
		if len(modifiedFiles) > StatusMaxFiles {
			fmt.Fprintf(&out, "   ... +%d more\n", len(modifiedFiles)-StatusMaxFiles)
		}
	}

	if untracked > 0 {
		fmt.Fprintf(&out, "? Untracked: %d files\n", untracked)
		for _, f := range sliceMax(untrackedFiles, StatusMaxUntracked) {
			out.WriteString("   " + f + "\n")
		}
		if len(untrackedFiles) > StatusMaxUntracked {
			fmt.Fprintf(&out, "   ... +%d more\n", len(untrackedFiles)-StatusMaxUntracked)
		}
	}

	if conflicts > 0 {
		fmt.Fprintf(&out, "conflicts: %d files\n", conflicts)
	}

	if staged == 0 && modified == 0 && untracked == 0 && conflicts == 0 {
		out.WriteString("clean — nothing to commit\n")
	}

	return strings.TrimRight(out.String(), "\n")
}

func sliceMax(s []string, n int) []string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
