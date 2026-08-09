# draft

**draft** is a free, local-first page designer. Assemble a website page from
content blocks, animate every section, drop in 3D scenes — then export a
self-contained HTML/CSS site, or a PNG/PDF/MP4/GIF preview of the design.

Think of it as a Figma alternative that actually produces the HTML you'd ship —
with zero vendor lock-in and no account.

![draft editor](docs/images/draft-editor.png)

## Features

- **Block-based page design** — nav, hero, features, pricing, FAQ, contact, footer and more (17 block types)
- **Motion on every block** — scroll entrances, hover effects, loop animations, scroll-scrub parallax, stagger reveals
- **Real 3D** — embed GLB/GLTF models in a scene (orbit, auto-rotate, lighting presets), plus CSS tilt cards and parallax layers
- **Design tokens** — change one color and re-theme the whole page
- **Exports** — clean `index.html + style.css + script.js` (no frameworks), or PNG / PDF / MP4 / GIF previews
- **Design-as-code** — projects are plain JSON on disk, git-friendly and portable

## Install

### Homebrew

```bash
brew install gopal-student21/tap/draft
```

### Binary

Download from the [latest release](https://github.com/gopal-student21/draft/releases)
and put `draft` on your PATH.

## Quick start

```bash
draft new my-site      # create a project with a starter page
draft serve            # open the editor at http://localhost:3000
```

Build the page in the editor, then:

```bash
draft export my-site --format html -o site/     # self-contained HTML/CSS site
draft export my-site --format png -o preview.png
draft export my-site --format pdf -o preview.pdf
draft export my-site --format mp4 -o preview.mp4
draft export my-site --format gif -o preview.gif
```

## Command reference

| Command | Description |
| --- | --- |
| `draft serve [-p PORT]` | Run the design editor |
| `draft new <name>` | Create a project |
| `draft list` | List projects |
| `draft rm <name>` | Delete a project |
| `draft export <name> -f html\|png\|pdf\|mp4\|gif` | Export a page |
| `draft version` | Print version |

Projects live in `~/.draft/projects` (override with `DRAFT_DIR`). The editor,
the render engine and every export run fully offline.

## How exports work

- **HTML/CSS/JS** — every block renders to semantic HTML; design tokens become
  CSS custom properties; animations are pure CSS keyframes/transitions driven by
  a tiny IntersectionObserver snippet. No frameworks, no build step.
- **3D scenes** — exported as a scene powered by vendored three.js (offline,
  MIT). If a page has no 3D scenes, no three.js is emitted.
- **PNG/PDF/MP4/GIF** — rendered through headless Chrome; video is stitched
  with ffmpeg. Requires Chrome/Chromium on the machine (see `CHROME_BIN`).

## Development

```bash
go build ./... && go vet ./...
go test ./...
go build -o bin/draft ./cmd/draft
```

Requires Go 1.26+. `CHROME_BIN` can point at a Chrome/Chromium binary; ffmpeg
is needed only for MP4/GIF exports.

## Roadmap

- Free-form canvas + layers (v2)
- Import from Figma/HTML
- Component system & design-token sync
- Multi-page export as a full site nav

## License

MIT
