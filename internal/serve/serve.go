// Package serve runs the local draft editor: an embedded three-pane web app
// backed by a REST API that mutates projects, renders live previews and
// streams html/png/pdf/mp4/gif exports.
package serve

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/gopal-student21/draft/internal/capture"
	"github.com/gopal-student21/draft/internal/design"
	"github.com/gopal-student21/draft/internal/render"
	"github.com/gopal-student21/draft/internal/store"
)

//go:embed ui/*
var uiFS embed.FS

// Server is the local editor server.
type Server struct {
	st   *store.Store
	port int
	mux  *http.ServeMux
}

// New builds a Server over a store.
func New(st *store.Store, port int) (*Server, error) {
	s := &Server{st: st, port: port, mux: http.NewServeMux()}
	s.routes()
	return s, nil
}

// Run blocks serving the editor until interrupted.
func (s *Server) Run() error {
	addr := fmt.Sprintf(":%d", s.port)
	return http.ListenAndServe(addr, s.mux)
}

// Handler returns the root HTTP handler (for tests).
func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) routes() {
	m := s.mux
	sub, _ := fs.Sub(uiFS, "ui")
	m.Handle("/", http.FileServer(http.FS(sub)))

	m.HandleFunc("/api/projects", s.handleProjects)
	m.HandleFunc("/api/projects/", s.handleProject)
	m.HandleFunc("/api/preview/", s.handlePreview)
	m.HandleFunc("/api/export/", s.handleExport)
	m.HandleFunc("/api/catalog", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"blocks": design.BlockCatalog(), "presets": design.MotionPresets()})
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) handleProjects(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		names, err := s.st.List()
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		projects := make([]map[string]any, 0, len(names))
		for _, n := range names {
			projects = append(projects, map[string]any{"name": n})
		}
		writeJSON(w, 200, map[string]any{"projects": projects})
	case http.MethodPost:
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, 400, "bad request: "+err.Error())
			return
		}
		p, err := s.st.Create(req.Name)
		if err != nil {
			if strings.Contains(err.Error(), "already exists") {
				writeJSON(w, 409, map[string]any{"name": store.Safe(req.Name), "error": err.Error()})
				return
			}
			writeErr(w, 400, err.Error())
			return
		}
		starter := design.StarterProject()
		starter.Name = p.Name
		if err := s.st.Save(starter); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 201, map[string]any{"name": starter.Name})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleProject(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/api/projects/")
	if name == "" {
		writeErr(w, 400, "missing project name")
		return
	}
	if strings.Contains(name, "/") {
		// asset upload/download under /api/projects/{name}/assets/...
		s.handleAsset(name, w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		p, err := s.st.Get(name)
		if err != nil {
			writeErr(w, 404, "project not found")
			return
		}
		writeJSON(w, 200, p)
	case http.MethodPut:
		var p design.Project
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeErr(w, 400, "bad request: "+err.Error())
			return
		}
		p.Name = name
		if err := s.st.Save(&p); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	case http.MethodDelete:
		if err := s.st.Remove(name); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleAsset(projectWithPath string, w http.ResponseWriter, r *http.Request) {
	parts := strings.SplitN(projectWithPath, "/", 3)
	if len(parts) < 2 || parts[1] != "assets" {
		writeErr(w, 404, "not found")
		return
	}
	project := parts[0]
	switch r.Method {
	case http.MethodPost:
		file, header, err := r.FormFile("file")
		if err != nil {
			writeErr(w, 400, "upload field 'file' required")
			return
		}
		defer file.Close()
		path, err := s.st.SaveAsset(project, header.Filename, file)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"path": path})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handlePreview serves a rendered page (and its assets) under /api/preview/{name}/...
func (s *Server) handlePreview(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/preview/")
	parts := strings.SplitN(rest, "/", 3)
	if len(parts) < 2 {
		writeErr(w, 400, "preview path missing")
		return
	}
	project, file := parts[0], parts[1]

	// asset: /api/preview/{name}/assets/foo.glb
	if file == "assets" {
		s.serveProjectAsset(w, project, rest[len(project)+1:])
		return
	}
	// static vendor file
	if data, err := render.Vendor(file); err == nil {
		w.Header().Set("Content-Type", mimeFor(file))
		_, _ = w.Write(data)
		return
	}

	p, err := s.st.Get(project)
	if err != nil {
		writeErr(w, 404, "project not found")
		return
	}
	page := p.Page(r.URL.Query().Get("page"))
	if page == nil {
		writeErr(w, 404, "page not found")
		return
	}
	static := r.URL.Query().Get("static") == "1"
	res := render.RenderProject(p, page, render.RenderOpts{Static: static})
	switch file {
	case "index.html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, res.HTML)
	case "style.css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = io.WriteString(w, res.CSS)
	case "script.js":
		w.Header().Set("Content-Type", "application/javascript")
		_, _ = io.WriteString(w, res.JS)
	default:
		writeErr(w, 404, "not found")
	}
}

func (s *Server) serveProjectAsset(w http.ResponseWriter, project, publicPath string) {
	publicPath = strings.TrimPrefix(publicPath, "/")
	rc, err := s.st.AssetReader(project, publicPath)
	if err != nil {
		writeErr(w, 404, "asset not found")
		return
	}
	defer rc.Close()
	w.Header().Set("Content-Type", mimeFor(publicPath))
	_, _ = io.Copy(w, rc)
}

// handleExport streams html/png/pdf/mp4/gif for a project page.
func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/export/")
	parts := strings.SplitN(rest, "/", 3)
	if len(parts) < 2 {
		writeErr(w, 400, "export path missing")
		return
	}
	project, format := parts[0], parts[1]
	p, err := s.st.Get(project)
	if err != nil {
		writeErr(w, 404, "project not found")
		return
	}
	page := p.Page(r.URL.Query().Get("page"))
	if page == nil {
		writeErr(w, 404, "page not found")
		return
	}

	switch format {
	case "html":
		renderToDir, err := exportToTemp(s.st, p, page)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		defer removeAll(renderToDir)
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.zip"`, project))
		if err := zipDir(w, renderToDir); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
	default:
		s.handleImageExport(w, p, page, format, r)
	}
}

func (s *Server) handleImageExport(w http.ResponseWriter, p *design.Project, page *design.Page, format string, r *http.Request) {
	dir, err := exportToTemp(s.st, p, page)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	defer removeAll(dir)

	url := "http://" + r.Host + "/api/preview/" + p.Name + "/index.html?page=" + urlQuery(page.Name) + "&static=1"
	if format == "mp4" || format == "gif" {
		url = "http://" + r.Host + "/api/preview/" + p.Name + "/index.html?page=" + urlQuery(page.Name)
	}
	opts := capture.Opts{URL: url, Width: 1280, Height: 800}

	var data []byte
	switch format {
	case "png":
		opts.FullPage = true
		data, err = capture.PNG(opts)
	case "pdf":
		data, err = capture.PDF(opts)
	case "mp4", "gif":
		data, err = capture.Video(opts, format)
	default:
		writeErr(w, 400, "unsupported format")
		return
	}
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	w.Header().Set("Content-Type", mimeFor("x."+format))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-%s.%s"`, p.Name, page.Name, format))
	w.Header().Set("Content-Length", fmt.Sprint(len(data)))
	_, _ = w.Write(data)
}

// exportToTemp renders a page to a temp dir (html+css+js+three+assets).
func exportToTemp(st *store.Store, p *design.Project, page *design.Page) (string, error) {
	dir, err := os.MkdirTemp("", "draft-export-*")
	if err != nil {
		return "", err
	}
	res := render.RenderProject(p, page, render.RenderOpts{})
	write := map[string]string{"index.html": res.HTML, "style.css": res.CSS, "script.js": res.JS}
	for name, content := range write {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			return dir, err
		}
	}
	if res.NeedsThree {
		for _, v := range render.VendorFiles() {
			data, err := render.Vendor(v)
			if err != nil {
				return dir, err
			}
			if err := os.WriteFile(filepath.Join(dir, v), data, 0o644); err != nil {
				return dir, err
			}
		}
	}
	for _, b := range page.Blocks {
		for _, key := range []string{"src", "model", "image"} {
			path := b.S(key)
			if strings.HasPrefix(path, "assets/") {
				rc, err := st.AssetReader(p.Name, path)
				if err != nil {
					continue
				}
				dst := filepath.Join(dir, filepath.FromSlash(path))
				if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
					rc.Close()
					continue
				}
				_ = copyFile(dst, rc)
			}
		}
	}
	return dir, nil
}

func copyFile(dst string, src io.Reader) error {
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, src)
	return err
}

func removeAll(dir string) {
	if dir != "" {
		_ = os.RemoveAll(dir)
	}
}

// OpenBrowser opens url in the default browser (best effort).
func OpenBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
