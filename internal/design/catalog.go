package design

import (
	"crypto/rand"
	"encoding/hex"
)

// newID returns a short random id with the given prefix.
func newID(prefix string) string {
	b := make([]byte, 5)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}

// NewID is the exported form used by the editor/server when creating ids.
func NewID(prefix string) string { return newID(prefix) }

// Catalog describes a block type for the editor palette and inspector.
type Catalog struct {
	Type    BlockType
	Label   string
	Group   string // layout | content | motion | three
	Fields  []Field
	Summary string
}

// Field describes an editable property in the inspector.
type Field struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Kind     string   `json:"kind"` // text | textarea | number | select | checkbox | color | image
	Options  []Option `json:"options,omitempty"`
	FieldKey string   `json:"-"`
}

// Option is a select option.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// BlockCatalog returns metadata for every block type.
func BlockCatalog() []Catalog {
	return []Catalog{
		{Type: BTNav, Label: "Navbar", Group: "layout", Summary: "Logo, links and a CTA"},
		{Type: BTHero, Label: "Hero", Group: "layout", Summary: "Headline, subtext and buttons"},
		{Type: BTTrust, Label: "Trust logos", Group: "layout", Summary: "A row of client logos"},
		{Type: BTFeatures, Label: "Features", Group: "layout", Summary: "Icon card grid"},
		{Type: BTTestimonials, Label: "Testimonials", Group: "layout", Summary: "Quote cards"},
		{Type: BTPricing, Label: "Pricing", Group: "layout", Summary: "Three pricing tiers"},
		{Type: BTFAQ, Label: "FAQ", Group: "layout", Summary: "Accordion questions"},
		{Type: BTCTA, Label: "CTA banner", Group: "layout", Summary: "Bold call to action"},
		{Type: BTContact, Label: "Contact", Group: "layout", Summary: "Contact section"},
		{Type: BTFooter, Label: "Footer", Group: "layout", Summary: "Footer links"},
		{Type: BTText, Label: "Text", Group: "content", Summary: "Free text section"},
		{Type: BTImage, Label: "Image", Group: "content", Summary: "Single image"},
		{Type: BTButton, Label: "Button", Group: "content", Summary: "Action button"},
		{Type: BTDivider, Label: "Divider", Group: "content", Summary: "A thin separator"},
		{Type: BTScene3D, Label: "3D scene", Group: "three", Summary: "Embed a GLB/GLTF model"},
		{Type: BTTilt3D, Label: "Tilt cards", Group: "three", Summary: "Mouse-follow 3D cards"},
		{Type: BTParallax, Label: "Parallax", Group: "motion", Summary: "Scroll-depth layers"},
	}
}

// FieldSet returns the editable fields for a block type (content-level).
func FieldSet(t BlockType) []Field {
	switch t {
	case BTNav:
		return []Field{
			{Key: "logo", Label: "Logo text", Kind: "text"},
			{Key: "cta", Label: "CTA label", Kind: "text"},
			{Key: "ctaHref", Label: "CTA link", Kind: "text"},
		}
	case BTHero:
		return []Field{
			{Key: "badge", Label: "Badge", Kind: "text"},
			{Key: "title", Label: "Headline", Kind: "textarea"},
			{Key: "subtitle", Label: "Subtitle", Kind: "textarea"},
			{Key: "primary", Label: "Primary button", Kind: "text"},
			{Key: "secondary", Label: "Secondary button", Kind: "text"},
			{Key: "image", Label: "Image (URL or upload)", Kind: "image"},
		}
	case BTTrust:
		return []Field{
			{Key: "title", Label: "Title", Kind: "text"},
		}
	case BTFeatures:
		return []Field{
			{Key: "title", Label: "Title", Kind: "text"},
			{Key: "subtitle", Label: "Subtitle", Kind: "textarea"},
		}
	case BTTestimonials:
		return []Field{
			{Key: "title", Label: "Title", Kind: "text"},
		}
	case BTPricing:
		return []Field{
			{Key: "title", Label: "Title", Kind: "text"},
		}
	case BTFAQ:
		return []Field{
			{Key: "title", Label: "Title", Kind: "text"},
		}
	case BTCTA:
		return []Field{
			{Key: "title", Label: "Title", Kind: "textarea"},
			{Key: "subtitle", Label: "Subtitle", Kind: "textarea"},
			{Key: "primary", Label: "Primary button", Kind: "text"},
			{Key: "secondary", Label: "Secondary button", Kind: "text"},
		}
	case BTContact:
		return []Field{
			{Key: "title", Label: "Title", Kind: "text"},
			{Key: "subtitle", Label: "Subtitle", Kind: "textarea"},
			{Key: "email", Label: "Contact email", Kind: "text"},
			{Key: "button", Label: "Submit label", Kind: "text"},
		}
	case BTFooter:
		return []Field{
			{Key: "brand", Label: "Brand", Kind: "text"},
			{Key: "tagline", Label: "Tagline", Kind: "text"},
			{Key: "copyright", Label: "Copyright", Kind: "text"},
		}
	case BTText:
		return []Field{
			{Key: "heading", Label: "Heading", Kind: "text"},
			{Key: "body", Label: "Body", Kind: "textarea"},
		}
	case BTImage:
		return []Field{
			{Key: "src", Label: "Image (URL or upload)", Kind: "image"},
			{Key: "alt", Label: "Alt text", Kind: "text"},
			{Key: "caption", Label: "Caption", Kind: "text"},
		}
	case BTButton:
		return []Field{
			{Key: "label", Label: "Label", Kind: "text"},
			{Key: "href", Label: "Link", Kind: "text"},
		}
	case BTScene3D:
		return []Field{
			{Key: "title", Label: "Title", Kind: "text"},
			{Key: "subtitle", Label: "Subtitle", Kind: "text"},
			{Key: "model", Label: "Model (.glb/.gltf)", Kind: "image"},
			{Key: "light", Label: "Lighting", Kind: "select", Options: []Option{
				{Value: "studio", Label: "Studio"}, {Value: "soft", Label: "Soft"}, {Value: "neon", Label: "Neon"},
			}},
			{Key: "rotationSpeed", Label: "Auto-rotate speed", Kind: "number"},
			{Key: "autoRotate", Label: "Auto-rotate", Kind: "checkbox"},
			{Key: "showControls", Label: "Orbit controls", Kind: "checkbox"},
		}
	case BTTilt3D:
		return []Field{
			{Key: "title", Label: "Title", Kind: "text"},
			{Key: "subtitle", Label: "Subtitle", Kind: "textarea"},
		}
	case BTParallax:
		return []Field{
			{Key: "title", Label: "Title", Kind: "text"},
			{Key: "subtitle", Label: "Subtitle", Kind: "textarea"},
			{Key: "speed", Label: "Scroll speed", Kind: "number"},
		}
	}
	return nil
}
