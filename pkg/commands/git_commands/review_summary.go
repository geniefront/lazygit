package git_commands

import (
	"fmt"
	"strconv"
	"strings"
)

type reviewFile struct {
	path       string
	oldPath    string
	insertions int
	deletions  int
	binary     bool
}

func parseReviewNumstat(output string) ([]reviewFile, error) {
	if output == "" {
		return nil, nil
	}

	if !strings.HasSuffix(output, "\x00") {
		return nil, fmt.Errorf("incomplete Git numstat output")
	}
	records := strings.Split(strings.TrimSuffix(output, "\x00"), "\x00")
	files := make([]reviewFile, 0, len(records))
	for index := 0; index < len(records); index++ {
		fields := strings.SplitN(records[index], "\t", 3)
		if len(fields) != 3 {
			return nil, fmt.Errorf("invalid Git numstat record")
		}

		file := reviewFile{path: fields[2], binary: fields[0] == "-" && fields[1] == "-"}
		if file.path == "" {
			if index+2 >= len(records) || records[index+1] == "" || records[index+2] == "" {
				return nil, fmt.Errorf("invalid Git numstat record")
			}
			file.oldPath, file.path = records[index+1], records[index+2]
			index += 2
		}
		if !file.binary {
			insertions, addErr := strconv.Atoi(fields[0])
			deletions, deleteErr := strconv.Atoi(fields[1])
			if addErr != nil || deleteErr != nil || insertions < 0 || deletions < 0 {
				return nil, fmt.Errorf("invalid line counts in %q: adde=%q delete=%q", file.path, fields[0], fields[1])
			}
			file.insertions, file.deletions = insertions, deletions
		}
		files = append(files, file)
	}
	return files, nil
}

var reviewMarkdownEscaper = strings.NewReplacer(
	"\\", "\\\\", "`", "\\`", "*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]", "<", "&lt;", ">", "&gt;",
)

func formatReviewSummary(title string, files []reviewFile) string {
	var result strings.Builder
	fmt.Fprintf(&result, "### %s\n\n", reviewMarkdownEscaper.Replace(title))
	added, removed := 0, 0
	for _, file := range files {
		added += file.insertions
		removed += file.deletions
	}
	fmt.Fprintf(&result, "%d file(s), +%d / -%d\n\n", len(files), added, removed)
	for _, file := range files {
		label := strconv.Quote(file.path)
		if file.oldPath != "" {
			label = strconv.Quote(file.oldPath) + " → " + label
		}
		if file.binary {
			fmt.Fprintf(&result, "- %s (binary)\n", reviewMarkdownEscaper.Replace(label))
		} else {
			fmt.Fprintf(&result, "- %s (+%d / -%d)\n", reviewMarkdownEscaper.Replace(label), file.insertions, file.deletions)
		}
	}
	return result.String()
}

func (self *CommitCommands) GetReviewSummary(hash, subject string) (string, error) {
	args := NewGitCmd("diff-tree").
		Arg("--root", "--no-commit-id", "--no-ext-diff", "--diff-merges=first-parent", "-r", "--numstat", "-z", "--find-renames", hash, "--").
		ToArgv()
	output, err := self.cmd.New(args).DontLog().RunWithOutput()
	if err != nil {
		return "", err
	}
	files, err := parseReviewNumstat(output)
	if err != nil {
		return "", err
	}
	return formatReviewSummary(subject+" ("+shortReviewHash(hash)+")", files), nil
}

func shortReviewHash(hash string) string {
	if len(hash) < 8 {
		return hash
	}
	return hash[:8]
}
