# md2html

A zero-dependency Go CLI that converts Markdown into styled HTML, targeting whichever CSS framework you want — currently **Bootstrap 5** (with the target enum ready for future frameworks).

## Why this exists

Most Markdown-to-HTML tools emit bare elements. If you're building docs sites or internal wikis backed by a particular framework, you end up writing your own post-processors to inject classes everywhere. This tool does it properly, with a clean separation so adding a new framework is trivial.

---

## Architecture

```
docs.md                          # your markdown
   │
   ▼ parser.go                   # Markdown → AST (zero framework awareness)
   │
   ▼ renderer.go                 # AST → HTML (delegates every class to Theme)
   │                              │
   │                        ┌─────┴────────┐
   │                        │   Theme      │  ← interface with 46 methods
   │                        └─────┬────────┘
   │                       ┌──────┴──────┐
   ▼ bootstrap5.go         │             │ tailwind.go (you write)
                           ▼              ▼
                      all BS5 classes   utility classes
```
### Project layout

```
cmd/
  md2html/
    main.go                         # CLI entry point, flags, config, file/dir routing
internal/
  parser/
    parser.go                       # Markdown → AST (types, block & inline parsing)
  renderer/
    renderer.go                     # AST → HTML rendering, document wrapper, theme resolution
  theme/
    theme.go                        # Theme interface (46 methods)
    bootstrap5.go                   # Bootstrap 5 implementation
  target/
    target.go                       # Target enum + ParseTarget("bs5") → TargetBS5
  config/
    config.go                       # JSON config file loading + merge logic
go.mod                              # Module definition
doc.md                              # You are here
```

### File-by-file

| File | Responsibility | Knows about CSS? |
|---|---|---|
| `internal/parser/parser.go` | Lexes & parses Markdown text into an AST (`Node`, `InlineElement`) | No — pure structure |
| `internal/theme/theme.go` | Declares the `Theme` interface (46 methods like `HeadingCardClasses()`, `LinkClasses()`, `SidebarToggleHTML()`, `DocumentWithSidebarCSS()`) | Defines the contract only |
| `internal/theme/bootstrap5.go` | Implements `Theme` with Bootstrap 5 classes & structural templates (code-block cards, sidebar layout, navbar) | Yes — BS5-specific |
| `internal/renderer/renderer.go` | Walks the AST, asks `Theme` for classes at every step, assembles HTML | No — delegates everything |
| `internal/target/target.go` | `Target` enum + `ParseTarget("bs5") → TargetBS5`. Currently only `bootstrap5` is fully implemented; `TargetBS6` exists as a stub | No |
| `internal/config/config.go` | JSON config file loading, pointer-based merge so absent keys don't clobber defaults | No |
| `cmd/md2html/main.go` | CLI flags, config file, reads stdin/file/directory, wires pipeline through internal packages | No |

### The key insight

Every single CSS class in the entire program lives inside a theme file (`bootstrap5.go`). The parser never sees a class name. The renderer never hardcodes one. To add Tailwind, Material UI, Bulma, or any other framework — even one that doesn't use utility classes at all — you just implement the `Theme` interface in a new `.go` file and register it. Three lines of plumbing, no parser changes needed.

---

## JSON Configuration File

Supply `--config path.json` to load settings from a JSON file. Command-line flags always override whatever is set in the file.

```json
{
  "target": "bootstrap5",
  "colourScheme": "dark",
  "document": true,
  "navbarBrandText": "My Docs",
  "navbarBrandLink": "https://example.com",
  "homeLink": "overview.html",
  "themes": {
    "bootstrap5": {
      "css": ["https://my-cdn.com/bootstrap.min.css"],
      "js": ["https://my-cdn.com/bootstrap.bundle.min.js"]
    }
  }
}
```

### Config keys

