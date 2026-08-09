package render

import (
	"fmt"
	"strings"

	"github.com/gopal-student21/draft/internal/design"
)

// buildCSS assembles the full stylesheet for a project.
func buildCSS(t design.Tokens, blocks []*design.Block) string {
	var b strings.Builder
	b.WriteString(cssRoot(t))
	b.WriteString(cssBase())
	b.WriteString(cssBlocks())
	b.WriteString(cssPerBlock(blocks))
	b.WriteString(cssMotion(t))
	b.WriteString(cssResponsive)
	return b.String()
}

func cssRoot(t design.Tokens) string {
	return fmt.Sprintf(`:root {
  --bg: %s;
  --surface: %s;
  --text: %s;
  --muted: %s;
  --accent: %s;
  --on-accent: %s;
  --font: %s;
  --font-heading: %s;
  --ease: %s;
  --dur: %ss;
  --dur-fast: %ss;
  --perspective: %s;
  --radius: %s;
  --maxw: %s;
  --gutter: %s;
}
`, t.Background, t.Surface, t.Text, t.Muted, t.Accent, t.OnAccent,
		t.FontFamily, t.HeadingFont, t.EaseDefault, fnum(t.Duration), fnum(t.DurFast),
		t.Perspective, t.Radius, t.MaxWidth, t.Gutter)
}

func cssBase() string {
	return `* { box-sizing: border-box; margin: 0; }
html { scroll-behavior: smooth; }
body {
  background: var(--bg);
  color: var(--text);
  font-family: var(--font);
  font-size: 16px;
  line-height: 1.6;
  -webkit-font-smoothing: antialiased;
}
img { max-width: 100%; display: block; }
a { color: inherit; text-decoration: none; }
h1,h2,h3,h4 { font-family: var(--font-heading); line-height: 1.15; font-weight: 800; letter-spacing: -0.02em; }
.draft-block { padding: 5rem var(--gutter); }
.draft-inner { max-width: var(--maxw); margin: 0 auto; }
.draft-h1 { font-size: clamp(2.4rem, 6vw, 4.2rem); }
.draft-h2 { font-size: clamp(1.7rem, 4vw, 2.6rem); }
.draft-lead { color: var(--muted); font-size: clamp(1.05rem, 2vw, 1.25rem); max-width: 42rem; }
.draft-badge {
  display: inline-block; padding: 0.35rem 0.9rem; border-radius: 999px;
  background: var(--surface); border: 1px solid color-mix(in srgb, var(--text) 12%, transparent);
  font-size: 0.8rem; letter-spacing: 0.05em; text-transform: uppercase; color: var(--muted);
}
.draft-btns { display: flex; gap: 0.9rem; flex-wrap: wrap; }
.draft-btn {
  display: inline-block; padding: 0.8rem 1.5rem; border-radius: 12px;
  font-weight: 600; transition: transform var(--dur-fast) var(--ease), box-shadow var(--dur-fast) var(--ease), background var(--dur-fast) var(--ease);
}
.draft-btn-primary { background: var(--accent); color: var(--on-accent); }
.draft-btn-ghost { background: transparent; border: 1px solid color-mix(in srgb, var(--text) 25%, transparent); color: var(--text); }
.draft-btn-sm { padding: 0.5rem 1rem; }
.draft-btn:hover { transform: translateY(-2px); }
.draft-card {
  background: var(--surface); border: 1px solid color-mix(in srgb, var(--text) 10%, transparent);
  border-radius: var(--radius); padding: 1.6rem;
  transition: transform var(--dur-fast) var(--ease), box-shadow var(--dur-fast) var(--ease), border-color var(--dur-fast) var(--ease);
}
.draft-card:hover { transform: translateY(-4px); box-shadow: 0 20px 50px -20px rgba(0,0,0,0.5); }
.draft-grid { display: grid; gap: 1.4rem; margin-top: 2.6rem; }
.draft-grid-3 { grid-template-columns: repeat(3, 1fr); }
.draft-grid-4 { grid-template-columns: repeat(4, 1fr); }
`
}

