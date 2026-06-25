package cli

import "testing"

func TestParseCommitArgs_flagsBeforeName(t *testing.T) {
	name, msg, model, tags, _, err := parseCommitArgs([]string{"-m", "v2", "--model", "gpt-4", "--tag", "prod", "system"})
	if err != nil {
		t.Fatal(err)
	}
	if name != "system" || msg != "v2" || model != "gpt-4" || len(tags) != 1 || tags[0] != "prod" {
		t.Fatalf("unexpected parse result: %q %q %q %v", name, msg, model, tags)
	}
}

func TestParseCommitArgs_flagsAfterName(t *testing.T) {
	name, msg, _, _, _, err := parseCommitArgs([]string{"system", "-m", "v2"})
	if err != nil {
		t.Fatal(err)
	}
	if name != "system" || msg != "v2" {
		t.Fatalf("unexpected parse result: %q %q", name, msg)
	}
}

func TestParseCommitArgs_file(t *testing.T) {
	_, _, _, _, fileName, err := parseCommitArgs([]string{"system", "--file", "/tmp/prompt.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if fileName != "/tmp/prompt.txt" {
		t.Fatalf("expected fileName /tmp/prompt.txt, got %q", fileName)
	}
}

func TestParseCommitArgs_fileShorthand(t *testing.T) {
	_, _, _, _, fileName, err := parseCommitArgs([]string{"system", "-f", "/tmp/prompt.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if fileName != "/tmp/prompt.txt" {
		t.Fatalf("expected fileName /tmp/prompt.txt, got %q", fileName)
	}
}

func TestParseCommitArgs_missingValue(t *testing.T) {
	_, _, _, _, _, err := parseCommitArgs([]string{"-m"})
	if err == nil {
		t.Fatal("expected error for missing flag value")
	}
}

func TestParseCommitArgs_missingName(t *testing.T) {
	_, _, _, _, _, err := parseCommitArgs([]string{"-m", "only message"})
	if err == nil {
		t.Fatal("expected error for missing prompt name")
	}
}

func TestWantsHelp(t *testing.T) {
	if !wantsHelp([]string{"--help"}) {
		t.Fatal("expected help detection for --help")
	}
	if !wantsHelp([]string{"-h"}) {
		t.Fatal("expected help detection for -h")
	}
	if wantsHelp([]string{"system", "-m", "msg"}) {
		t.Fatal("should not detect help for normal args")
	}
}

func TestHasTag(t *testing.T) {
	if !hasTag([]string{"prod", "v2"}, "prod") {
		t.Fatal("expected hasTag to return true")
	}
	if hasTag([]string{"prod"}, "staging") {
		t.Fatal("expected hasTag to return false")
	}
	if hasTag(nil, "prod") {
		t.Fatal("expected hasTag to return false for nil slice")
	}
}

func TestTruncatePreview(t *testing.T) {
	got := truncatePreview("hello\nworld", 20)
	if got != "hello world" {
		t.Fatalf("newlines should become spaces, got %q", got)
	}
	long := "abcdefghijklmnopqrstuvwxyz"
	got = truncatePreview(long, 10)
	if len([]rune(got)) > 11 { // 10 chars + "…"
		t.Fatalf("expected truncation, got %q", got)
	}
}