| Key | Type | Default | Description |
|---|---|---|---|
| `target` | string | `"bootstrap5"` | Framework target (`bootstrap5`, `bs5`, `5`) |
| `colourScheme` | string | `"light"` | Colour scheme: `"light"`, `"dark"`, or `"adaptive"`. `"adaptive"` injects a `<script>` that detects `prefers-color-scheme` and listens for runtime changes |
| `document` | boolean | `false` | Wrap output in full HTML document with CDN links |
| `navbarBrandText` | string | *(theme default)* | Text shown on the navbar brand link (e.g. `"md2html"`) |
| `navbarBrandLink` | string | `"index.html"` | The `href` for the navbar brand link |
| `homeLink` | string | `"index.html"` | The `href` for the **Home** nav item |
| `themes` | object | — | Per-theme CSS/JS URL overrides. Key is the target name (e.g. `"bootstrap5"`), value has `css` and `js` arrays of URLs that completely replace the theme's built-in CDN links |

Only keys present in the file are applied — missing keys keep their defaults. An empty string for `navbarBrandText` falls back to the theme's built-in value.

### Precedence

Settings are resolved in this order (last wins):

1. Built-in defaults
2. Values from `--config file.json`
3. Values from command-line flags (`--target`, `--colour-scheme`, etc.)

Example:

```bash
# Config sets colourScheme: dark, --target bs5 explicit on command line
./md2html --config md2html.json --target bs5 docs/ dist/

# Override the brand text and links from the command line
./md2html --config md2html.json \
  --navbar-brand-text "Corp Wiki" \
  --navbar-brand-link "https://corp.internal" \
  docs/ dist/
```

---

## How colour schemes work

Both Bootstrap 5.3+ supports `data-bs-theme="dark"` on `<html>`. The `colourScheme` config key (or `--colour-scheme` flag) accepts three values:

| Value | Behaviour |
|---|---|
| `"light"` | Sets `data-bs-theme="light"` explicitly on `<html>` |
| `"dark"` | Sets `data-bs-theme="dark"` on `<html>` — Bootstrap's built-in colour system handles everything, no manual `bg-dark` / `text-light` classes scattered across elements |
| `"adaptive"` | Injects a `<script>` into the `<head>` that reads `prefers-color-scheme` from the user's OS/browser, applies `data-bs-theme="dark"` or `"light"` accordingly, and **listens for runtime changes** so the page switches automatically when the user toggles their system preference |

---

## Navbar

When converting a **directory** of markdown files with `--document`, every generated page includes a top navigation bar with:

- **Brand** link (hidden on small devices, visible from `lg` breakpoint up). Text and href are configurable via `navbarBrandText` and `navbarBrandLink`.
- **Home** link → points to the path set by `homeLink` (default: `index.html`).
- **Docs** link → shown as **active** on every docs page.
- **☰ toggle button** (visible on mobile only, below `md`) → opens the sidebar offcanvas panel.

The navbar stays horizontal on all screen sizes and is implemented through the theme so each framework can style it differently. Single-file and stdin modes do not render a navbar (no sibling context exists).

### Customising the navbar

Via config file:

```json
{
  "navbarBrandText": "Acme Inc.",
  "navbarBrandLink": "https://acme.com",
  "homeLink": "welcome.html"
}
```

Or via flags:

```bash
./md2html --navbar-brand-text "Acme Inc." \
  --navbar-brand-link "https://acme.com" \
  --home-link "welcome.html" \
  docs/ dist/
```

---

## Sidebar navigation

When converting a **directory** of markdown files with `--document`, every generated page includes a
sidebar navigation that links to every discovered page. Pages are sorted alphabetically within each
directory, and the root directory appears before subdirectories. The current file is automatically
highlighted as **active** using Bootstrap's nav-pill active state.

```
┌──────────────┬────────────────────────────────┐
│  Navigation  │                                │
│              │    Main content area           │
│  ● Home      │                                │
│  Installation│                                │
│  Deployments │                                │
│  Snap        │                                │
│  ...         │                                │
└──────────────┴────────────────────────────────┘
```

