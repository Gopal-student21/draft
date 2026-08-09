package design

// StarterProject returns a polished landing page that shows off blocks,
// motion and 3D — the template every new project begins with.
func StarterProject() *Project {
	p := NewProject("untitled")
	p.Tokens = DefaultTokens()
	p.Pages = []*Page{StarterPage()}
	return p
}

// StarterPage builds the sample landing page.
func StarterPage() *Page {
	pg := NewPage("home")

	nav := NewBlock(BTNav)
	nav.Content["logo"] = "Acme"

	hero := NewBlock(BTHero)
	hero.Content["badge"] = "New · draft powered"
	hero.Content["title"] = "Ship a landing page without writing HTML"
	hero.Content["subtitle"] = "Design with blocks, animate every section, drop in 3D scenes — then export clean HTML/CSS in one click."
	hero.Content["primary"] = "Start designing"
	hero.Content["secondary"] = "View template"
	hero.Animation = &Animation{Kind: AKEntrance, Preset: "fade-up", Duration: 0.8}

	trust := NewBlock(BTTrust)
	trust.Content["title"] = "Trusted by teams that ship fast"

	features := NewBlock(BTFeatures)
	features.Animation = &Animation{Kind: AKEntrance, Preset: "stagger-fade-up", Stagger: 0.12}

	scene := NewBlock(BTScene3D)
	scene.Content["title"] = "Place a real 3D model on the page"
	scene.Content["subtitle"] = "Import a GLB/GLTF, choose a lighting preset and let visitors orbit it."
	scene.Content["model"] = ""
	scene.Animation = &Animation{Kind: AKEntrance, Preset: "fade-up", Duration: 0.7}

	tilt := NewBlock(BTTilt3D)
	tilt.Animation = &Animation{Kind: AKEntrance, Preset: "stagger-fade-up", Stagger: 0.12}

	pricing := NewBlock(BTPricing)
	pricing.Animation = &Animation{Kind: AKEntrance, Preset: "fade-up", Duration: 0.7}

	cta := NewBlock(BTCTA)
	cta.Content["title"] = "Ready to design your next page?"
	cta.Content["subtitle"] = "It takes about two minutes to go from blank canvas to exported HTML."

	footer := NewBlock(BTFooter)
	footer.Content["brand"] = "Acme"
	footer.Content["tagline"] = "Design once, ship everywhere."

	pg.Blocks = []*Block{nav, hero, trust, features, scene, tilt, pricing, cta, footer}
	return pg
}
