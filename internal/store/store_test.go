package store

import (
	"strings"
	"testing"

	"github.com/gopal-student21/draft/internal/design"
)

func TestStoreCRUD(t *testing.T) {
	s := New(t.TempDir())
	p, err := s.Create("My Site")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "my-site" {
		t.Fatalf("name = %q, want my-site", p.Name)
	}

	got, err := s.Get("my-site")
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "my-site" {
		t.Fatalf("got name %q", got.Name)
	}
	if got.Tokens.Accent == "" {
		t.Fatal("tokens should be populated on load")
	}

	names, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 1 || names[0] != "my-site" {
		t.Fatalf("list = %v", names)
	}

	if err := s.Remove("my-site"); err != nil {
		t.Fatal(err)
	}
	names, _ = s.List()
	if len(names) != 0 {
		t.Fatal("project should be removed")
	}
}

func TestStoreEmptyList(t *testing.T) {
	s := New(t.TempDir())
	names, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 0 {
		t.Fatalf("empty dir should list nothing, got %v", names)
	}
}

func TestStoreSaveRoundTrip(t *testing.T) {
	s := New(t.TempDir())
	p, _ := s.Create("x")
	p.Pages[0].Blocks = append(p.Pages[0].Blocks, design.NewBlock(design.BTScene3D))
	block := p.Pages[0].Blocks[0]
	block.Content["model"] = "assets/shoe.glb"
	if err := s.Save(p); err != nil {
		t.Fatal(err)
	}
	got, _ := s.Get("x")
	if got.Pages[0].Blocks[0].S("model") != "assets/shoe.glb" {
		t.Fatal("block content should round-trip")
	}
}

func TestStoreAsset(t *testing.T) {
	s := New(t.TempDir())
	_, _ = s.Create("x")
	path, err := s.SaveAsset("x", "../../evil/logo.png", strings.NewReader("PNGDATA"))
	if err != nil {
		t.Fatal(err)
	}
	if path != "assets/logo.png" {
		t.Fatalf("asset path = %q", path)
	}
	r, err := s.AssetReader("x", path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	buf := make([]byte, 8)
	n, err := r.Read(buf)
	if err != nil && n == 0 {
		t.Fatal(err)
	}
	if string(buf[:n]) != "PNGDATA" {
		t.Fatalf("asset content = %q", buf[:n])
	}
	if _, err := s.AssetReader("x", "assets/../../etc/passwd"); err == nil {
		t.Fatal("path traversal should be rejected")
	}
}

func TestStoreBadName(t *testing.T) {
	s := New(t.TempDir())
	if _, err := s.Create("   "); err == nil {
		t.Fatal("blank name should error")
	}
}