### Home page pinning

Files named `index.md` or `home.md` are treated as **home pages**. They always appear at the top of
the sidebar within their directory, with the display title **"Home"** regardless of the actual
filename. If both `index.md` and `home.md` exist in the same directory only one "Home" entry is
emitted (`index.md` takes priority). This also applies inside subdirectories — a
`api/index.md` will produce a "Home" entry for the `api/` section.

### Layout and scrolling

The page uses a **full-viewport flex layout**: the navbar sits at the top (fixed height), and below it the sidebar + main content fill the remaining space side by side. Neither the body nor the sidebar scroll the whole page — instead:

- The **sidebar** scrolls independently when the nav list is longer than the viewport.
- The **main content area** scrolls inside its own container, leaving the sidebar and navbar pinned in place.

```
┌──────────────┬────────────────────────────────┐◄─ navbar (top, fixed)
│  Navigation  │                                │
│              │    ┌────────────────────┐      │
│  ● Home      │    │                    │      │◄─ main scrolls here
│  Installation│    │  Main content      │↑     │
│  Deployments │    │                    ││     │
│  Snap        │    │                    ││     │◄─ sidebar scrolls
│  ...         │    │                    │↓     │   independently
│              │    └────────────────────┘      │
└──────────────┴────────────────────────────────┘
```

This is achieved through `DocumentCustomCSS()` on each theme, which injects custom CSS to create the flex-based scrolling layout.

### Responsive behaviour

