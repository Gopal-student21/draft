// Package design defines the draft document model: projects made of pages,
// each page a list of typed blocks. Blocks carry content, style overrides,
// an optional animation and optional 3D transform. Projects carry design
// tokens (color, typography, motion, 3D) so exported sites stay consistent.
package design

import (
	"fmt"
)

// Tokens hold the shared design variables for a project. Exports reference
// them as CSS custom properties so a single change re-themes the site.
type Tokens struct {
	// Colors
	Background string `json:"background"`
	Surface    string `json:"surface"`
	Text       string `json:"text"`
	Muted      string `json:"muted"`
	Accent     string `json:"accent"`
	OnAccent   string `json:"onAccent"`

	// Typography
	FontFamily  string `json:"fontFamily"`
	FontSize    string `json:"fontSize"`
	HeadingFont string `json:"headingFont,omitempty"`

	// Motion
	EaseDefault string  `json:"easeDefault"`
	Duration    float64 `json:"duration"`
	DurFast     float64 `json:"durFast"`

	// 3D
	Perspective string `json:"perspective"`

	Radius   string `json:"radius"`
	MaxWidth string `json:"maxWidth"`
	Gutter   string `json:"gutter"`
}

// DefaultTokens returns a neutral, modern design system.
func DefaultTokens() Tokens {
	return Tokens{
		Background:  "#0b0f1a",
		Surface:     "#121829",
		Text:        "#e6ebf5",
		Muted:       "#94a3b8",
		Accent:      "#6366f1",
		OnAccent:    "#ffffff",
		FontFamily:  "'Inter','Segoe UI',system-ui,sans-serif",
		HeadingFont: "'Inter','Segoe UI',system-ui,sans-serif",
		FontSize:    "16px",
		EaseDefault: "cubic-bezier(0.22,1,0.36,1)",
		Duration:    0.7,
		DurFast:     0.25,
		Perspective: "1200px",
		Radius:      "16px",
		MaxWidth:    "1120px",
		Gutter:      "24px",
	}
}

// Project is a single design document (one website). Persisted as JSON.
type Project struct {
	Name   string  `json:"name"`
	Tokens Tokens  `json:"tokens"`
	Pages  []*Page `json:"pages"`
}

// NewProject returns a project with a single blank page.
func NewProject(name string) *Project {
	p := &Project{Name: name, Tokens: DefaultTokens()}
	p.Pages = []*Page{NewPage("home")}
	return p
}

// Page finds a page by id or name (falling back to the first page).
func (p *Project) Page(idOrName string) *Page {
	if idOrName == "" {
		if len(p.Pages) > 0 {
			return p.Pages[0]
		}
		return nil
	}
	for _, pg := range p.Pages {
		if pg.ID == idOrName || pg.Name == idOrName {
			return pg
		}
	}
	return nil
}

// Page is a single design canvas made of an ordered list of blocks.
type Page struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Blocks []*Block `json:"blocks"`
}

// NewPage returns a blank page.
func NewPage(name string) *Page {
	return &Page{ID: newID("pg"), Name: name}
}

// BlockType enumerates the section types the renderer understands.
type BlockType string

const (
	// Layout & content blocks
	BTNav          BlockType = "nav"
	BTHero         BlockType = "hero"
	BTTrust        BlockType = "trust"
	BTFeatures     BlockType = "features"
	BTTestimonials BlockType = "testimonials"
	BTPricing      BlockType = "pricing"
	BTFAQ          BlockType = "faq"
	BTCTA          BlockType = "cta"
	BTContact      BlockType = "contact"
	BTFooter       BlockType = "footer"
	BTText         BlockType = "text"
	BTImage        BlockType = "image"
	BTButton       BlockType = "button"
	BTDivider      BlockType = "divider"

	// 3D & motion blocks
	BTScene3D  BlockType = "scene3d"
	BTTilt3D   BlockType = "tilt3d"
	BTParallax BlockType = "parallax"
)

// Block is a typed section on a page.
type Block struct {
	ID          string            `json:"id"`
	Type        BlockType         `json:"type"`
	Content     map[string]any    `json:"content,omitempty"`
	Style       map[string]string `json:"style,omitempty"`
	Animation   *Animation        `json:"animation,omitempty"`
	Transform3D *Transform3D      `json:"transform3d,omitempty"`
}

// NewBlock returns a block of the given type with sensible default content.
func NewBlock(t BlockType) *Block {
	return &Block{ID: newID("blk"), Type: t, Content: DefaultContent(t)}
}

