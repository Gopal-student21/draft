package render

import (
	"strings"
	"testing"

	"github.com/gopal-student21/draft/internal/design"
)

func pageWith(types ...design.BlockType) *design.Page {
	pg := design.NewPage("home")
	for _, t := range types {
		pg.Blocks = append(pg.Blocks, design.NewBlock(t))
	}
	return pg
}

func TestRenderHeroHTML(t *testing.T) {
	p := design.NewProject("x")
	res := RenderProject(p, pageWith(design.BTHero), RenderOpts{})
	if !strings.Contains(res.HTML, `<h1 class="draft-h1">`) {
		t.Fatal("hero should render an h1")
	}
	if !strings.Contains(res.CSS, ":root") {
		t.Fatal("css should include token variables")
	}
	if !strings.Contains(res.CSS, "--accent: #6366f1") {
		t.Fatal("css should include accent token")
	}
	if !strings.Contains(res.HTML, "<script src=\"script.js\"></script>") {
		t.Fatal("page should load script.js")
	}
}

func TestRenderNavFullBleed(t *testing.T) {
	p := design.NewProject("x")
	res := RenderProject(p, pageWith(design.BTNav, design.BTFooter), RenderOpts{})
	if strings.Contains(res.HTML, `<section class="draft-block" data-draft-id="blk_`) && !strings.Contains(res.HTML, "draft-nav") {
		t.Fatal("nav should not be wrapped in a padded section")
	}
	if !strings.Contains(res.HTML, "draft-nav-logo") {
		t.Fatal("nav logo missing")
	}
	if !strings.Contains(res.HTML, "draft-footer") {
		t.Fatal("footer missing")
	}
}

func TestRenderAllBlockTypes(t *testing.T) {
	p := design.NewProject("x")
	all := []design.BlockType{
		design.BTNav, design.BTHero, design.BTTrust, design.BTFeatures,
		design.BTTestimonials, design.BTPricing, design.BTFAQ, design.BTCTA,
		design.BTContact, design.BTFooter, design.BTText, design.BTImage,
		design.BTButton, design.BTDivider, design.BTScene3D, design.BTTilt3D,
		design.BTParallax,
	}
	res := RenderProject(p, pageWith(all...), RenderOpts{})
	if !res.NeedsThree {
		t.Fatal("scene3d block should flag three.js as needed")
	}
	if !strings.Contains(res.HTML, "three.min.js") {
		t.Fatal("three.js script should be included")
	}
	if !strings.Contains(res.HTML, "draft-scene3d-canvas") {
		t.Fatal("3D scene canvas missing")
	}
	if !strings.Contains(res.HTML, "draft-tilt") {
		t.Fatal("tilt cards missing")
	}
	if !strings.Contains(res.HTML, "draft-parallax") {
		t.Fatal("parallax missing")
	}
}

func TestEntranceAnimationHooks(t *testing.T) {
	p := design.NewProject("x")
	pg := pageWith(design.BTFeatures)
	pg.Blocks[0].Animation = &design.Animation{Kind: design.AKEntrance, Preset: "fade-up", Duration: 0.6, Delay: 0.2}
	res := RenderProject(p, pg, RenderOpts{})
	if !strings.Contains(res.HTML, `class="draft-block draft-enter"`) {
		t.Fatal("entrance animation should add draft-enter class")
	}
	if !strings.Contains(res.HTML, `data-e-preset="fade-up"`) {
		t.Fatal("entrance preset attribute missing")
	}
	if !strings.Contains(res.HTML, "--e-dur:0.6s") {
		t.Fatal("duration var missing")
	}
}

func TestStaggerEntrance(t *testing.T) {
	p := design.NewProject("x")
	pg := pageWith(design.BTFeatures)
	pg.Blocks[0].Animation = &design.Animation{Kind: design.AKEntrance, Preset: "stagger-fade-up", Stagger: 0.15}
	res := RenderProject(p, pg, RenderOpts{})
	if !strings.Contains(res.HTML, "draft-enter-stagger") {
		t.Fatal("stagger should mark container")
	}
	if !strings.Contains(res.HTML, `data-e-stagger="0.15"`) {
		t.Fatal("stagger delay missing")
	}
	if strings.Contains(res.HTML, "draft-enter\"") {
		t.Fatal("stagger container must not self-hide")
	}
}