| Breakpoint | Behaviour |
|---|---|
| ≥ `md` | Sidebar is a permanent left column (`col-auto`). "Navigation" heading hidden. Sidebar and main content scroll independently within the viewport. |
| < `md` | Sidebar is hidden behind an [offcanvas](https://getbootstrap.com/docs/5.3/components/offcanvas/) panel. Toggled via the ☰ button in the navbar. "Navigation" heading visible. A ✕ close button dismisses the panel. Normal body scroll is restored. |

Single-file and stdin modes do not render a sidebar (no sibling context exists).

### Theme integration

Sidebar, navbar, and layout styling is controlled by these `Theme` methods so any framework can customise it:

**Layout & document wrapper:**
```go
LayoutRowClasses()            string       // outer row wrapper (e.g. "row g-0")
DocumentWithSidebarCSS()      string       // <style> block for multi-page documents with sidebar
SinglePageDocumentCSS()       string       // <style> block for single-file documents (no sidebar)
DocumentColourScript(scheme)  string       // <script> for adaptive colour-scheme detection
ContainerClass()              string       // content container class
MainColumnClasses()           string       // main content column class (e.g. "col")
```

**Top navbar:**
```go
NavbarClasses()               string       // <nav> classes
NavbarInnerClasses()          string       // inner container class (e.g. "container-fluid")
NavbarBrandClasses()          string       // brand link classes
NavbarBrandText()             string       // default brand text (e.g. "md2html")
NavListClasses()              string       // <ul> classes (e.g. "navbar-nav me-auto ...")
NavItemClass()                string       // <li> class in navbar
NavLinkClasses()              string       // nav link classes
NavLinkActiveClasses()        string       // active nav link classes
```

**Sidebar navigation:**
```go
SidebarClasses()              string       // outer wrapper classes
SidebarColumnClasses()        string       // column wrapper (e.g. "col-auto")
SidebarOffcanvasClasses(id)   string       // offcanvas breakpoint classes
SidebarToggleHTML(id)         string       // <button> markup for mobile toggle
SidebarCloseButtonHTML(id)    string       // <button> for close inside offcanvas
SidebarNavClasses()           string       // <ul> classes (e.g. nav-pills)
SidebarLinkClasses()          string       // <a> classes per link
SidebarActiveClass()          string       // active pill class
SidebarHeadingClasses()       string       // "Navigation" heading classes
SidebarHeadingUtilityClasses() string      // extra utility classes on heading span (e.g. "d-lg-none")
```

`DocumentWithSidebarCSS()` injects the CSS that powers the full-viewport flex layout with independent sidebar and content scrolling. `SinglePageDocumentCSS()` can return an empty string or custom styles for standalone pages without a sidebar. Implementing both lets a theme control every aspect of the scroll behaviour per mode.

---

## Page titles

When `--document` is used, the `<title>` element of each generated page is derived from the input filename:

| Input file | \<title\> |
|---|---|
| `index.md` | `Home` |
| `home.md` | `Home` |
| `getting-started.md` | `getting started` |
| stdin (no file) | `Document` |

Files named **`index.md`** or **`home.md`** always produce the title `"Home"`. For all other files, hyphens (`-`) and underscores (`_`) in the filename are replaced with spaces. The extension is always stripped. For stdin input there is no filename to derive from, so the title defaults to `Document`.

---

## Usage

### Single file or stdin

```bash
# Pipe from stdin, target BS5, full document with dark mode
cat docs.md | ./md2html --target bs5 --colour-scheme dark --document > out.html

# File input → file output
./md2html --target bootstrap5 --document input.md output.html

# Fragment only (no <html>/<head>/<body>), stdout
./md2html --target 5 readme.md

# Using a config file
./md2html --config md2html.json docs/ dist/

# Explicit flags
./md2html --input README.md --output site/index.html --target 5 --colour-scheme adaptive --document
```

### Directory mode

```bash
# Convert all .md files in docs/ → dist/, preserving subdirectory structure
./md2html --input docs/ --output-dir dist/ --document

# With positional args (input dir, output dir)
./md2html --target bs5 --document docs/ dist/

# Dark mode across an entire docs site
./md2html --target bs5 --colour-scheme adaptive ./markdowns/ ./build/

# Using a config file with flag override
./md2html --config md2html.json docs/ dist/
```

When given a directory, md2html recursively finds all recognised markdown files and converts each one. Subdirectories are mirrored under the output directory:

```
docs/                    →     dist/
  index.md               →       index.html
  getting-started.md     →       getting-started.html
  api/                   →       api/
    endpoints.md         →         endpoints.html
    reference.markdown   →         reference.html
```

### Recognised extensions

Files with these extensions are picked up during directory scans:

| Extension | Example |
|---|---|
| `.md` | `guide.md` |
| `.markdown` | `notes.markdown` |
| `.mdown` | `readme.mdown` |
| `.md.txt` | `changelog.md.txt` |

### Flags

| Flag | Values | Default | Description |
|---|---|---|---|
| `--target` | `bootstrap5`, `bs5`, `5` | `bootstrap5` | Which framework to render for |
| `--colour-scheme` | `light`, `dark`, `adaptive` | `light` | Page colour scheme. `"adaptive"` uses a `<script>` that detects and follows `prefers-color-scheme` at runtime |
| `--document` | *(bool)* | `false` | Wrap in full HTML page with CDN links. The `<title>` is derived from the input filename (e.g. `getting-started.md` → `<title>getting started</title>`). Hyphens and underscores become spaces. `index.md` and `home.md` always produce `<title>Home</title>`. Stdin defaults to `Document`. |
| `--input` | path or `-` | stdin | Input markdown file **or directory** |
| `--output` | path or `-` | `-` (stdout) | Output HTML file (single-file mode) |
| `--output-dir` | path | — | Output directory (directory mode) |
| `--config` | path | — | Path to a JSON configuration file |
| `--navbar-brand-text` | string | *(theme default)* | Override navbar brand text |
| `--navbar-brand-link` | string | `index.html` | Override navbar brand link href |
| `--home-link` | string | `index.html` | Override Home nav link href |
| `--version` | *(bool)* | — | Print version |
| `--help` | *(bool)* | — | Print usage |

### Positional arguments

```bash
# Equivalent to --input=input.md --output=output.html
./md2html input.md output.html

# Equivalent to --input=docs/ --output-dir=dist/
./md2html docs/ dist/
```

The program determines the mode automatically: if the first positional argument is a directory it enters directory mode; otherwise it treats it as a single file.

---

## Adding a new framework

Three steps:

### 1. Implement the Theme interface

Create `internal/theme/tailwind.go`:

```go
package theme

type Tailwind struct{}

var _ Theme = (*Tailwind)(nil)

func (t *Tailwind) HeadingCardClasses() string      { return "" }
func (t *Tailwind) HeadingHeaderClasses() string     { return "" }
func (t *Tailwind) HeadingLevelClasses(lvl int) string {
    switch {
    case lvl == 1: return "scroll-m-20 text-4xl font-extrabold tracking-tight"
    case lvl == 2: return "scroll-m-20 border-b pb-2 text-3xl font-semibold tracking-tight first:mt-0"
    default:       return "scroll-m-20 text-2xl font-semibold tracking-tight"
    }
}
func (t *Tailwind) ParagraphClasses() string         { return "leading-7" }
func (t *Tailwind) UnorderedListClasses() string     { return "my-6 ml-6 list-disc [&>li]:mt-2" }
func (t *Tailwind) OrderedListClasses() string       { return "my-6 ml-6 list-decimal [&>li]:mt-2" }
func (t *Tailwind) ListItemClasses() string          { return "" }
// ... implement all remaining methods ...
```

### 2. Register the target

In `internal/target/target.go`, add the constant and parse case:

```go
const (
    TargetBS5 Target = iota
    TargetBS6
    TargetTailwind
)
```

Add cases to `ParseTarget()`:

```go
case "tailwind", "tw":
    return TargetTailwind, nil
```

Update `String()` accordingly.

### 3. Wire it in the resolver

In `internal/renderer/renderer.go`, update `ResolveTheme()`:

```go
func ResolveTheme(tgt target.Target) (theme.Theme, error) {
    switch tgt {
    case target.TargetBS6:
        return nil, fmt.Errorf("target %q is not yet implemented", tgt)
    case target.TargetTailwind:
        return &theme.Tailwind{}, nil
    default:
        return &theme.BS5{}, nil
    }
}
```

Done. Rebuild and `--target tw` now works.

---

## What the Markdown parser supports

| Syntax | Element |
|---|---|
| `# H1` through `###### H6` | Headings |
| Regular paragraphs | Paragraphs |
| `- item` / `* item` / `+ item` | Unordered lists |
| `1. item` / `42) item` | Ordered lists |
| \`\`\`lang ↵ code↵ \`\`\` | Fenced code blocks with language detection |
| `> blockquote` | Blockquotes (recursive — can contain any block element) |
| `\| col \| col \|` tables with separator row | Tables with headers |
| `---` / `***` / `___` | Horizontal rules |
| `**bold**` / `__bold__` | Bold |
| `*italic*` / `_italic_` | Italic |
| `` `inline code` `` | Inline code |
| `~~strikethrough~~` | Strikethrough |
| `[text](url)` | Links (opened in new tab) |
| `![alt](src)` | Images wrapped in figure/figcaption |

Nested emphasis (`***bold italic***`) works through recursive inline parsing.

---

## Known limitations

- No footnotes
- No definition lists
- No HTML passthrough (everything goes through the AST)
- List nesting is flat (indented sub-lists are not yet supported)
- Table alignment markers (`:---`) are parsed but not yet surfaced as theme methods
- Code block copy button is rendered as static HTML; JS wiring is left to the consumer

These are deliberate trade-offs. The goal is a small, correct core that covers 95% of documentation use cases.

---

## Build & install

```bash
go build -o md2html ./cmd/md2html
```

No external dependencies. Single binary, runs anywhere Go runs.
