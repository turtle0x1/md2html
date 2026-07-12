package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"md2html/internal/config"
	"md2html/internal/parser"
	"md2html/internal/renderer"
	"md2html/internal/target"
	"md2html/internal/theme"
)

var version = "1.0.0"

// markdownExtensions lists every extension we recognise as Markdown input.
var markdownExtensions = map[string]bool{
	".md":       true,
	".markdown": true,
	".mdown":    true,
	".md.txt":   true,
}

func main() {
	targetStr := flagStr("target", "", `Framework target: "bootstrap5"`)
	colourSchemeFlag := flagStr("colour-scheme", "", `Colour scheme: "light", "dark", or "adaptive"`)
	docFlag := flagBool("document", false, "Wrap output in a full HTML document with CDN links")
	inputFlag := flagStr("input", "", "Input markdown file or directory (default: stdin)")
	outputFlag := flagStr("output", "-", "Output HTML file (default: stdout)")
	outputDirFlag := flagStr("output-dir", "", "Output directory when processing multiple files")
	configFlag := flagStr("config", "", "Path to a JSON configuration file")
	brandText := flagStr("navbar-brand-text", "", "Navbar brand text (overrides config / theme default)")
	brandLink := flagStr("navbar-brand-link", "", "Navbar brand href (overrides config; default: index.html)")
	homeLink := flagStr("home-link", "", "Home nav link href (overrides config; default: index.html)")
	iconLink := flagStr("icon-link", "", "Favicon link href (e.g. images/favicons/favicon.ico)")
	printVersion := flagBool("version", false, "Print version and exit")
	helpFlag := flagBool("help", false, "Show this help message")

	positional := parseFlags(os.Args[1:])

	if *helpFlag {
		printUsage()
		os.Exit(0)
	}
	if *printVersion {
		fmt.Fprintf(os.Stderr, "md2html %s\n", version)
		os.Exit(0)
	}

	// 1. Start with defaults, then layer on config file values, then flags.
	cfg := config.Defaults()
	if *configFlag != "" {
		var err error
		cfg, err = config.Load(*configFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\nTry --help for usage.\n", err)
			os.Exit(1)
		}
	}

	// 2. Flags override config.
	if *targetStr != "" {
		cfg.Target = *targetStr
	}

	// Colour scheme: flag > config > "light" (default)
	colourScheme := cfg.ColourScheme
	if *colourSchemeFlag != "" {
		colourScheme = *colourSchemeFlag
	}
	if colourScheme == "" {
		colourScheme = "light"
	}

	docMode := cfg.Document
	if *docFlag {
		docMode = true
	}

	// Navbar brand text: flag > config > theme default
	navbarBrandText := cfg.NavbarBrandText
	if *brandText != "" {
		navbarBrandText = *brandText
	}

	// Navbar brand link: flag > config > "index.html"
	navbarBrandLink := cfg.NavbarBrandLink
	if *brandLink != "" {
		navbarBrandLink = *brandLink
	}

	// Home link: flag > config > "index.html"
	hrefHome := cfg.HomeLink
	if *homeLink != "" {
		hrefHome = *homeLink
	}

	// Icon link (favicon): flag > config > none (empty)
	faviconHref := cfg.IconLink
	if *iconLink != "" {
		faviconHref = *iconLink
	}

	tgt, err := target.ParseTarget(cfg.Target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\nTry --help for usage.\n", err)
		os.Exit(1)
	}

	th, err := renderer.ResolveTheme(tgt)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\nTry --help for usage.\n", err)
		os.Exit(1)
	}

	// Resolve per-theme CSS/JS URL overrides from config.
	// The target's canonical string (e.g. "bootstrap5") is used as the key.
	var customCSSLinks []string
	var customJSLinks []string
	if cfg.ThemeURLs != nil {
		if overrides, ok := cfg.ThemeURLs[tgt.String()]; ok {
			if len(overrides.CSS) > 0 {
				customCSSLinks = overrides.CSS
			}
			if len(overrides.JS) > 0 {
				customJSLinks = overrides.JS
			}
		}
	}

	inputPath := *inputFlag
	if inputPath == "" && len(positional) >= 1 {
		inputPath = positional[0]
	}

	outputPath := *outputFlag
	posIdx := 0
	if inputPath != "" && inputPath != *inputFlag {
		posIdx = 1
	}
	if outputPath == "-" && len(positional) > posIdx {
		outputPath = positional[posIdx]
	}

	// Resolve effective output directory.
	effectiveOutputDir := *outputDirFlag
	if effectiveOutputDir == "" {
		effectiveOutputDir = outputPath
	}

	// Determine whether we are processing a single source or a directory.
	if inputPath == "" {
		// stdin → single conversion
		exitOnErr(convertSingleFromReader(os.Stdin, th, colourScheme, docMode, navbarBrandText, navbarBrandLink, hrefHome, faviconHref, customCSSLinks, customJSLinks, func(html string) {
			writeSingleOutput(html, outputPath)
		}), "stdin")
	} else {
		info, err := os.Stat(inputPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error accessing %s: %v\n", inputPath, err)
			os.Exit(1)
		}

		if info.IsDir() {
			exitCode := processDirectory(inputPath, effectiveOutputDir, th, colourScheme, docMode, navbarBrandText, navbarBrandLink, hrefHome, faviconHref, customCSSLinks, customJSLinks)
			os.Exit(exitCode)
		}

		// single file → single conversion
		exitOnErr(convertSingleFromFile(inputPath, th, colourScheme, docMode, navbarBrandText, navbarBrandLink, hrefHome, faviconHref, customCSSLinks, customJSLinks, func(html string) {
			writeSingleOutput(html, outputPath)
		}), inputPath)
	}
}

