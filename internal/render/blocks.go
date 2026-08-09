package render

import (
	"fmt"
	"html"
	"strings"

	"github.com/gopal-student21/draft/internal/design"
)

// blockRenderer renders a block's inner HTML (not the section wrapper).
type blockRenderer func(b *design.Block) string

// blockRenderers maps every known block type to its renderer.
var blockRenderers = map[design.BlockType]blockRenderer{
	design.BTNav:          renderNav,
	design.BTHero:         renderHero,
	design.BTTrust:        renderTrust,
	design.BTFeatures:     renderFeatures,
	design.BTTestimonials: renderTestimonials,
	design.BTPricing:      renderPricing,
	design.BTFAQ:          renderFAQ,
	design.BTCTA:          renderCTA,
	design.BTContact:      renderContact,
	design.BTFooter:       renderFooter,
	design.BTText:         renderText,
	design.BTImage:        renderImage,
	design.BTButton:       renderButton,
	design.BTDivider:      renderDivider,
	design.BTScene3D:      renderScene3D,
	design.BTTilt3D:       renderTilt3D,
	design.BTParallax:     renderParallax,
}

func esc(s string) string { return html.EscapeString(s) }

func renderNav(b *design.Block) string {
	var links strings.Builder
	for _, l := range b.Strings("links") {
		links.WriteString(fmt.Sprintf(`<a href="#%s">%s</a>`, esc(slug(l)), esc(l)))
	}
	cta := b.S("cta")
	ctaHref := b.S("ctaHref")
	if ctaHref == "" {
		ctaHref = "#"
	}
	ctaHTML := ""
	if cta != "" {
		ctaHTML = fmt.Sprintf(`<a class="draft-btn draft-btn-sm" href="%s">%s</a>`, esc(ctaHref), esc(cta))
	}
	return fmt.Sprintf(`<header class="draft-nav">
  <a class="draft-nav-logo" href="#">%s</a>
  <nav class="draft-nav-links">%s</nav>
  %s
</header>`, esc(b.S("logo")), links.String(), ctaHTML)
}

func renderHero(b *design.Block) string {
	var out strings.Builder
	out.WriteString(`<div class="draft-hero">`)
	if badge := b.S("badge"); badge != "" {
		out.WriteString(fmt.Sprintf(`<span class="draft-badge">%s</span>`, esc(badge)))
	}
	out.WriteString(fmt.Sprintf(`<h1 class="draft-h1">%s</h1>`, esc(b.S("title"))))
	if sub := b.S("subtitle"); sub != "" {
		out.WriteString(fmt.Sprintf(`<p class="draft-lead">%s</p>`, esc(sub)))
	}
	btns := heroButtons(b)
	out.WriteString(`<div class="draft-btns">` + btns + `</div>`)
	if img := b.S("image"); img != "" {
		out.WriteString(fmt.Sprintf(`<img class="draft-hero-img" src="%s" alt="Hero">`, esc(img)))
	}
	out.WriteString(`</div>`)
	return out.String()
}

func heroButtons(b *design.Block) string {
	var out strings.Builder
	if p := b.S("primary"); p != "" {
		out.WriteString(fmt.Sprintf(`<a class="draft-btn draft-btn-primary" href="#">%s</a>`, esc(p)))
	}
	if s := b.S("secondary"); s != "" {
		out.WriteString(fmt.Sprintf(`<a class="draft-btn draft-btn-ghost" href="#">%s</a>`, esc(s)))
	}
	return out.String()
}

func renderTrust(b *design.Block) string {
	var logos strings.Builder
	for _, l := range b.Strings("logos") {
		logos.WriteString(fmt.Sprintf(`<span class="draft-logo">%s</span>`, esc(l)))
	}
	return fmt.Sprintf(`<div class="draft-trust">
  <p class="draft-trust-title">%s</p>
  <div class="draft-trust-logos">%s</div>
</div>`, esc(b.S("title")), logos.String())
}

