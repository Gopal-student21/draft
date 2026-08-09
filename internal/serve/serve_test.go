package serve

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gopal-student21/draft/internal/design"
	"github.com/gopal-student21/draft/internal/store"
)

func newTestServer(t *testing.T) (*Server, *store.Store) {
	t.Helper()
	st := store.New(t.TempDir())
	s, err := New(st, 0)
	if err != nil {
		t.Fatal(err)
	}
	return s, st
}

func do(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var rd *bytes.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		rd = bytes.NewReader(data)
	} else {
		rd = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rd)
	req.Host = "localhost:3000"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestProjectsAPI(t *testing.T) {
	s, _ := newTestServer(t)
	h := s.Handler()

	w := do(t, h, "GET", "/api/projects", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"projects"`) {
		t.Fatalf("list projects: %d %s", w.Code, w.Body.String())
	}

	w = do(t, h, "POST", "/api/projects", map[string]string{"name": "landing"})
	if w.Code != 201 {
		t.Fatalf("create project: %d %s", w.Code, w.Body.String())
	}

	w = do(t, h, "GET", "/api/projects/landing", nil)
	if w.Code != 200 {
		t.Fatalf("get project: %d", w.Code)
	}
	var p design.Project
	if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Pages) == 0 || len(p.Pages[0].Blocks) == 0 {
		t.Fatal("starter project should have pages and blocks")
	}

	w = do(t, h, "DELETE", "/api/projects/landing", nil)
	if w.Code != 200 {
		t.Fatalf("delete project: %d", w.Code)
	}
	w = do(t, h, "GET", "/api/projects/landing", nil)
	if w.Code != 404 {
		t.Fatalf("deleted project should 404, got %d", w.Code)
	}
}

func TestPreviewRendersPage(t *testing.T) {
	s, _ := newTestServer(t)
	_, _ = s.st.Create("demo")

	// apply starter content
	starter := design.StarterProject()
	starter.Name = "demo"
	_ = s.st.Save(starter)

	h := s.Handler()
	w := do(t, h, "GET", "/api/preview/demo/index.html?page="+starter.Pages[0].ID, nil)
	if w.Code != 200 {
		t.Fatalf("preview: %d %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, "<body>") {
		t.Fatal("preview should render a document")
	}
	if !strings.Contains(body, "draft-h1") {
		t.Fatal("preview should include hero block")
	}
	if !strings.Contains(body, "style.css") {
		t.Fatal("preview should link stylesheet")
	}

	w = do(t, h, "GET", "/api/preview/demo/style.css", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), ":root") {
		t.Fatalf("preview css: %d", w.Code)
	}
}

func TestPreviewAssetAndVendor(t *testing.T) {
	s, _ := newTestServer(t)
	_, _ = s.st.Create("demo")
	p, _ := s.st.Get("demo")
	path, err := s.st.SaveAsset("demo", "logo.png", strings.NewReader("IMGDATA"))
	if err != nil {
		t.Fatal(err)
	}
	p.Pages[0].Blocks = append(p.Pages[0].Blocks, design.NewBlock(design.BTImage))
	p.Pages[0].Blocks[0].Content["src"] = path
	_ = s.st.Save(p)

	h := s.Handler()
	w := do(t, h, "GET", "/api/preview/demo/assets/logo.png", nil)
	if w.Code != 200 || w.Body.String() != "IMGDATA" {
		t.Fatalf("asset: %d", w.Code)
	}
	w = do(t, h, "GET", "/api/preview/demo/three.min.js", nil)
	if w.Code != 200 || len(w.Body.Bytes()) < 1000 {
		t.Fatalf("vendor three.min.js: %d", w.Code)
	}
}

func TestCatalogEndpoint(t *testing.T) {
	s, _ := newTestServer(t)
	w := do(t, s.Handler(), "GET", "/api/catalog", nil)
	if w.Code != 200 {
		t.Fatalf("catalog: %d", w.Code)
	}
	var out struct {
		Blocks  []design.Catalog    `json:"blocks"`
		Presets map[string][]string `json:"presets"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Blocks) < 15 {
		t.Fatalf("expected a rich block catalog, got %d", len(out.Blocks))
	}
	if len(out.Presets["entrance"]) == 0 {
		t.Fatal("entrance presets missing")
	}
}

func TestSaveProjectRoundTrip(t *testing.T) {
	s, _ := newTestServer(t)
	_, _ = s.st.Create("x")
	p, _ := s.st.Get("x")
	p.Pages[0].Blocks = append(p.Pages[0].Blocks, design.NewBlock(design.BTScene3D))
	p.Pages[0].Blocks[0].Content["model"] = "assets/shoe.glb"
	w := do(t, s.Handler(), "PUT", "/api/projects/x", p)
	if w.Code != 200 {
		t.Fatalf("save: %d %s", w.Code, w.Body.String())
	}
	got, _ := s.st.Get("x")
	if got.Pages[0].Blocks[0].S("model") != "assets/shoe.glb" {
		t.Fatal("round-trip failed")
	}
}

func TestEditorUIServed(t *testing.T) {
	s, _ := newTestServer(t)
	h := s.Handler()
	for _, path := range []string{"/", "/app.js", "/app.css"} {
		w := do(t, h, "GET", path, nil)
		if w.Code != 200 {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
}