// ---------------------------------------------------------------------------
// Single-file helpers
// ---------------------------------------------------------------------------

func convertSingleFromFile(path string, th theme.Theme, colourScheme string, docMode bool, navbarBrandText string, navbarBrandLink string, homeLink string, faviconHref string, customCSSLinks []string, customJSLinks []string, out func(html string)) error {
	mdBytes, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}

	ast := parser.ParseMarkdown(mdBytes)
	html := renderer.RenderNode(ast, th)

	if docMode {
		title := deriveTitle(path)
		html = renderer.WrapInDocument(html, th, colourScheme, title, nil, "", navbarBrandText, navbarBrandLink, homeLink, faviconHref, customCSSLinks, customJSLinks)
	}

	out(html)
	return nil
}

func convertSingleFromReader(r io.Reader, th theme.Theme, colourScheme string, docMode bool, navbarBrandText string, navbarBrandLink string, homeLink string, faviconHref string, customCSSLinks []string, customJSLinks []string, out func(html string)) error {
	mdBytes, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("reading input: %w", err)
	}

	ast := parser.ParseMarkdown(mdBytes)
	html := renderer.RenderNode(ast, th)

	if docMode {
		html = renderer.WrapInDocument(html, th, colourScheme, "", nil, "", navbarBrandText, navbarBrandLink, homeLink, faviconHref, customCSSLinks, customJSLinks)
	}

	out(html)
	return nil
}

// ---------------------------------------------------------------------------
// Directory processing
// ---------------------------------------------------------------------------

func processDirectory(dirPath, outputDir string, th theme.Theme, colourScheme string, docMode bool, navbarBrandText string, navbarBrandLink string, homeLink string, faviconHref string, customCSSLinks []string, customJSLinks []string) int {
	// Recursively collect markdown files.
	var mdFiles []string
	collectMarkdownFiles(dirPath, &mdFiles)

	if len(mdFiles) == 0 {
		fmt.Fprintf(os.Stderr, "No markdown files found in %s\n", dirPath)
		return 1
	}

	// Build the sidebar page list from all discovered markdown files.
	allPages := buildPageList(dirPath, mdFiles)

	if outputDir == "" || outputDir == "-" {
		// Fallback: print each to stdout with headers.
		for _, f := range mdFiles {
			rel, _ := filepath.Rel(dirPath, f)
			fmt.Fprintf(os.Stdout, "\n<!-- ===== %s ===== -->\n", rel)
			outRel := strings.TrimSuffix(rel, filepath.Ext(rel)) + ".html"
			if err := convertSingleToOutput(f, "", outRel, th, colourScheme, docMode, allPages, navbarBrandText, navbarBrandLink, homeLink, faviconHref, customCSSLinks, customJSLinks); err != nil {
				fmt.Fprintf(os.Stderr, "✗ %s\n", err)
			}
		}
		return 0
	}

	// Create output directory if it doesn't exist.
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output directory %s: %v\n", outputDir, err)
		return 1
	}

	success := 0
	failed := 0
	for _, f := range mdFiles {
		rel, _ := filepath.Rel(dirPath, f)
		outRel := strings.TrimSuffix(rel, filepath.Ext(rel)) + ".html"
		outPath := filepath.Join(outputDir, outRel)

		if err := convertSingleToOutput(f, outPath, outRel, th, colourScheme, docMode, allPages, navbarBrandText, navbarBrandLink, homeLink, faviconHref, customCSSLinks, customJSLinks); err != nil {
			fmt.Fprintf(os.Stderr, "✗ %s: %v\n", rel, err)
			failed++
			continue
		}
		fmt.Fprintf(os.Stderr, "✓ %s → %s\n", rel, outRel)
		success++
	}

	fmt.Fprintf(os.Stderr, "\nDone: %d succeeded, %d failed out of %d files\n", success, failed, len(mdFiles))
	if failed > 0 {
		return 1
	}
	return 0
}

