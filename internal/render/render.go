// Package render turns a draft project into a self-contained static site:
// index.html + style.css + script.js (+ vendored three.js when a page uses
// 3D scenes). The same pipeline feeds the editor's live preview and the
// PNG/PDF/video capture steps.
package render

import (
	"embed"
	"fmt"
	"strings"

	"github.com/gopal-student21/draft/internal/design"
)

//go:embed vendor/*.js
var vendorFS embed.FS

// Vendor returns a named vendored asset (three.js stack) by filename.
func Vendor(name string) ([]byte, error) {
	return vendorFS.ReadFile("vendor/" + name)
}

// VendorFiles lists the vendored asset filenames.
func VendorFiles() []string {
	entries, err := vendorFS.ReadDir("vendor")
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

// RenderOpts controls the output document.
type RenderOpts struct {
	Static bool // true for screenshot/PDF: animations render at their final state
}

// RenderResult is a rendered page split into its output files.
type RenderResult struct {
	HTML       string
	CSS        string
	JS         string
	NeedsThree bool
}

// RenderProject renders one page of a project.
func RenderProject(p *design.Project, page *design.Page, opts RenderOpts) RenderResult {
	css := buildCSS(p.Tokens, page.Blocks)
	js, needsThree := buildJS(p.Tokens, page.Blocks)
	return RenderResult{
		HTML:       assembleDoc(p, page, opts, needsThree),
		CSS:        css,
		JS:         js,
		NeedsThree: needsThree,
	}
}

func assembleDoc(p *design.Project, page *design.Page, opts RenderOpts, needsThree bool) string {
	var b strings.Builder
	cls := "draft-static"
	if !opts.Static {
		cls = ""
	}
	b.WriteString(`<!doctype html>`)
	b.WriteString(`<html lang="en"`)
	if cls != "" {
		b.WriteString(` class="` + cls + `"`)
	}
	b.WriteString(`>`)
	b.WriteString(`<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">`)
	b.WriteString(fmt.Sprintf(`<title>%s — %s</title>`, esc(page.Name), esc(p.Name)))
	b.WriteString(`<link rel="stylesheet" href="style.css"></head><body>`)
	for _, blk := range page.Blocks {
		b.WriteString(renderBlockSection(blk, opts))
	}
	if needsThree {
		b.WriteString(`<script src="three.min.js"></script>`)
		b.WriteString(`<script src="OrbitControls.js"></script>`)
		b.WriteString(`<script src="GLTFLoader.js"></script>`)
	}
	b.WriteString(`<script src="script.js"></script>`)
	b.WriteString(`</body></html>`)
	return b.String()
}

// renderBlockSection wraps a block's HTML with its section element, animation
// hooks and per-block id (used by style overrides).
func renderBlockSection(b *design.Block, opts RenderOpts) string {
	fullBleed := b.Type == design.BTNav || b.Type == design.BTFooter
	var s strings.Builder
	if fullBleed {
		s.WriteString(fmt.Sprintf(`<div data-draft-id="%s">`, esc(b.ID)))
	} else {
		s.WriteString(fmt.Sprintf(`<section class="draft-block" data-draft-id="%s">`, esc(b.ID)))
	}

	// Animation hooks
	if !opts.Static && b.Animation != nil {
		a := b.Animation
		a.Normalize()
		writeAnimationHooks(&s, b, a)
	}
	if b.Type == design.BTParallax {
		speed := b.F("speed")
		if speed == 0 {
			speed = 0.25
		}
		s.WriteString(` data-scrub data-scrub-speed="` + fnum(speed) + `"`)
	}

	renderer := blockRenderers[b.Type]
	if renderer == nil {
		renderer = renderText
	}
	inner := renderer(b)
	if fullBleed {
		s.WriteString(inner)
	} else {
		s.WriteString(`<div class="draft-inner">`)
		s.WriteString(inner)
		s.WriteString(`</div>`)
	}
	if fullBleed {
		s.WriteString(`</div>`)
	} else {
		s.WriteString(`</section>`)
	}
	return s.String()
}

// writeAnimationHooks adds classes, data attributes and timing vars for an
// animation to a block's opening tag.
func writeAnimationHooks(s *strings.Builder, b *design.Block, a *design.Animation) {
	style := fmt.Sprintf("--e-dur:%ss;--e-delay:%ss;--e-ease:%s;",
		fnum(a.Duration), fnum(a.Delay), a.Easing)
	switch a.Kind {
	case design.AKEntrance:
		if strings.HasPrefix(a.Preset, "stagger") {
			s.WriteString(` class="draft-block draft-enter-stagger"`)
			if a.Stagger > 0 {
				s.WriteString(fmt.Sprintf(` data-e-stagger="%s"`, fnum(a.Stagger)))
			}
		} else {
			s.WriteString(` class="draft-block draft-enter"`)
			s.WriteString(` data-e-preset="` + esc(a.Preset) + `"`)
			s.WriteString(fmt.Sprintf(` style="%s"`, style))
		}
	case design.AKHover:
		s.WriteString(` data-h-preset="` + esc(a.Preset) + `"`)
		s.WriteString(fmt.Sprintf(` style="%s"`, style))
	case design.AKLoop:
		s.WriteString(` data-l-preset="` + esc(a.Preset) + `"`)
		s.WriteString(fmt.Sprintf(` style="%s"`, style))
	case design.AKScrub:
		s.WriteString(` data-scrub`)
		if a.Parallax > 0 {
			s.WriteString(fmt.Sprintf(` data-scrub-speed="%s"`, fnum(a.Parallax)))
		}
	}
}

// markStaggerItems tags direct children so the observer staggers them.
func markStaggerItems(b *design.Block) {
	// The observer adds .draft-enter-item to children at reveal time and sets
	// --stagger-delay on each; no static mutation needed.
	_ = b
}
