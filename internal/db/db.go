package db

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	DirName = ".promptctl"
	DBFile  = "store.json"
)

// Version represents a single saved version of a prompt.
type Version struct {
	ID        int       `json:"id"`
	Name      string    `json:"name,omitempty"` // legacy; not written for new versions
	Content   string    `json:"content"`
	Message   string    `json:"message"`
	Model     string    `json:"model,omitempty"`
	Tags      []string  `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Prompt represents a named prompt with all its versions.
type Prompt struct {
	Name     string    `json:"name"`
	NextID   int       `json:"next_id,omitempty"`
	Versions []Version `json:"versions"`
}

// Store is the full data store.
type Store struct {
	dir     string // absolute path to .promptctl (not serialized)
	Prompts map[string]*Prompt `json:"prompts"`
}

func findStoreDir() (string, bool) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", false
	}
	dir := cwd
	for {
		candidate := filepath.Join(dir, DirName)
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

func initStoreDir() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cwd, DirName)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}

func storePath(dir string) string {
	return filepath.Join(dir, DBFile)
}

// IsInitialized reports whether a .promptctl directory exists in cwd or a parent.
func IsInitialized() bool {
	_, ok := findStoreDir()
	return ok
}

// Init creates .promptctl in the current directory.
func Init() (*Store, error) {
	dir, err := initStoreDir()
	if err != nil {
		return nil, err
	}
	path := storePath(dir)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		store := &Store{dir: dir, Prompts: make(map[string]*Prompt)}
		if err := save(store); err != nil {
			return nil, err
		}
		return store, nil
	}
	return Load()
}

// Load reads the store from the nearest .promptctl directory.
func Load() (*Store, error) {
	dir, ok := findStoreDir()
	if !ok {
		return nil, fmt.Errorf("not initialized — run 'promptctl init' first")
	}
	path := storePath(dir)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("not initialized — run 'promptctl init' first")
	}
	var store Store
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, err
	}
	store.dir = dir
	if store.Prompts == nil {
		store.Prompts = make(map[string]*Prompt)
	}
	// Backfill NextID for stores written before it was introduced.
	for _, p := range store.Prompts {
		if p.NextID == 0 {
			p.NextID = len(p.Versions)
		}
	}
	return &store, nil
}

func save(store *Store) error {
	path := storePath(store.dir)
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Save persists the store atomically.
func (s *Store) Save() error {
	return save(s)
}

// Lock acquires an advisory file lock on the store directory.
// Returns a release function that must be called when done.
// All concurrent writers (e.g. watch) should acquire this before load+save.
func (s *Store) Lock() (func(), error) {
	path := filepath.Join(s.dir, DBFile+".lock")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		if os.IsExist(err) {
			return nil, fmt.Errorf("store is locked by another process (remove %s to force unlock)", path)
		}
		return nil, fmt.Errorf("acquiring lock: %w", err)
	}
	f.Close()
	return func() { os.Remove(path) }, nil
}

// GetOrCreatePrompt returns an existing prompt or creates one.
func (s *Store) GetOrCreatePrompt(name string) *Prompt {
	if p, ok := s.Prompts[name]; ok {
		return p
	}
	p := &Prompt{Name: name, Versions: []Version{}}
	s.Prompts[name] = p
	return p
}

// GetPrompt returns a prompt by name.
func (s *Store) GetPrompt(name string) (*Prompt, error) {
	p, ok := s.Prompts[name]
	if !ok {
		return nil, fmt.Errorf("prompt %q not found", name)
	}
	return p, nil
}

// AddVersion appends a new version to the prompt.
func (p *Prompt) AddVersion(content, message, model string, tags []string) Version {
	p.NextID++
	v := Version{
		ID:        p.NextID,
		Content:   content,
		Message:   message,
		Model:     model,
		Tags:      tags,
		CreatedAt: time.Now(),
	}
	p.Versions = append(p.Versions, v)
	return v
}

// GetVersion returns a version by id.
func (p *Prompt) GetVersion(id int) (*Version, error) {
	for i := range p.Versions {
		if p.Versions[i].ID == id {
			return &p.Versions[i], nil
		}
	}
	return nil, fmt.Errorf("version %d not found in prompt %q", id, p.Name)
}

// Latest returns the most recent version, or nil if none exist.
func (p *Prompt) Latest() *Version {
	if len(p.Versions) == 0 {
		return nil
	}
	return &p.Versions[len(p.Versions)-1]
}