// isHomePage returns true if the base filename (without extension) is "index" or
// "home".  In that case the file acts as the landing page for its directory.
func isHomePage(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	name := strings.TrimSuffix(base, filepath.Ext(base))
	return name == "index" || name == "home"
}

// buildPageList creates a slice of PageInfo for every markdown file, computing
// the human-readable title and the relative .html path.
// Pages named index.md or home.md are treated as home pages: their display title
// becomes "Home" and they are sorted to the top of the sidebar within their
// directory.  If both index.md and home.md exist in the same directory only one
// entry ("Home") is emitted — index.md takes priority and its output path is used.
func buildPageList(dirPath string, mdFiles []string) []renderer.PageInfo {
	// Group pages by directory so we can place the home page first within each group.
	type dirGroup struct {
		dir       string // relative directory path (may be "")
		home      *renderer.PageInfo
		others    []renderer.PageInfo
	}
	groups := make(map[string]*dirGroup)

	for _, f := range mdFiles {
		rel, _ := filepath.Rel(dirPath, f)
		outRel := strings.TrimSuffix(rel, filepath.Ext(rel)) + ".html"
		title := deriveTitle(f)

		// Directory-relative grouping key.
		dirKey := filepath.Dir(rel)

		page := renderer.PageInfo{
			Title: title,
			Path:  filepath.ToSlash(outRel),
		}

		g, ok := groups[dirKey]
		if !ok {
			g = &dirGroup{dir: dirKey}
			groups[dirKey] = g
		}

		if isHomePage(f) && g.home == nil {
			// First home-like file in this directory wins (index.md takes
			// priority over home.md if both exist in the same directory).
			g.home = &page
		} else {
			g.others = append(g.others, page)
		}
	}

	// Collect directories sorted: root ("") first, then alphabetically.
	var dirKeys []string
	for k := range groups {
		dirKeys = append(dirKeys, k)
	}
	slices.SortFunc(dirKeys, func(a, b string) int {
		if a == "." && b != "." {
			return -1
		}
		if b == "." && a != "." {
			return 1
		}
		return strings.Compare(a, b)
	})

	// Assemble pages directory by directory — home page first in each group.
	var pages []renderer.PageInfo
	for _, dk := range dirKeys {
		g := groups[dk]
		slices.SortFunc(g.others, func(a, b renderer.PageInfo) int {
			return strings.Compare(strings.ToLower(a.Path), strings.ToLower(b.Path))
		})
		if g.home != nil {
			pages = append(pages, *g.home)
		}
		pages = append(pages, g.others...)
	}

	return pages
}

// convertSingleToOutput reads a markdown file, converts it, and writes the
// result.  outRel is the relative .html path used for sidebar highlighting.
// If outPath is empty the HTML goes to stdout.
func convertSingleToOutput(inPath, outPath, outRel string, th theme.Theme, colourScheme string, docMode bool, pages []renderer.PageInfo, navbarBrandText string, navbarBrandLink string, homeLink string, faviconHref string, customCSSLinks []string, customJSLinks []string) error {
	mdBytes, err := os.ReadFile(inPath)
	if err != nil {
		return fmt.Errorf("reading %s: %w", inPath, err)
	}

	ast := parser.ParseMarkdown(mdBytes)
	html := renderer.RenderNode(ast, th)

	if docMode {
		title := deriveTitle(inPath)
		currentPage := filepath.ToSlash(outRel)
		html = renderer.WrapInDocument(html, th, colourScheme, title, pages, currentPage, navbarBrandText, navbarBrandLink, homeLink, faviconHref, customCSSLinks, customJSLinks)
	}

	if outPath == "" {
		fmt.Print(html)
		return nil
	}

	// Ensure parent directories exist.
	dir := filepath.Dir(outPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating directory %s: %w", dir, err)
	}

	if err := os.WriteFile(outPath, []byte(html), 0644); err != nil {
		return fmt.Errorf("writing %s: %w", outPath, err)
	}
	return nil
}

