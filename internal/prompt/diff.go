package prompt

import (
	"fmt"
	"os"
	"strings"
)

type diffKind int

const (
	diffEqual diffKind = iota
	diffDelete
	diffInsert
)

type diffLine struct {
	kind diffKind
	text string
}

const (
	colorRed   = "\033[31m"
	colorGreen = "\033[32m"
	colorReset = "\033[0m"
)

// IsColorEnabled reports whether ANSI color should be used on stdout.
func IsColorEnabled() bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

// Diff produces a line-by-line diff between two prompt contents using LCS.
// Output is colorized when stdout is a terminal and NO_COLOR is not set.
func Diff(nameA, nameB, contentA, contentB string) string {
	linesA := splitLines(contentA)
	linesB := splitLines(contentB)
	ops := lcsDiff(linesA, linesB)

	color := IsColorEnabled()
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("--- %s\n", nameA))
	sb.WriteString(fmt.Sprintf("+++ %s\n", nameB))
	sb.WriteString("\n")

	changed := false
	for _, op := range ops {
		switch op.kind {
		case diffEqual:
			sb.WriteString(fmt.Sprintf("  %s\n", op.text))
		case diffDelete:
			changed = true
			if color {
				sb.WriteString(fmt.Sprintf("%s- %s%s\n", colorRed, op.text, colorReset))
			} else {
				sb.WriteString(fmt.Sprintf("- %s\n", op.text))
			}
		case diffInsert:
			changed = true
			if color {
				sb.WriteString(fmt.Sprintf("%s+ %s%s\n", colorGreen, op.text, colorReset))
			} else {
				sb.WriteString(fmt.Sprintf("+ %s\n", op.text))
			}
		}
	}

	if !changed {
		return "No differences found between versions.\n"
	}
	return sb.String()
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// lcsDiff returns edit operations derived from the longest common subsequence.
func lcsDiff(a, b []string) []diffLine {
	n, m := len(a), len(b)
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

	var ops []diffLine
	i, j := 0, 0
	for i < n && j < m {
		if a[i] == b[j] {
			ops = append(ops, diffLine{diffEqual, a[i]})
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			ops = append(ops, diffLine{diffDelete, a[i]})
			i++
		} else {
			ops = append(ops, diffLine{diffInsert, b[j]})
			j++
		}
	}
	for i < n {
		ops = append(ops, diffLine{diffDelete, a[i]})
		i++
	}
	for j < m {
		ops = append(ops, diffLine{diffInsert, b[j]})
		j++
	}

	return ops
}

// Summarize returns a short stats summary of prompt content.
func Summarize(content string) string {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return "0 lines, 0 words, 0 chars"
	}
	lines := strings.Split(trimmed, "\n")
	words := len(strings.Fields(trimmed))
	chars := len(trimmed)
	return fmt.Sprintf("%d lines, %d words, %d chars", len(lines), words, chars)
}
