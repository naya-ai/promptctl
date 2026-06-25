package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func buildBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "promptctl")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, out)
	}
	return bin
}

func run(t *testing.T, bin, dir, stdin string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func mustRun(t *testing.T, bin, dir string, args ...string) string {
	t.Helper()
	out, err := run(t, bin, dir, "", args...)
	if err != nil {
		t.Fatalf("promptctl %s failed: %v\noutput: %s", strings.Join(args, " "), err, out)
	}
	return out
}

func mustRunIn(t *testing.T, bin, dir, stdin string, args ...string) string {
	t.Helper()
	out, err := run(t, bin, dir, stdin, args...)
	if err != nil {
		t.Fatalf("promptctl %s failed: %v\noutput: %s", strings.Join(args, " "), err, out)
	}
	return out
}

func TestE2E(t *testing.T) {
	bin := buildBinary(t)
	dir := t.TempDir()

	// ── init ──────────────────────────────────────────────────────────────
	out := mustRun(t, bin, dir, "init")
	if !strings.Contains(out, "Initialized") {
		t.Fatalf("init: unexpected output: %s", out)
	}
	mustRun(t, bin, dir, "init") // idempotent

	// ── commit via stdin ──────────────────────────────────────────────────
	mustRunIn(t, bin, dir, "You are a helpful assistant.", "commit", "system", "-m", "initial", "--model", "claude-3", "--tag", "prod")
	mustRunIn(t, bin, dir, "You are a helpful assistant. Always cite sources.", "commit", "system", "-m", "added citation")

	// ── commit via --file ─────────────────────────────────────────────────
	promptFile := filepath.Join(dir, "system.txt")
	if err := os.WriteFile(promptFile, []byte("You are a helpful assistant. Always cite sources and be concise.\n"), 0644); err != nil {
		t.Fatal(err)
	}
	mustRun(t, bin, dir, "commit", "system", "--file", promptFile, "-m", "from file")

	// duplicate content guard
	_, err := run(t, bin, dir, "", "commit", "system", "--file", promptFile, "-m", "dup")
	if err == nil {
		t.Fatal("duplicate commit should error")
	}

	// ── log ───────────────────────────────────────────────────────────────
	out = mustRun(t, bin, dir, "log", "system")
	if !strings.Contains(out, "v1") || !strings.Contains(out, "v3") {
		t.Fatalf("log: missing versions:\n%s", out)
	}

	out = mustRun(t, bin, dir, "log", "system", "--preview")
	if !strings.Contains(out, "helpful assistant") {
		t.Fatalf("log --preview: expected content preview:\n%s", out)
	}

	out = mustRun(t, bin, dir, "log", "system", "--tag", "prod")
	if !strings.Contains(out, "v1") {
		t.Fatalf("log --tag: expected tagged version:\n%s", out)
	}
	if strings.Contains(out, "v2") {
		t.Fatalf("log --tag: untagged version should not appear:\n%s", out)
	}

	out = mustRun(t, bin, dir, "log", "system", "--json")
	if !strings.Contains(out, `"name": "system"`) {
		t.Fatalf("log --json: expected JSON:\n%s", out)
	}

	// ── diff ──────────────────────────────────────────────────────────────
	// shorthand: latest vs previous
	out = mustRun(t, bin, dir, "diff", "system")
	if !strings.Contains(out, "concise") {
		t.Fatalf("diff shorthand: expected change:\n%s", out)
	}

	// two-arg: v1 vs latest
	out = mustRun(t, bin, dir, "diff", "system", "1")
	if !strings.Contains(out, "cite sources") {
		t.Fatalf("diff 2-arg: expected change:\n%s", out)
	}

	// explicit: v1 vs v2
	out = mustRun(t, bin, dir, "diff", "system", "1", "2")
	if !strings.Contains(out, "cite sources") {
		t.Fatalf("diff explicit: expected inserted text:\n%s", out)
	}

	// --help
	out = mustRun(t, bin, dir, "diff", "--help")
	if !strings.Contains(out, "usage") {
		t.Fatalf("diff --help: expected usage:\n%s", out)
	}

	// ── show ──────────────────────────────────────────────────────────────
	out = mustRun(t, bin, dir, "show", "system")
	if !strings.Contains(out, "concise") {
		t.Fatalf("show: expected latest content:\n%s", out)
	}

	out = mustRun(t, bin, dir, "show", "system", "--raw")
	if strings.TrimSpace(out) != "You are a helpful assistant. Always cite sources and be concise." {
		t.Fatalf("show --raw: unexpected: %q", strings.TrimSpace(out))
	}

	out = mustRun(t, bin, dir, "show", "system", "1", "--raw")
	if strings.TrimSpace(out) != "You are a helpful assistant." {
		t.Fatalf("show v1 --raw: unexpected: %q", strings.TrimSpace(out))
	}

	out = mustRun(t, bin, dir, "show", "system", "--json")
	if !strings.Contains(out, `"content"`) {
		t.Fatalf("show --json: expected JSON:\n%s", out)
	}

	// --version-at: should return the version that was latest as of today
	out = mustRun(t, bin, dir, "show", "system", "--version-at", "2030-01-01", "--raw")
	if strings.TrimSpace(out) != "You are a helpful assistant. Always cite sources and be concise." {
		t.Fatalf("show --version-at: unexpected: %q", strings.TrimSpace(out))
	}

	// --version-at: date before any commit should error
	_, err = run(t, bin, dir, "", "show", "system", "--version-at", "2000-01-01")
	if err == nil {
		t.Fatal("show --version-at before any commit should error")
	}

	// ── rollback ──────────────────────────────────────────────────────────
	// duplicate content guard: v3 is already the latest content
	_, err = run(t, bin, dir, "", "rollback", "system", "3")
	if err == nil {
		t.Fatal("rollback to current latest content should error")
	}

	out = mustRun(t, bin, dir, "rollback", "system", "1", "-m", "reverting for test")
	if !strings.Contains(out, "v4") {
		t.Fatalf("rollback: expected v4:\n%s", out)
	}

	// ── search ────────────────────────────────────────────────────────────
	out = mustRun(t, bin, dir, "search", "helpful")
	if !strings.Contains(out, "system") {
		t.Fatalf("search: expected match:\n%s", out)
	}

	// search by tag
	out = mustRun(t, bin, dir, "search", "prod")
	if !strings.Contains(out, "system") {
		t.Fatalf("search by tag: expected match:\n%s", out)
	}

	out = mustRun(t, bin, dir, "search", "zxqwerty_not_found")
	if !strings.Contains(out, "No results") {
		t.Fatalf("search: expected no results:\n%s", out)
	}

	// ── export ────────────────────────────────────────────────────────────
	out = mustRun(t, bin, dir, "export", "system")
	if !strings.Contains(out, "# system") || !strings.Contains(out, "## v1") {
		t.Fatalf("export: unexpected:\n%s", out)
	}

	// export with a prompt that contains backticks
	mustRunIn(t, bin, dir, "Use ```code``` blocks.", "commit", "code-prompt", "-m", "has backticks")
	out = mustRun(t, bin, dir, "export", "code-prompt")
	if strings.Count(out, "~~~") < 2 {
		t.Fatalf("export: backtick content should use ~~~ fences:\n%s", out)
	}
	mustRun(t, bin, dir, "delete", "code-prompt")

	// ── list ──────────────────────────────────────────────────────────────
	out = mustRun(t, bin, dir, "list")
	if !strings.Contains(out, "system") {
		t.Fatalf("list: expected 'system':\n%s", out)
	}

	out = mustRun(t, bin, dir, "list", "--names")
	if strings.TrimSpace(out) != "system" {
		t.Fatalf("list --names: expected 'system', got %q", strings.TrimSpace(out))
	}

	out = mustRun(t, bin, dir, "list", "--json")
	if !strings.Contains(out, `"name": "system"`) {
		t.Fatalf("list --json: unexpected:\n%s", out)
	}

	// ── stats ─────────────────────────────────────────────────────────────
	out = mustRun(t, bin, dir, "stats")
	if !strings.Contains(out, "Prompts:") || !strings.Contains(out, "Total versions:") {
		t.Fatalf("stats: unexpected:\n%s", out)
	}

	// ── copy ──────────────────────────────────────────────────────────────
	mustRun(t, bin, dir, "copy", "system", "system-experimental")
	out = mustRun(t, bin, dir, "list", "--names")
	if !strings.Contains(out, "system") || !strings.Contains(out, "system-experimental") {
		t.Fatalf("copy: both prompts should exist:\n%s", out)
	}
	// copy preserves history
	out = mustRun(t, bin, dir, "log", "system-experimental")
	if !strings.Contains(out, "v1") {
		t.Fatalf("copy: history should be preserved:\n%s", out)
	}
	// copy collision
	_, err = run(t, bin, dir, "", "copy", "system", "system-experimental")
	if err == nil {
		t.Fatal("copy to existing name should error")
	}
	mustRun(t, bin, dir, "delete", "system-experimental")

	// ── completion ────────────────────────────────────────────────────────
	for _, shell := range []string{"bash", "zsh", "fish"} {
		out = mustRun(t, bin, dir, "completion", shell)
		if !strings.Contains(out, "promptctl") {
			t.Fatalf("completion %s: expected script:\n%s", shell, out)
		}
	}

	// ── rename ────────────────────────────────────────────────────────────
	mustRun(t, bin, dir, "rename", "system", "assistant")
	out = mustRun(t, bin, dir, "list", "--names")
	if strings.TrimSpace(out) != "assistant" {
		t.Fatalf("rename: expected 'assistant', got %q", strings.TrimSpace(out))
	}
	mustRunIn(t, bin, dir, "another prompt", "commit", "other", "-m", "init")
	_, err = run(t, bin, dir, "", "rename", "assistant", "other")
	if err == nil {
		t.Fatal("rename to existing name should error")
	}
	mustRun(t, bin, dir, "delete", "other")

	// ── prune ─────────────────────────────────────────────────────────────
	mustRun(t, bin, dir, "prune", "assistant", "--keep", "1")
	out = mustRun(t, bin, dir, "list", "--json")
	if !strings.Contains(out, `"versions": 1`) {
		t.Fatalf("prune: expected 1 version remaining:\n%s", out)
	}

	// ── delete ────────────────────────────────────────────────────────────
	mustRun(t, bin, dir, "delete", "assistant")
	out = mustRun(t, bin, dir, "list")
	if strings.Contains(out, "assistant") {
		t.Fatalf("delete: prompt should be gone:\n%s", out)
	}

	// ── meta commands ─────────────────────────────────────────────────────
	mustRun(t, bin, dir, "help")
	mustRun(t, bin, dir, "version")
	mustRun(t, bin, dir, "--version")
}
