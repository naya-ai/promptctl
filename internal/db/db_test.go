package db

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func chdir(t *testing.T, dir string) {
	t.Helper()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
}

func TestInitLoadSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	chdir(t, dir)

	store, err := Init()
	if err != nil {
		t.Fatal(err)
	}

	p := store.GetOrCreatePrompt("system")
	p.AddVersion("hello", "initial", "gpt-4", []string{"prod"})

	if err := store.Save(); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	got, err := loaded.GetPrompt("system")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Versions) != 1 {
		t.Fatalf("expected 1 version, got %d", len(got.Versions))
	}
	if got.Versions[0].Content != "hello" {
		t.Fatalf("content mismatch: %q", got.Versions[0].Content)
	}
	if got.Versions[0].Name != "" {
		t.Fatalf("new versions should not persist redundant name field")
	}
}

func TestFindStoreDirWalkUp(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "src", "app")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}

	storeDir := filepath.Join(root, DirName)
	if err := os.MkdirAll(storeDir, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(storeDir, DBFile)
	if err := os.WriteFile(path, []byte(`{"prompts":{}}`), 0644); err != nil {
		t.Fatal(err)
	}

	chdir(t, sub)
	if !IsInitialized() {
		t.Fatal("expected store to be found from subdirectory")
	}

	loaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.dir != storeDir {
		got, err1 := filepath.EvalSymlinks(loaded.dir)
		want, err2 := filepath.EvalSymlinks(storeDir)
		if err1 != nil || err2 != nil || got != want {
			t.Fatalf("expected dir %q, got %q", storeDir, loaded.dir)
		}
	}
}

func TestAtomicSave(t *testing.T) {
	dir := t.TempDir()
	chdir(t, dir)

	store, err := Init()
	if err != nil {
		t.Fatal(err)
	}
	store.GetOrCreatePrompt("x").AddVersion("y", "m", "", nil)
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, DirName, DBFile)
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("temp file should be renamed away after save")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var parsed Store
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.Prompts) != 1 {
		t.Fatalf("expected 1 prompt in saved store")
	}
}

func TestGetVersionNotFound(t *testing.T) {
	p := &Prompt{Name: "test"}
	if _, err := p.GetVersion(1); err == nil {
		t.Fatal("expected error for missing version")
	}
}

func TestNextIDBackfill(t *testing.T) {
	dir := t.TempDir()
	chdir(t, dir)

	storeDir := filepath.Join(dir, DirName)
	if err := os.MkdirAll(storeDir, 0755); err != nil {
		t.Fatal(err)
	}
	// Legacy store without next_id field.
	legacy := `{"prompts":{"p":{"name":"p","versions":[{"id":1,"content":"a","message":"m","created_at":"2026-01-01T00:00:00Z"},{"id":2,"content":"b","message":"m2","created_at":"2026-01-02T00:00:00Z"}]}}}`
	if err := os.WriteFile(filepath.Join(storeDir, DBFile), []byte(legacy), 0644); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	p, _ := loaded.GetPrompt("p")
	if p.NextID != 2 {
		t.Fatalf("expected NextID=2, got %d", p.NextID)
	}

	// A new version should get ID 3, not collide.
	v := p.AddVersion("c", "new", "", nil)
	if v.ID != 3 {
		t.Fatalf("expected new version ID=3, got %d", v.ID)
	}
}

func TestLegacyVersionNameField(t *testing.T) {
	dir := t.TempDir()
	chdir(t, dir)

	storeDir := filepath.Join(dir, DirName)
	if err := os.MkdirAll(storeDir, 0755); err != nil {
		t.Fatal(err)
	}
	legacy := `{"prompts":{"old":{"name":"old","versions":[{"id":1,"name":"old","content":"c","message":"m","created_at":"2026-01-01T00:00:00Z"}]}}}`
	if err := os.WriteFile(filepath.Join(storeDir, DBFile), []byte(legacy), 0644); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	p, err := loaded.GetPrompt("old")
	if err != nil {
		t.Fatal(err)
	}
	if p.Versions[0].Name != "old" {
		t.Fatalf("legacy name field should still load")
	}
}
