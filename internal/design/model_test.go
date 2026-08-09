package design

import (
	"encoding/json"
	"testing"
)

func TestDefaultTokens(t *testing.T) {
	ts := DefaultTokens()
	if ts.Background == "" || ts.Text == "" || ts.Accent == "" {
		t.Fatal("default tokens should populate core colors")
	}
	if ts.FontFamily == "" {
		t.Fatal("default tokens should set a font family")
	}
}

func TestNewProject(t *testing.T) {
	p := NewProject("site")
	if p.Name != "site" {
		t.Fatalf("name = %q, want site", p.Name)
	}
	if len(p.Pages) != 1 {
		t.Fatalf("pages = %d, want 1", len(p.Pages))
	}
	if got := p.Page(""); got == nil {
		t.Fatal("Page() with empty selector should fall back to first page")
	}
	if got := p.Page("home"); got == nil {
		t.Fatal("Page() should find page by name")
	}
	if got := p.Page("nope"); got != nil {
		t.Fatal("Page() should return nil for unknown page")
	}
}

func TestBlockDefaults(t *testing.T) {
	for _, ct := range BlockCatalog() {
		b := NewBlock(ct.Type)
		if b.ID == "" {
			t.Fatalf("block %s has empty id", ct.Type)
		}
		if b.Type != ct.Type {
			t.Fatalf("block type = %q, want %q", b.Type, ct.Type)
		}
		switch ct.Type {
		case BTHero:
			if b.S("title") == "" {
				t.Fatal("hero should have default title")
			}
		case BTPricing:
			if n := len(b.MapItems("items")); n != 3 {
				t.Fatalf("pricing tiers = %d, want 3", n)
			}
		case BTFeatures:
			if n := len(b.MapItems("items")); n != 4 {
				t.Fatalf("feature cards = %d, want 4", n)
			}
		case BTScene3D:
			if !b.B("autoRotate") {
				t.Fatal("3D scene should default auto-rotate on")
			}
		case BTTilt3D:
			if n := len(b.MapItems("items")); n != 3 {
				t.Fatalf("tilt cards = %d, want 3", n)
			}
		}
	}
}

func TestAnimationNormalize(t *testing.T) {
	a := &Animation{Kind: AKEntrance}
	a.Normalize()
	if a.Preset != "fade-up" {
		t.Fatalf("entrance default preset = %q", a.Preset)
	}
	if a.Duration <= 0 || a.Easing == "" {
		t.Fatal("normalize should fill duration and easing")
	}
}

func TestTransformCSS(t *testing.T) {
	if (*Transform3D)(nil).CSS() != "" {
		t.Fatal("nil transform should render empty")
	}
	id := &Transform3D{}
	if id.CSS() != "" {
		t.Fatalf("identity transform should be empty, got %q", id.CSS())
	}
	rot := &Transform3D{RotateY: 45}
	if rot.CSS() == "" {
		t.Fatal("rotation should produce a transform value")
	}
}

func TestJSONRoundTrip(t *testing.T) {
	p := NewProject("x")
	p.Pages[0].Blocks = append(p.Pages[0].Blocks, NewBlock(BTHero))
	p.Pages[0].Blocks[0].Animation = &Animation{Kind: AKEntrance, Preset: "zoom-in", Duration: 0.5}
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var back Project
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if back.Pages[0].Blocks[0].Animation.Preset != "zoom-in" {
		t.Fatal("animation did not survive JSON round-trip")
	}
}

func TestItemAccessors(t *testing.T) {
	m := map[string]any{"price": "$9", "count": 3, "on": true}
	if ItemS(m, "price") != "$9" {
		t.Fatal("ItemS mismatch")
	}
	if ItemF(m, "count") != 3 {
		t.Fatal("ItemF mismatch")
	}
	if !ItemB(m, "on") {
		t.Fatal("ItemB mismatch")
	}
	if ItemS(nil, "price") != "" {
		t.Fatal("ItemS should be empty for nil map")
	}
}