func cssBlocks() string {
	return `
.draft-nav {
  display: flex; align-items: center; justify-content: space-between;
  gap: 1rem; padding: 1.25rem var(--gutter); position: sticky; top: 0; z-index: 40;
  background: color-mix(in srgb, var(--bg) 85%, transparent);
  backdrop-filter: blur(12px); border-bottom: 1px solid color-mix(in srgb, var(--text) 8%, transparent);
}
.draft-nav-logo { font-weight: 800; font-size: 1.25rem; }
.draft-nav-links { display: flex; gap: 1.6rem; color: var(--muted); }
.draft-nav-links a:hover { color: var(--text); }
.draft-hero { text-align: center; max-width: 56rem; margin: 0 auto; display: flex; flex-direction: column; align-items: center; gap: 1.4rem; }
.draft-hero-img { border-radius: var(--radius); margin-top: 1rem; box-shadow: 0 40px 80px -30px rgba(0,0,0,0.6); }
.draft-trust { text-align: center; padding: 2.5rem var(--gutter); }
.draft-trust-title { color: var(--muted); font-size: 0.8rem; text-transform: uppercase; letter-spacing: 0.12em; }
.draft-trust-logos { display: flex; flex-wrap: wrap; justify-content: center; gap: 2.5rem; margin-top: 1.2rem; }
.draft-logo { font-weight: 800; font-size: 1.3rem; opacity: 0.55; }
.draft-feature-icon { font-size: 1.6rem; }
.draft-feature h3, .draft-tilt h3 { margin: 0.8rem 0 0.4rem; }
.draft-feature p, .draft-tilt p { color: var(--muted); font-size: 0.95rem; }
.draft-quote blockquote { font-size: 1.05rem; color: var(--text); }
.draft-quote figcaption { margin-top: 1rem; display: flex; flex-direction: column; }
.draft-quote figcaption span { color: var(--muted); font-size: 0.85rem; }
.draft-price { font-size: 2.4rem; font-weight: 800; margin: 0.6rem 0; }
.draft-feats { list-style: none; padding: 0; margin: 0 0 1.4rem; display: flex; flex-direction: column; gap: 0.5rem; color: var(--muted); }
.draft-feats li::before { content: "✓ "; color: var(--accent); font-weight: 700; }
.draft-faq { background: var(--surface); border: 1px solid color-mix(in srgb, var(--text) 10%, transparent); border-radius: var(--radius); padding: 1.2rem 1.4rem; margin-top: 1rem; }
.draft-faq summary { cursor: pointer; font-weight: 600; }
.draft-faq p { color: var(--muted); margin-top: 0.7rem; }
.draft-cta { text-align: center; display: flex; flex-direction: column; align-items: center; gap: 1.2rem; }
.draft-contact { max-width: 34rem; margin: 0 auto; display: flex; flex-direction: column; gap: 1.2rem; text-align: center; }
.draft-form { display: flex; flex-direction: column; gap: 0.9rem; margin-top: 0.6rem; }
.draft-form input, .draft-form textarea {
  padding: 0.85rem 1rem; border-radius: 12px; border: 1px solid color-mix(in srgb, var(--text) 15%, transparent);
  background: var(--surface); color: var(--text); font: inherit; resize: vertical;
}
.draft-form button { align-self: center; }
.draft-footer {
  display: flex; flex-wrap: wrap; justify-content: space-between; gap: 1.6rem; align-items: flex-start;
  padding: 3rem var(--gutter); border-top: 1px solid color-mix(in srgb, var(--text) 8%, transparent);
}
.draft-footer p { color: var(--muted); margin-top: 0.3rem; }
.draft-footer nav { display: flex; flex-direction: column; gap: 0.6rem; color: var(--muted); }
.draft-footnote { flex-basis: 100%; font-size: 0.85rem; }
.draft-text { max-width: 44rem; margin: 0 auto; display: flex; flex-direction: column; gap: 1rem; }
.draft-image-empty { border: 2px dashed color-mix(in srgb, var(--text) 20%, transparent); border-radius: var(--radius); padding: 3rem; text-align: center; color: var(--muted); }
.draft-image img { border-radius: var(--radius); width: 100%; }
.draft-image figcaption { color: var(--muted); text-align: center; font-size: 0.9rem; margin-top: 0.6rem; }
.draft-btn-row { text-align: center; }
.draft-divider { border: none; border-top: 1px solid color-mix(in srgb, var(--text) 10%, transparent); max-width: var(--maxw); margin: 0 auto; }
.draft-scene3d-canvas { border-radius: var(--radius); overflow: hidden; position: relative; background: radial-gradient(120% 120% at 50% 20%, color-mix(in srgb, var(--accent) 18%, transparent), transparent 70%); }
.draft-scene3d-canvas canvas { width: 100% !important; height: 100% !important; display: block; }
.draft-tilt { transform-style: preserve-3d; will-change: transform; }
.draft-parallax { position: relative; overflow: hidden; padding: 7rem var(--gutter); text-align: center; }
.draft-parallax-layer { position: absolute; inset: -20% 0; pointer-events: none; }
.draft-parallax-back { background: radial-gradient(60% 50% at 20% 30%, color-mix(in srgb, var(--accent) 30%, transparent), transparent 70%); }
.draft-parallax-mid { background: radial-gradient(50% 40% at 80% 70%, color-mix(in srgb, var(--accent) 20%, transparent), transparent 70%); }
.draft-parallax-front { position: relative; inset: auto; }
`
}

// cssPerBlock emits per-block style overrides as classes keyed by block id.
func cssPerBlock(blocks []*design.Block) string {
	var b strings.Builder
	for _, blk := range blocks {
		if blk.Style == nil && blk.Transform3D == nil {
			continue
		}
		b.WriteString(fmt.Sprintf(`[data-draft-id="%s"]{`, blk.ID))
		for k, v := range blk.Style {
			if v == "" {
				continue
			}
			b.WriteString(fmt.Sprintf("%s:%s;", k, v))
		}
		if t := blk.Transform3D; t != nil {
			if p := t.Perspective; p != "" {
				b.WriteString(fmt.Sprintf("perspective:%s;", p))
			}
			if c := t.CSS(); c != "" {
				b.WriteString(fmt.Sprintf("transform:%s;", c))
			}
			if o := t.TransformOrigin; o != "" {
				b.WriteString(fmt.Sprintf("transform-origin:%s;", o))
			}
		}
		b.WriteString("}\n")
	}
	return b.String()
}