// writeSingleOutput writes HTML for a single-file conversion.
// When path is "-" or "" the output goes to stdout, otherwise to the file.
func writeSingleOutput(html string, path string) {
	if path == "-" || path == "" {
		fmt.Print(html)
		return
	}
	if err := os.WriteFile(path, []byte(html), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing %s: %v\n", path, err)
		return
	}
	fmt.Fprintf(os.Stderr, "✓ wrote %s\n", path)
}

// collectMarkdownFiles walks a directory tree and appends .md files.
func collectMarkdownFiles(root string, out *[]string) {
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err // skip unreadable entries
		}
		if info.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if markdownExtensions[ext] {
			*out = append(*out, path)
		}
		return nil
	})
}

// deriveTitle produces a human-readable page title from a file path by taking
// the base name without extension and replacing '-' and '_' with spaces.
// Files named index.md or home.md are treated as home pages and return "Home".
func deriveTitle(path string) string {
	base := filepath.Base(path)
	name := strings.TrimSuffix(base, filepath.Ext(base))
	// Handle .md.txt extension specifically
	if ext := strings.ToLower(filepath.Ext(base)); ext == ".txt" {
		base = strings.TrimSuffix(base, ext)
		name = strings.TrimSuffix(base, filepath.Ext(base))
	}
	// index.md and home.md → "Home"
	if strings.ToLower(name) == "index" || strings.ToLower(name) == "home" {
		return "Home"
	}
	name = strings.ReplaceAll(name, "-", " ")
	name = strings.ReplaceAll(name, "_", " ")
	return name
}

func exitOnErr(err error, label string) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error processing %s: %v\n", label, err)
		os.Exit(1)
	}
}

// ---------------------------------------------------------------------------
// Minimal flag parser (no dependencies) — supports --flag value and --flag=value
// ---------------------------------------------------------------------------

type flagDef struct {
	name    string
	value   string
	isBool  bool
	boolVal bool
	usage   string
	ptr     interface{} // *string or *bool
}

var flags []*flagDef
var positionalArgs []string

func flagStr(name, def, usage string) *string {
	v := def
	flags = append(flags, &flagDef{name: name, value: v, usage: usage, ptr: &v})
	return &v
}

func flagBool(name string, def bool, usage string) *bool {
	v := def
	flags = append(flags, &flagDef{name: name, boolVal: v, isBool: true, usage: usage, ptr: &v})
	return &v
}

func lookupFlag(name string) *flagDef {
	for _, f := range flags {
		if f.name == name {
			return f
		}
	}
	return nil
}

func parseFlags(args []string) []string {
	positionalArgs = []string{}
	i := 0
	for i < len(args) {
		arg := args[i]

		if !strings.HasPrefix(arg, "-") {
			positionalArgs = append(positionalArgs, arg)
			i++
			continue
		}

		name := strings.TrimLeft(arg, "-")

		// --name=value form
		if idx := strings.Index(name, "="); idx != -1 {
			flagName := name[:idx]
			val := name[idx+1:]
			f := lookupFlag(flagName)
			if f == nil {
				fmt.Fprintf(os.Stderr, "Warning: unknown flag --%s\n", flagName)
				i++
				continue
			}
			if f.isBool {
				*(f.ptr.(*bool)) = val == "true" || val == "1" || val == "yes"
			} else {
				*(f.ptr.(*string)) = val
			}
			i++
			continue
		}

		// --name value form
		f := lookupFlag(name)
		if f == nil {
			fmt.Fprintf(os.Stderr, "Warning: unknown flag --%s\n", name)
			i++
			continue
		}

		if f.isBool {
			*(f.ptr.(*bool)) = true
			i++
		} else {
			if i+1 >= len(args) {
				fmt.Fprintf(os.Stderr, "Error: flag --%s requires a value\n", name)
				os.Exit(1)
			}
			*(f.ptr.(*string)) = args[i+1]
			i += 2
		}
	}
	return positionalArgs
}

