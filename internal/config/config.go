package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// ThemeURLOverrides holds per-theme CSS/JS URL overrides.
// When set, these completely replace the theme's built-in CDN links.
type ThemeURLOverrides struct {
	CSS []string `json:"css"`
	JS  []string `json:"js"`
}

// rawConfig mirrors JSON keys but uses pointers so we can distinguish between
// "key not present in file" and "key explicitly set to false/empty".
type rawConfig struct {
	Target           *string                      `json:"target"`
	ColourScheme     *string                      `json:"colourScheme"`
	Document         *bool                        `json:"document"`
	NavbarBrandText  *string                      `json:"navbarBrandText"`
	NavbarBrandLink  *string                      `json:"navbarBrandLink"`
	HomeLink         *string                      `json:"homeLink"`
	IconLink         *string                      `json:"iconLink"`
	ThemesOverride   *map[string]ThemeURLOverrides `json:"themes,omitempty"`
}

// Config holds all user-customisable settings that can be supplied via a JSON
// file or overridden by command-line flags.
type Config struct {
	// Target is the CSS framework target: "bootstrap5", "bs5", "5".
	// Default: "bootstrap5".
	Target string

	// ColourScheme controls the page colour scheme: "light" (default),
	// "dark", or "adaptive".  "adaptive" uses a <script> in the document
	// head to detect prefers-color-scheme and listen for changes.
	ColourScheme string

	// Document wraps the output in a full HTML page with CDN links.
	// Default: false.
	Document bool

	// NavbarBrandText overrides the navbar brand text shown at the top of
	// every generated document page.  An empty string means "use theme
	// default" ("md2html").
	NavbarBrandText string

	// NavbarBrandLink sets the href for the navbar brand link.
	// An empty string means "use default" ("index.html").
	NavbarBrandLink string

	// HomeLink sets the href for the "Home" nav item.
	// An empty string means "use default" ("index.html").
	HomeLink string

	// IconLink sets the href for a <link rel="icon"> element in the document
	// head (favicon).  An empty string means no icon link is emitted.
	IconLink string

	// ThemeURLs maps target keys (e.g. "bootstrap5") to per-theme CSS/JS
	// URL overrides. When set, these completely replace the theme's built-in
	// CDN links. The key should match the resolved target name (e.g.
	// "bootstrap5", "bootstrap6", etc).
	ThemeURLs map[string]ThemeURLOverrides
}

// Defaults returns a Config populated with the standard defaults.
func Defaults() Config {
	return Config{
		Target: "bootstrap5",
	}
}

// Load reads and decodes a JSON configuration file. Only keys that are
// explicitly present in the file override the defaults. Returns the merged
// config.
func Load(path string) (Config, error) {
	cfg := Defaults()

	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("reading config %s: %w", path, err)
	}

	var raw rawConfig
	if err := json.Unmarshal(data, &raw); err != nil {
		return cfg, fmt.Errorf("parsing config %s: %w", path, err)
	}

	if raw.Target != nil {
		cfg.Target = *raw.Target
	}
	if raw.ColourScheme != nil {
		cfg.ColourScheme = *raw.ColourScheme
	}
	if raw.Document != nil {
		cfg.Document = *raw.Document
	}
	if raw.NavbarBrandText != nil {
		cfg.NavbarBrandText = *raw.NavbarBrandText
	}
	if raw.NavbarBrandLink != nil {
		cfg.NavbarBrandLink = *raw.NavbarBrandLink
	}
	if raw.HomeLink != nil {
		cfg.HomeLink = *raw.HomeLink
	}
	if raw.IconLink != nil {
		cfg.IconLink = *raw.IconLink
	}
	if raw.ThemesOverride != nil {
		cfg.ThemeURLs = *raw.ThemesOverride
	}

	return cfg, nil
}
