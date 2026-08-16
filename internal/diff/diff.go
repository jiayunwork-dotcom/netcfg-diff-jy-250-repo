// Package diff computes a line-level diff between two texts using a classic
// longest-common-subsequence (LCS) alignment, then renders it in a simple
// unified format.
package diff

import "strings"

// Kind classifies a diff line.
const (
	Removed = -1
	Context = 0
	Added   = 1
)

// Line is a single row of a diff.
type Line struct {
	Kind int
	Text string
}

// Diff returns the alignment between oldText and newText as a sequence of
// removed/context/added lines.
func Diff(oldText, newText string) []Line {
	a := splitLines(oldText)
	b := splitLines(newText)
	n, m := len(a), len(b)

	// dp[i][j] = length of LCS of a[i:] and b[j:].
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}

	var out []Line
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case a[i] == b[j]:
			out = append(out, Line{Context, a[i]})
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			out = append(out, Line{Removed, a[i]})
			i++
		default:
			out = append(out, Line{Added, b[j]})
			j++
		}
	}
	for ; i < n; i++ {
		out = append(out, Line{Removed, a[i]})
	}
	for ; j < m; j++ {
		out = append(out, Line{Added, b[j]})
	}
	return out
}

// Stats summarizes a diff.
type Stats struct {
	Added    int
	Removed  int
	Context  int
	Changed  bool
}

// Summarize counts the line kinds in a diff.
func Summarize(lines []Line) Stats {
	var s Stats
	for _, l := range lines {
		switch l.Kind {
		case Added:
			s.Added++
		case Removed:
			s.Removed++
		default:
			s.Context++
		}
	}
	s.Changed = s.Added > 0 && s.Removed > 0
	return s
}

// Render writes the diff as unified text ("- " removed, "+ " added, "  " context).
func Render(lines []Line) string {
	var b strings.Builder
	for _, l := range lines {
		switch l.Kind {
		case Removed:
			b.WriteString("- ")
		case Added:
			b.WriteString("+ ")
		default:
			b.WriteString("  ")
		}
		b.WriteString(l.Text)
		b.WriteByte('\n')
	}
	return b.String()
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return []string{""}
	}
	return strings.Split(s, "\n")
}
