package prompt

import (
	"strings"
	"testing"
)

func TestDiff_insertion(t *testing.T) {
	a := "line one\nline two"
	b := "line one\nline inserted\nline two"
	out := Diff("v1", "v2", a, b)
	if !strings.Contains(out, "+ line inserted") {
		t.Fatalf("expected inserted line in diff, got:\n%s", out)
	}
	// "line one" and "line two" are unchanged — neither should appear as deleted.
	if strings.Contains(out, "- line one") || strings.Contains(out, "- line two") {
		t.Fatalf("unchanged lines should not appear as deleted:\n%s", out)
	}
}

func TestDiff_deletion(t *testing.T) {
	a := "keep\nremove\nkeep2"
	b := "keep\nkeep2"
	out := Diff("v1", "v2", a, b)
	if !strings.Contains(out, "- remove") {
		t.Fatalf("expected deletion, got:\n%s", out)
	}
}

func TestDiff_identical(t *testing.T) {
	content := "same\ncontent"
	out := Diff("v1", "v2", content, content)
	if out != "No differences found between versions.\n" {
		t.Fatalf("expected no diff message, got:\n%s", out)
	}
}

func TestDiff_empty(t *testing.T) {
	out := Diff("v1", "v2", "", "new line")
	if !strings.Contains(out, "+ new line") {
		t.Fatalf("expected insert of new content, got:\n%s", out)
	}
}

func TestSummarize(t *testing.T) {
	got := Summarize("hello world\nsecond line")
	want := "2 lines, 4 words, 23 chars"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSummarize_empty(t *testing.T) {
	got := Summarize("   \n  ")
	if got != "0 lines, 0 words, 0 chars" {
		t.Fatalf("got %q", got)
	}
}
