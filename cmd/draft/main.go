package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/gopal-student21/draft/internal/capture"
	"github.com/gopal-student21/draft/internal/design"
	"github.com/gopal-student21/draft/internal/render"
	"github.com/gopal-student21/draft/internal/serve"
	"github.com/gopal-student21/draft/internal/store"
)

// version is injected at release via -ldflags.
var version = "0.1.0"

func main() {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "draft:", err)
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "draft",
		Short: "Design website pages with blocks, motion and 3D — export clean HTML/CSS",
		Long: `draft is a free, local-first page designer. Assemble a page from blocks,
animate every section, drop in 3D scenes, then export a self-contained
site (HTML/CSS) or a PNG/PDF/MP4/GIF preview of the design.`,
		SilenceUsage: true,
	}
	cmd.AddCommand(
		serveCommand(),
		newCommand(),
		listCommand(),
		rmCommand(),
		exportCommand(),
		versionCommand(),
	)
	return cmd
}

func versionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("draft", version)
		},
	}
}

func newCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "new <name>",
		Short: "Create a new project with a starter page",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := store.NewDefault()
			if err != nil {
				return err
			}
			p, err := st.Create(args[0])
			if err != nil {
				return err
			}
			starter := design.StarterProject()
			starter.Name = p.Name
			if err := st.Save(starter); err != nil {
				return err
			}
			fmt.Printf("created %s (open the editor with: draft serve)\n", p.Name)
			return nil
		},
	}
}

func listCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List projects",
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := store.NewDefault()
			if err != nil {
				return err
			}
			names, err := st.List()
			if err != nil {
				return err
			}
			if len(names) == 0 {
				fmt.Println("no projects yet (draft new <name>)")
				return nil
			}
			for _, n := range names {
				fmt.Println(n)
			}
			return nil
		},
	}
}

func rmCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "rm <name>",
		Short: "Delete a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := store.NewDefault()
			if err != nil {
				return err
			}
			if err := st.Remove(args[0]); err != nil {
				return err
			}
			fmt.Printf("removed %s\n", args[0])
			return nil
		},
	}
}

func serveCommand() *cobra.Command {
	var port int
	var noBrowser bool
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run the design editor (localhost)",
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := store.NewDefault()
			if err != nil {
				return err
			}
			srv, err := serve.New(st, port)
			if err != nil {
				return err
			}
			url := fmt.Sprintf("http://localhost:%d", port)
			fmt.Printf("draft editor → %s  (projects: %s)\n", url, st.Root())
			if !noBrowser {
				serve.OpenBrowser(url)
			}
			return srv.Run()
		},
	}
	cmd.Flags().IntVarP(&port, "port", "p", 3000, "port to listen on")
	cmd.Flags().BoolVar(&noBrowser, "no-browser", false, "do not open a browser")
	return cmd
}

func exportCommand() *cobra.Command {
	var format string
	var pageName string
	var width, height int
	var out string
	cmd := &cobra.Command{
		Use:   "export <name>",
		Short: "Export a project to html, png, pdf, mp4 or gif",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			st, err := store.NewDefault()
			if err != nil {
				return err
			}
			p, err := st.Get(args[0])
			if err != nil {
				return err
			}
			page := p.Page(pageName)
			if page == nil {
				return fmt.Errorf("page %q not found", pageName)
			}

			if format == "html" {
				return exportHTML(st, p, page, out)
			}
			return exportImage(st, p, page, format, out, width, height)
		},
	}
	cmd.Flags().StringVarP(&format, "format", "f", "html", "html, png, pdf, mp4 or gif")
	cmd.Flags().StringVar(&pageName, "page", "", "page name or id (default first)")
	cmd.Flags().StringVarP(&out, "out", "o", "draft-export", "output directory (html) or file (png/pdf/mp4/gif)")
	cmd.Flags().IntVar(&width, "width", 1280, "viewport width for image/video exports")
	cmd.Flags().IntVar(&height, "height", 800, "viewport height for image/video exports")
	return cmd
}

// exportHTML writes a self-contained site folder for one page.
func exportHTML(st *store.Store, p *design.Project, page *design.Page, out string) error {
	res := render.RenderProject(p, page, render.RenderOpts{})
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	files := map[string]string{
		"index.html": res.HTML,
		"style.css":  res.CSS,
		"script.js":  res.JS,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(out, name), []byte(content), 0o644); err != nil {
			return err
		}
	}
	if res.NeedsThree {
		for _, v := range render.VendorFiles() {
			data, err := render.Vendor(v)
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(out, v), data, 0o644); err != nil {
				return err
			}
		}
	}
	if err := copyAssets(st, p.Name, page, out); err != nil {
		return err
	}
	fmt.Printf("exported → %s\n", out)
	return nil
}

// exportImage renders the page to png/pdf/mp4/gif via headless chrome.
func exportImage(st *store.Store, p *design.Project, page *design.Page, format, out string, width, height int) error {
	dir, err := os.MkdirTemp("", "draft-export-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := exportHTML(st, p, page, dir); err != nil {
		return err
	}
	url := "file://" + filepath.Join(dir, "index.html")
	opts := capture.Opts{URL: url, Width: width, Height: height}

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
		return fmt.Errorf("unsupported format %q (html, png, pdf, mp4, gif)", format)
	}
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("exported → %s (%d bytes)\n", out, len(data))
	return nil
}

// copyAssets copies project assets referenced by the page into the export dir.
func copyAssets(st *store.Store, project string, page *design.Page, out string) error {
	used := map[string]bool{}
	for _, b := range page.Blocks {
		for _, key := range []string{"src", "model", "image"} {
			v := b.S(key)
			if strings.HasPrefix(v, "assets/") {
				used[v] = true
			}
		}
	}
	for path := range used {
		src := st.AssetPath(project, path)
		data, err := os.ReadFile(src)
		if err != nil {
			return fmt.Errorf("asset %s: %w", path, err)
		}
		dst := filepath.Join(out, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}