// DefaultContent returns starter content for a block type.
func DefaultContent(t BlockType) map[string]any {
	c := map[string]any{}
	switch t {
	case BTNav:
		c["logo"] = "Acme"
		c["links"] = []any{"Features", "Pricing", "FAQ"}
		c["cta"] = "Get started"
		c["ctaHref"] = "#pricing"
	case BTHero:
		c["badge"] = "New · draft powered"
		c["title"] = "Ship a landing page without writing HTML"
		c["subtitle"] = "Design with blocks, animate every section, drop in 3D scenes — then export clean HTML/CSS in one click."
		c["primary"] = "Start designing"
		c["secondary"] = "View template"
		c["image"] = ""
	case BTTrust:
		c["title"] = "Trusted by teams that ship fast"
		c["logos"] = []any{"Acme", "Globex", "Initech", "Umbrella"}
	case BTFeatures:
		c["title"] = "Everything you need, nothing you don't"
		c["subtitle"] = "Four blocks that carry your core story."
		c["items"] = []any{
			map[string]any{"icon": "⚡", "title": "Fast by default", "body": "Static HTML/CSS output loads instantly anywhere."},
			map[string]any{"icon": "🎨", "title": "Design tokens", "body": "Change one color, re-theme the whole page."},
			map[string]any{"icon": "🎬", "title": "Motion built in", "body": "Scroll reveals, hovers and loops without a library."},
			map[string]any{"icon": "🧊", "title": "Real 3D", "body": "Import GLB models and place them in the page."},
		}
	case BTTestimonials:
		c["title"] = "Loved by early users"
		c["items"] = []any{
			map[string]any{"quote": "We shipped our launch page in an afternoon.", "name": "Ariana", "role": "Founder"},
			map[string]any{"quote": "The HTML export is genuinely clean.", "name": "Devon", "role": "Engineer"},
			map[string]any{"quote": "Finally, motion that works in production.", "name": "Priya", "role": "Designer"},
		}
	case BTPricing:
		c["title"] = "Simple pricing"
		c["items"] = []any{
			map[string]any{"name": "Free", "price": "$0", "features": []any{"Unlimited local projects", "HTML/CSS export", "Community blocks"}, "cta": "Start free"},
			map[string]any{"name": "Pro", "price": "$9", "features": []any{"Everything in Free", "3D scenes + video export", "Design tokens sync"}, "cta": "Go Pro"},
			map[string]any{"name": "Team", "price": "$29", "features": []any{"Everything in Pro", "Shared libraries", "Priority support"}, "cta": "Contact us"},
		}
	case BTFAQ:
		c["title"] = "Frequently asked questions"
		c["items"] = []any{
			map[string]any{"q": "Is it free?", "a": "Yes — local, offline, no account. Export works forever."},
			map[string]any{"q": "What does it export?", "a": "Self-contained HTML, CSS and a tiny JS snippet. No frameworks."},
			map[string]any{"q": "Can I add my own 3D models?", "a": "Yes, upload GLB/GLTF files and drop them into a 3D scene."},
		}
	case BTCTA:
		c["title"] = "Ready to design your next page?"
		c["subtitle"] = "It takes about two minutes to go from blank canvas to exported HTML."
		c["primary"] = "Get started free"
		c["secondary"] = "Talk to us"
	case BTContact:
		c["title"] = "Get in touch"
		c["subtitle"] = "Questions, feedback or partnerships — we read everything."
		c["email"] = "hello@example.com"
		c["button"] = "Send message"
	case BTFooter:
		c["brand"] = "Acme"
		c["tagline"] = "Design once, ship everywhere."
		c["links"] = []any{"Features", "Pricing", "FAQ", "Contact"}
		c["copyright"] = "© 2026 Acme. All rights reserved."
	case BTText:
		c["heading"] = "A heading"
		c["body"] = "Replace this text with your own. This is a flexible text section you can drop anywhere."
	case BTImage:
		c["alt"] = "Image"
		c["src"] = ""
		c["caption"] = ""
	case BTButton:
		c["label"] = "Learn more"
		c["href"] = "#"
	case BTDivider:
		// no content
	case BTScene3D:
		c["title"] = "3D product showcase"
		c["subtitle"] = "Drag to orbit · scroll to zoom"
		c["model"] = ""          // asset path or external URL
		c["rotationSpeed"] = 0.5 // auto-rotate turns/sec
		c["light"] = "studio"    // studio | soft | neon
		c["background"] = "transparent"
		c["autoRotate"] = true
		c["showControls"] = true
		c["height"] = "420"
	case BTTilt3D:
		c["title"] = "Cards with depth"
		c["subtitle"] = "Hover to feel the 3D tilt."
		c["items"] = []any{
			map[string]any{"title": "Tilt one", "body": "Mouse-follow perspective tilt, pure CSS."},
			map[string]any{"title": "Tilt two", "body": "Each card tilts toward the cursor."},
			map[string]any{"title": "Tilt three", "body": "Zero JavaScript on export."},
		}
	case BTParallax:
		c["title"] = "Depth that moves with scroll"
		c["subtitle"] = "Layers drift at different speeds for real depth."
		c["layers"] = 3
		c["speed"] = 0.25
	}
	return c
}