func TestStaticMode(t *testing.T) {
	p := design.NewProject("x")
	pg := pageWith(design.BTHero)
	pg.Blocks[0].Animation = &design.Animation{Kind: design.AKEntrance, Preset: "fade-up"}
	res := RenderProject(p, pg, RenderOpts{Static: true})
	if !strings.Contains(res.HTML, `class="draft-static"`) {
		t.Fatal("static mode should mark the document")
	}
	if strings.Contains(res.HTML, "draft-enter") {
		t.Fatal("static mode should skip entrance animation")
	}
}

func TestLoopAndHover(t *testing.T) {
	p := design.NewProject("x")
	pg := pageWith(design.BTCTA, design.BTFeatures)
	pg.Blocks[0].Animation = &design.Animation{Kind: design.AKLoop, Preset: "pulse"}
	pg.Blocks[1].Animation = &design.Animation{Kind: design.AKHover, Preset: "lift"}
	res := RenderProject(p, pg, RenderOpts{})
	if !strings.Contains(res.HTML, `data-l-preset="pulse"`) {
		t.Fatal("loop preset missing")
	}
	if !strings.Contains(res.HTML, `data-h-preset="lift"`) {
		t.Fatal("hover preset missing")
	}
	if !strings.Contains(res.CSS, "@keyframes d-pulse") {
		t.Fatal("loop keyframes missing")
	}
}

func TestScrubParallax(t *testing.T) {
	p := design.NewProject("x")
	pg := pageWith(design.BTParallax)
	pg.Blocks[0].Content["speed"] = 0.5
	res := RenderProject(p, pg, RenderOpts{})
	if !strings.Contains(res.HTML, `data-scrub`) {
		t.Fatal("parallax should get scroll scrub attribute")
	}
	if !strings.Contains(res.JS, "scroll") {
		t.Fatal("scrub handler should be emitted")
	}
}

func TestTransform3DInline(t *testing.T) {
	p := design.NewProject("x")
	pg := pageWith(design.BTText)
	pg.Blocks[0].Transform3D = &design.Transform3D{RotateY: 25, Scale: 1}
	res := RenderProject(p, pg, RenderOpts{})
	if !strings.Contains(res.CSS, "rotateY(25deg)") {
		t.Fatal("transform3d should emit CSS transform")
	}
}

func TestAssetPathsPassThrough(t *testing.T) {
	p := design.NewProject("x")
	pg := pageWith(design.BTImage, design.BTScene3D)
	pg.Blocks[0].Content["src"] = "assets/logo.png"
	pg.Blocks[1].Content["model"] = "assets/shoe.glb"
	res := RenderProject(p, pg, RenderOpts{})
	if !strings.Contains(res.HTML, "assets/logo.png") {
		t.Fatal("image asset path should pass through")
	}
	if !strings.Contains(res.HTML, `data-model="assets/shoe.glb"`) {
		t.Fatal("model path should pass through")
	}
}

func TestVendorFilesPresent(t *testing.T) {
	vendored := VendorFiles()
	for _, want := range []string{"three.min.js", "OrbitControls.js", "GLTFLoader.js"} {
		found := false
		for _, v := range vendored {
			if v == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("vendor file %s missing", want)
		}
		data, err := Vendor(want)
		if err != nil || len(data) == 0 {
			t.Fatalf("vendor %s unreadable", want)
		}
	}
}

func TestHTMLEscaping(t *testing.T) {
	p := design.NewProject("x")
	pg := pageWith(design.BTHero)
	pg.Blocks[0].Content["title"] = `<script>alert(1)</script>`
	res := RenderProject(p, pg, RenderOpts{})
	if strings.Contains(res.HTML, "<script>alert(1)") {
		t.Fatal("block content must be escaped")
	}
	if !strings.Contains(res.HTML, "&lt;script&gt;") {
		t.Fatal("escaped content missing")
	}
}