func renderFeatures(b *design.Block) string {
	var cards strings.Builder
	for _, it := range b.MapItems("items") {
		cards.WriteString(fmt.Sprintf(`<div class="draft-card draft-feature">
  <span class="draft-feature-icon">%s</span>
  <h3>%s</h3>
  <p>%s</p>
</div>`, esc(design.ItemS(it, "icon")), esc(design.ItemS(it, "title")), esc(design.ItemS(it, "body"))))
	}
	return fmt.Sprintf(`<div class="draft-features">
  <h2 class="draft-h2">%s</h2>
  <p class="draft-lead">%s</p>
  <div class="draft-grid">%s</div>
</div>`, esc(b.S("title")), esc(b.S("subtitle")), cards.String())
}

func renderTestimonials(b *design.Block) string {
	var cards strings.Builder
	for _, it := range b.MapItems("items") {
		cards.WriteString(fmt.Sprintf(`<figure class="draft-card draft-quote">
  <blockquote>%s</blockquote>
  <figcaption><strong>%s</strong><span>%s</span></figcaption>
</figure>`, esc(design.ItemS(it, "quote")), esc(design.ItemS(it, "name")), esc(design.ItemS(it, "role"))))
	}
	return fmt.Sprintf(`<div class="draft-testimonials">
  <h2 class="draft-h2">%s</h2>
  <div class="draft-grid draft-grid-3">%s</div>
</div>`, esc(b.S("title")), cards.String())
}

func renderPricing(b *design.Block) string {
	var tiers strings.Builder
	for _, it := range b.MapItems("items") {
		var feats strings.Builder
		for _, f := range design.ItemL(it, "features") {
			if s, ok := f.(string); ok {
				feats.WriteString(fmt.Sprintf(`<li>%s</li>`, esc(s)))
			}
		}
		tiers.WriteString(fmt.Sprintf(`<div class="draft-card draft-tier">
  <h3>%s</h3>
  <div class="draft-price">%s</div>
  <ul class="draft-feats">%s</ul>
  <a class="draft-btn draft-btn-primary" href="#">%s</a>
</div>`, esc(design.ItemS(it, "name")), esc(design.ItemS(it, "price")), feats.String(), esc(design.ItemS(it, "cta"))))
	}
	return fmt.Sprintf(`<div class="draft-pricing">
  <h2 class="draft-h2">%s</h2>
  <div class="draft-grid draft-grid-3">%s</div>
</div>`, esc(b.S("title")), tiers.String())
}

func renderFAQ(b *design.Block) string {
	var items strings.Builder
	for i, it := range b.MapItems("items") {
		items.WriteString(fmt.Sprintf(`<details class="draft-faq" %s>
  <summary>%s</summary>
  <p>%s</p>
</details>`, cond(i == 0, "open", ""), esc(design.ItemS(it, "q")), esc(design.ItemS(it, "a"))))
	}
	return fmt.Sprintf(`<div class="draft-faqs">
  <h2 class="draft-h2">%s</h2>
  %s
</div>`, esc(b.S("title")), items.String())
}

func renderCTA(b *design.Block) string {
	return fmt.Sprintf(`<div class="draft-cta">
  <h2 class="draft-h2">%s</h2>
  <p class="draft-lead">%s</p>
  <div class="draft-btns">
    <a class="draft-btn draft-btn-primary" href="#">%s</a>
    <a class="draft-btn draft-btn-ghost" href="#">%s</a>
  </div>
</div>`, esc(b.S("title")), esc(b.S("subtitle")), esc(b.S("primary")), esc(b.S("secondary")))
}

func renderContact(b *design.Block) string {
	return fmt.Sprintf(`<div class="draft-contact">
  <h2 class="draft-h2">%s</h2>
  <p class="draft-lead">%s</p>
  <form class="draft-form" action="mailto:%s" method="post" enctype="text/plain">
    <input type="email" name="email" placeholder="Your email" required>
    <textarea name="message" rows="4" placeholder="Your message" required></textarea>
    <button class="draft-btn draft-btn-primary" type="submit">%s</button>
  </form>
</div>`, esc(b.S("title")), esc(b.S("subtitle")), esc(b.S("email")), esc(b.S("button")))
}

func renderFooter(b *design.Block) string {
	var links strings.Builder
	for _, l := range b.Strings("links") {
		links.WriteString(fmt.Sprintf(`<a href="#%s">%s</a>`, esc(slug(l)), esc(l)))
	}
	return fmt.Sprintf(`<footer class="draft-footer">
  <div>
    <strong>%s</strong>
    <p>%s</p>
  </div>
  <nav>%s</nav>
  <p class="draft-footnote">%s</p>
</footer>`, esc(b.S("brand")), esc(b.S("tagline")), links.String(), esc(b.S("copyright")))
}