// AnimationKind categories supported by the motion engine.
type AnimationKind string

const (
	AKEntrance AnimationKind = "entrance"
	AKHover    AnimationKind = "hover"
	AKLoop     AnimationKind = "loop"
	AKScrub    AnimationKind = "scrub"
)

// Animation describes motion on a block (or its items).
type Animation struct {
	Kind      AnimationKind `json:"kind"`
	Preset    string        `json:"preset"`   // fade-up, slide-left, zoom-in, stagger, float, pulse, marquee, ...
	Duration  float64       `json:"duration"` // seconds
	Delay     float64       `json:"delay"`
	Easing    string        `json:"easing"`    // css easing value
	Direction string        `json:"direction"` // up|down|left|right|in for directional presets
	Stagger   float64       `json:"stagger"`   // seconds between items (stagger presets)
	Parallax  float64       `json:"parallax"`  // translate3d Y distance for scrub
}

// Normalize fills defaults so exports never emit empty animation rules.
func (a *Animation) Normalize() {
	if a.Duration <= 0 {
		a.Duration = 0.7
	}
	if a.Easing == "" {
		a.Easing = "cubic-bezier(0.22,1,0.36,1)"
	}
	if a.Preset == "" {
		switch a.Kind {
		case AKEntrance:
			a.Preset = "fade-up"
		case AKHover:
			a.Preset = "lift"
		case AKLoop:
			a.Preset = "float"
		case AKScrub:
			a.Preset = "scrub"
		}
	}
}

// Transform3D holds CSS 3D transform properties for a block.
type Transform3D struct {
	Perspective     string  `json:"perspective,omitempty"`
	RotateX         float64 `json:"rotateX"`
	RotateY         float64 `json:"rotateY"`
	RotateZ         float64 `json:"rotateZ"`
	TranslateX      float64 `json:"translateX"`
	TranslateY      float64 `json:"translateY"`
	TranslateZ      float64 `json:"translateZ"`
	Scale           float64 `json:"scale"`
	TransformOrigin string  `json:"transformOrigin,omitempty"`
}

// CSS returns the CSS transform value for the transform3d (empty when identity).
func (t *Transform3D) CSS() string {
	if t == nil {
		return ""
	}
	norm := *t
	norm.Scale = norm.ScaleOr()
	if norm.RotateX == 0 && norm.RotateY == 0 && norm.RotateZ == 0 &&
		norm.TranslateX == 0 && norm.TranslateY == 0 && norm.TranslateZ == 0 &&
		norm.Scale == 1 {
		return ""
	}
	s := fmt.Sprintf("translate3d(%vpx,%vpx,%vpx) rotateX(%vdeg) rotateY(%vdeg) rotateZ(%vdeg) scale(%v)",
		t.TranslateX, t.TranslateY, t.TranslateZ, t.RotateX, t.RotateY, t.RotateZ, t.ScaleOr())
	return s
}

// ScaleOr returns 1 when scale is unset (zero value).
func (t *Transform3D) ScaleOr() float64 {
	if t.Scale == 0 {
		return 1
	}
	return t.Scale
}

// MotionPresets returns the preset names per animation kind (for the editor).
func MotionPresets() map[string][]string {
	return map[string][]string{
		"entrance": {"fade-up", "fade-down", "fade-left", "fade-right", "zoom-in", "zoom-out", "rotate-in", "fade-in", "stagger-fade-up", "stagger-zoom-in"},
		"hover":    {"lift", "grow", "glow", "shake"},
		"loop":     {"float", "pulse", "spin", "glow", "wiggle", "marquee"},
		"scrub":    {"scrub"},
	}
}

// CSS returns the css() value of an animation duration in seconds.
func seconds(d float64) string {
	return fmt.Sprintf("%gs", d)
}