func printUsage() {
	fmt.Println("md2html — Convert Markdown to framework-styled HTML")
	fmt.Println()
	fmt.Println("USAGE:")
	fmt.Printf("  %s [flags] [input.md|dir/] [output.html|dir/]\n", os.Args[0])
	fmt.Println()
	fmt.Println("FLAGS:")
	for _, f := range flags {
		def := f.value
		if f.isBool {
			def = fmt.Sprintf("%v", f.boolVal)
		}
		fmt.Printf("  --%-14s  %s (default: %s)\n", f.name+":value", f.usage, def)
	}
	fmt.Println("    target              — Framework target (e.g. \"bootstrap5\")")
	fmt.Println("CONFIG FILE:")
	fmt.Println("  Supply --config path.json to load settings from a JSON file.")
	fmt.Println("  Available keys:")
	fmt.Println("    target              — Framework target (e.g. \"bootstrap5\", \"bs6\")")
	fmt.Println("    colourScheme        — Colour scheme: \"light\", \"dark\", or \"adaptive\"")
	fmt.Println("    document            — Wrap in full HTML document (true/false)")
	fmt.Println("    navbarBrandText     — Custom navbar brand text")
	fmt.Println("    navbarBrandLink     — Navbar brand href (default: \"index.html\")")
	fmt.Println("    homeLink            — Home nav link href (default: \"index.html\")")
	fmt.Println("    iconLink            — Favicon <link rel=\"icon\" href=\"...\"> path")
	fmt.Println()
	fmt.Println("  Command-line flags always override the config file.")
	fmt.Println()
	fmt.Println("  Example config (md2html.json):")
	fmt.Println(`  {
    "target": "bootstrap5",
    "colourScheme": "dark",
    "document": true,
    "navbarBrandText": "My Docs",
    "navbarBrandLink": "https://example.com",
    "homeLink": "overview.html",
    "iconLink": "images/favicons/favicon.ico"
  }`)
	fmt.Println()
	fmt.Println("INPUT:")
	fmt.Println("  Single file   — converts one markdown file to HTML.")
	fmt.Println("  Directory     — finds all .md files recursively, converts each to HTML.")
	fmt.Println("                Subdirectories are mirrored under the output directory.")
	fmt.Println("  Stdin         — pipe content when no input is specified.")
	fmt.Println()
	fmt.Println("OUTPUT:")
	fmt.Println("  When converting a single file, the default is stdout.")
	fmt.Println("  When converting a directory, you should supply --output-dir or")
	fmt.Println("  an output positional argument.  Each .md becomes a .html file.")
	fmt.Println()
	fmt.Println("EXAMPLES:")
	fmt.Println("  # stdin → stdout")
	fmt.Println("  cat readme.md | md2html --target bootstrap5 --document")
	fmt.Println()
	fmt.Println("  # single file → single file")
	fmt.Println("  md2html --target bs5 --colour-scheme dark --document input.md output.html")
	fmt.Println()
	fmt.Println("  # directory → directory")
	fmt.Println("  md2html --input docs/ --output-dir dist/ --document")
	fmt.Println()
	fmt.Println("  # using a config file")
	fmt.Println("  md2html --config md2html.json docs/ dist/")
	fmt.Println()
	fmt.Println("  # config file with flag override")
	fmt.Println("  md2html --config md2html.json --target bs5 docs/ dist/")
	fmt.Println("TARGETS:")
	fmt.Println("  bootstrap5, bs5, 5    — Bootstrap 5")
	fmt.Println()
	fmt.Println("TARGETS:")
	fmt.Println("  bootstrap5, bs5, 5    — Bootstrap 5")
	fmt.Println("  bootstrap6, bs6, 6    — Bootstrap 6 (wired in, falls back to BS5 until theme is implemented)")
	fmt.Println("ADDING A FRAMEWORK:")
	fmt.Println("  1. Create internal/theme/yourframework.go implementing the Theme interface")
	fmt.Println("  2. Add a ParseTarget case in internal/target/target.go")
	fmt.Println("  3. Register it in renderer.ResolveTheme() in internal/renderer/renderer.go")
}