func renderText(b *design.Block) string {
	return fmt.Sprintf(`<div class="draft-text">
  <h2 class="draft-h2">%s</h2>
  <p class="draft-lead">%s</p>
</div>`, esc(b.S("heading")), esc(b.S("body")))
}

func renderImage(b *design.Block) string {
	src := b.S("src")
	if src == "" {
		return `<div class="draft-image draft-image-empty"><p>Drop an image</p></div>`
	}
	caption := ""
	if c := b.S("caption"); c != "" {
		caption = fmt.Sprintf(`<figcaption>%s</figcaption>`, esc(c))
	}
	return fmt.Sprintf(`<figure class="draft-image">
  <img src="%s" alt="%s">%s
</figure>`, esc(src), esc(b.S("alt")), caption)
}

func renderButton(b *design.Block) string {
	return fmt.Sprintf(`<div class="draft-btn-row">
  <a class="draft-btn draft-btn-primary" href="%s">%s</a>
</div>`, esc(b.S("href")), esc(b.S("label")))
}

func renderDivider(b *design.Block) string {
	return `<hr class="draft-divider">`
}

// renderScene3D emits the mounting element for a three.js scene. The actual
// model load runs from the exported script (see three.go).
func renderScene3D(b *design.Block) string {
	height := b.S("height")
	if height == "" {
		height = "420"
	}
	var out strings.Builder
	out.WriteString(`<div class="draft-scene3d">`)
	if t := b.S("title"); t != "" {
		out.WriteString(fmt.Sprintf(`<h2 class="draft-h2">%s</h2>`, esc(t)))
	}
	if s := b.S("subtitle"); s != "" {
		out.WriteString(fmt.Sprintf(`<p class="draft-lead">%s</p>`, esc(s)))
	}
	out.WriteString(fmt.Sprintf(`<div class="draft-scene3d-canvas" style="height:%s"
  data-model="%s" data-rotate="%v" data-speed="%s" data-light="%s" data-controls="%v"
  data-block="%s"></div>`,
		esc(height), esc(b.S("model")), b.B("autoRotate"), fnum(b.F("rotationSpeed")),
		esc(b.S("light")), b.B("showControls"), esc(b.ID)))
	out.WriteString(`</div>`)
	return out.String()
}

func renderTilt3D(b *design.Block) string {
	var cards strings.Builder
	for _, it := range b.MapItems("items") {
		cards.WriteString(fmt.Sprintf(`<div class="draft-card draft-tilt">
  <h3>%s</h3>
  <p>%s</p>
</div>`, esc(design.ItemS(it, "title")), esc(design.ItemS(it, "body"))))
	}
	return fmt.Sprintf(`<div class="draft-tilt3d">
  <h2 class="draft-h2">%s</h2>
  <p class="draft-lead">%s</p>
  <div class="draft-grid draft-grid-3">%s</div>
</div>`, esc(b.S("title")), esc(b.S("subtitle")), cards.String())
}

func renderParallax(b *design.Block) string {
	speed := b.F("speed")
	if speed == 0 {
		speed = 0.25
	}
	return fmt.Sprintf(`<div class="draft-parallax" data-speed="%s">
  <div class="draft-parallax-layer draft-parallax-back"></div>
  <div class="draft-parallax-layer draft-parallax-mid"></div>
  <div class="draft-parallax-layer draft-parallax-front">
    <h2 class="draft-h2">%s</h2>
    <p class="draft-lead">%s</p>
  </div>
</div>`, fnum(speed), esc(b.S("title")), esc(b.S("subtitle")))
}

// helpers ----------------------------------------------------------------

func slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
			b.WriteRune(r)
		case r == ' ', r == '_':
			b.WriteByte('-')
		}
	}
	return b.String()
}

func cond(ok bool, a, b string) string {
	if ok {
		return a
	}
	return b
}

func fnum(f float64) string {
	if f == float64(int(f)) {
		return fmt.Sprintf("%d", int(f))
	}
	return fmt.Sprintf("%g", f)
}
