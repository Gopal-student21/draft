// Package capture renders exported draft pages to PNG/PDF and animated
// MP4/GIF using a headless Chrome (via chromedp) and ffmpeg.
package capture

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// Opts describe a capture job.
type Opts struct {
	// URL is the page to capture (file:// or http://).
	URL string
	// Width/Height are the viewport dimensions (CSS pixels).
	Width, Height int
	// FullPage captures the whole scrollable page for PNG.
	FullPage bool
	// Duration is the video length in seconds.
	Duration float64
	// FPS is the video frame rate.
	FPS int

	// internal resolution state
	chrome    string
	chromeErr error
}

// ChromePath resolves the Chrome/Chromium executable.
func ChromePath() (string, error) {
	if p := os.Getenv("CHROME_BIN"); p != "" {
		return p, nil
	}
	candidates := []string{
		"/usr/bin/google-chrome", "/usr/bin/google-chrome-stable",
		"/usr/bin/chromium", "/usr/bin/chromium-browser",
	}
	if runtime.GOOS == "darwin" {
		candidates = append(candidates,
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium")
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	return "", fmt.Errorf("chrome not found (set CHROME_BIN)")
}

func newAllocator(opts Opts) (context.Context, context.CancelFunc) {
	execPath, err := ChromePath()
	opts.chrome = execPath
	opts.chromeErr = err
	optsAlloc := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(execPath),
		chromedp.NoFirstRun, chromedp.NoDefaultBrowserCheck,
		chromedp.DisableGPU,
		chromedp.Flag("hide-scrollbars", true),
	)
	if opts.Width > 0 && opts.Height > 0 {
		optsAlloc = append(optsAlloc, chromedp.WindowSize(opts.Width, opts.Height))
	}
	return chromedp.NewExecAllocator(context.Background(), optsAlloc...)
}

// PNG captures the page as a PNG image (viewport or full-page).
func PNG(opts Opts) ([]byte, error) {
	if opts.Width == 0 {
		opts.Width = 1280
	}
	if opts.Height == 0 {
		opts.Height = 800
	}
	ctx, cancel := newAllocator(opts)
	defer cancel()
	if opts.chromeErr != nil {
		return nil, opts.chromeErr
	}
	ctx, cancelCtx := chromedp.NewContext(ctx)
	defer cancelCtx()

	var buf []byte
	if opts.FullPage {
		err := chromedp.Run(ctx,
			chromedp.Navigate(opts.URL),
			chromedp.Sleep(900*time.Millisecond),
			chromedp.FullScreenshot(&buf, 100),
		)
		return buf, err
	}
	err := chromedp.Run(ctx,
		chromedp.Navigate(opts.URL),
		chromedp.Sleep(900*time.Millisecond),
		chromedp.CaptureScreenshot(&buf),
	)
	return buf, err
}

// PDF captures the page as a PDF document.
func PDF(opts Opts) ([]byte, error) {
	if opts.Width == 0 {
		opts.Width = 1280
	}
	ctx, cancel := newAllocator(opts)
	defer cancel()
	if opts.chromeErr != nil {
		return nil, opts.chromeErr
	}
	ctx, cancelCtx := chromedp.NewContext(ctx)
	defer cancelCtx()

	var buf []byte
	err := chromedp.Run(ctx,
		chromedp.Navigate(opts.URL),
		chromedp.Sleep(700*time.Millisecond),
		chromedp.ActionFunc(func(ctx context.Context) error {
			var err error
			buf, _, err = page.PrintToPDF().
				WithPrintBackground(true).
				WithPreferCSSPageSize(true).
				Do(ctx)
			return err
		}),
	)
	if err != nil {
		return nil, err
	}
	return buf, nil
}

// Video renders the page to MP4 or GIF by scrolling through it while
// capturing frames, then stitching them with ffmpeg.
func Video(opts Opts, format string) ([]byte, error) {
	if opts.Width == 0 {
		opts.Width = 1280
	}
	if opts.Height == 0 {
		opts.Height = 800
	}
	if opts.FPS == 0 {
		opts.FPS = 30
	}
	if opts.Duration <= 0 {
		opts.Duration = 6
	}
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return nil, fmt.Errorf("ffmpeg not found on PATH (needed for %s export): %v", format, err)
	}

	dir, err := os.MkdirTemp("", "draft-video-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)

	ctx, cancel := newAllocator(opts)
	defer cancel()
	if opts.chromeErr != nil {
		return nil, opts.chromeErr
	}
	ctx, cancelCtx := chromedp.NewContext(ctx)
	defer cancelCtx()

	var scrollHeight int
	if err := chromedp.Run(ctx,
		chromedp.Navigate(opts.URL),
		chromedp.Sleep(800*time.Millisecond),
		chromedp.Evaluate(`document.documentElement.scrollHeight`, &scrollHeight),
	); err != nil {
		return nil, err
	}
	if scrollHeight <= opts.Height {
		scrollHeight = opts.Height + 200
	}

	frames := int(opts.Duration * float64(opts.FPS))
	maxScroll := scrollHeight - opts.Height
	if maxScroll < 0 {
		maxScroll = 0
	}
	for i := 0; i < frames; i++ {
		frac := float64(i) / float64(frames)
		y := int(frac * float64(maxScroll))
		var buf []byte
		if err := chromedp.Run(ctx,
			chromedp.Evaluate(fmt.Sprintf(`window.scrollTo(0, %d)`, y), nil),
			chromedp.Sleep(50*time.Millisecond),
			chromedp.CaptureScreenshot(&buf),
		); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("frame-%04d.png", i)), buf, 0o644); err != nil {
			return nil, err
		}
	}

	out := filepath.Join(dir, "out."+format)
	ffargs := []string{"-y", "-framerate", fmt.Sprint(opts.FPS), "-i",
		filepath.Join(dir, "frame-%04d.png")}
	switch format {
	case "gif":
		ffargs = append(ffargs, "-vf",
			"scale=trunc(iw/2)*2:trunc(ih/2)*2,split[s0][s1];[s0]palettegen[p];[s1][p]paletteuse",
			"-loop", "0", out)
	default: // mp4
		ffargs = append(ffargs, "-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2",
			"-pix_fmt", "yuv420p", "-movflags", "+faststart", out)
	}
	cmd := exec.Command("ffmpeg", ffargs...)
	if b, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("ffmpeg failed: %v\n%s", err, b)
	}
	return os.ReadFile(out)
}
