// Package store persists draft projects as JSON documents on disk, one
// directory per project with an assets/ folder for uploaded models/images.
package store

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gopal-student21/draft/internal/design"
)

// DefaultDir is used when DRAFT_DIR is unset.
const DefaultDir = ".draft/projects"

// Store manages projects under a root directory.
type Store struct {
	root string
}

// New returns a Store rooted at dir.
func New(dir string) *Store {
	return &Store{root: dir}
}

// NewDefault returns a Store in the user home (honouring DRAFT_DIR).
func NewDefault() (*Store, error) {
	dir := os.Getenv("DRAFT_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		dir = filepath.Join(home, DefaultDir)
	}
	return New(dir), nil
}

// Root returns the projects directory.
func (s *Store) Root() string { return s.root }

// projectDir is the on-disk folder for a project.
func (s *Store) projectDir(name string) string { return filepath.Join(s.root, safe(name)) }

// Safe returns the filesystem-safe, lowercase form of a project name.
func Safe(name string) string { return safe(name) }

// safe makes a name filesystem-safe and lowercase.
func safe(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	return b.String()
}

// Create makes a new project (with starter page) and persists it. It errors
// if a project with the same name already exists (so an editor "get started"
// can fall back to opening the existing one instead of overwriting it).
func (s *Store) Create(name string) (*design.Project, error) {
	if safe(name) == "" {
		return nil, fmt.Errorf("project name %q is not usable", name)
	}
	dir := s.projectDir(name)
	if _, err := os.Stat(filepath.Join(dir, "project.json")); err == nil {
		return nil, fmt.Errorf("project %q already exists", safe(name))
	}
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		return nil, err
	}
	p := design.NewProject(safe(name))
	if err := s.Save(p); err != nil {
		return nil, err
	}
	return p, nil
}

// Get loads a project by name.
func (s *Store) Get(name string) (*design.Project, error) {
	data, err := os.ReadFile(filepath.Join(s.projectDir(name), "project.json"))
	if err != nil {
		return nil, err
	}
	var p design.Project
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	if p.Tokens.Accent == "" {
		p.Tokens = design.DefaultTokens()
	}
	return &p, nil
}

// Save writes a project to disk.
func (s *Store) Save(p *design.Project) error {
	if p == nil {
		return fmt.Errorf("nil project")
	}
	dir := s.projectDir(p.Name)
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "project.json"), data, 0o644)
}

// List returns project names sorted alphabetically.
func (s *Store) List() ([]string, error) {
	entries, err := os.ReadDir(s.root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			if _, err := os.Stat(filepath.Join(s.root, e.Name(), "project.json")); err == nil {
				names = append(names, e.Name())
			}
		}
	}
	sort.Strings(names)
	return names, nil
}

// Remove deletes a project and its assets.
func (s *Store) Remove(name string) error {
	return os.RemoveAll(s.projectDir(name))
}

// SaveAsset stores an uploaded file into the project's assets dir and returns
// the public path (relative to the project) used in exports.
func (s *Store) SaveAsset(project, filename string, r io.Reader) (string, error) {
	filename = safeBase(filename)
	dir := s.projectDir(project)
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, "assets", filename)
	f, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := io.Copy(f, r); err != nil {
		return "", err
	}
	return "assets/" + filename, nil
}

// AssetReader opens a project asset by public path.
func (s *Store) AssetReader(project, publicPath string) (io.ReadCloser, error) {
	if strings.Contains(publicPath, "..") {
		return nil, fmt.Errorf("invalid asset path")
	}
	dir := s.projectDir(project)
	return os.Open(filepath.Join(dir, filepath.FromSlash(publicPath)))
}

// AssetPath returns the absolute path for a public asset path.
func (s *Store) AssetPath(project, publicPath string) string {
	return filepath.Join(s.projectDir(project), filepath.FromSlash(publicPath))
}

// safeBase strips anything path-like from an uploaded filename.
func safeBase(name string) string {
	name = filepath.Base(name)
	var b strings.Builder
	for _, r := range name {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
