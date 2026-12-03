package funding

import "strings"

// LineDiff is a line-by-line comparison of two files.
// Text prefixes each line with " " (kept), "-" (only in the first file)
// or "+" (only in the second file).
type LineDiff struct {
	Text    string
	Changed int
}

// Diff compares the global file with a repository file, line by line.
func Diff(global, repo []byte) LineDiff {
	left, right := splitLines(global), splitLines(repo)
	lengths := commonSubsequenceLengths(left, right)

	var out strings.Builder
	changed := 0
	i, j := 0, 0
	for i < len(left) || j < len(right) {
		switch {
		case i < len(left) && j < len(right) && left[i] == right[j]:
			out.WriteString(" " + left[i] + "\n")
			i, j = i+1, j+1
		case j == len(right) || (i < len(left) && lengths[i+1][j] >= lengths[i][j+1]):
			out.WriteString("-" + left[i] + "\n")
			i, changed = i+1, changed+1
		default:
			out.WriteString("+" + right[j] + "\n")
			j, changed = j+1, changed+1
		}
	}
	return LineDiff{Text: out.String(), Changed: changed}
}

func splitLines(content []byte) []string {
	text := strings.TrimSuffix(string(content), "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

// commonSubsequenceLengths returns, for each (i, j), the length of the
// longest common subsequence of left[i:] and right[j:].
func commonSubsequenceLengths(left, right []string) [][]int {
	lengths := make([][]int, len(left)+1)
	for i := range lengths {
		lengths[i] = make([]int, len(right)+1)
	}
	for i := len(left) - 1; i >= 0; i-- {
		for j := len(right) - 1; j >= 0; j-- {
			if left[i] == right[j] {
				lengths[i][j] = lengths[i+1][j+1] + 1
			} else {
				lengths[i][j] = max(lengths[i+1][j], lengths[i][j+1])
			}
		}
	}
	return lengths
}
