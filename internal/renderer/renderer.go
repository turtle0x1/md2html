package renderer

import (
	"fmt"
	"path/filepath"
	"strings"

	"md2html/internal/parser"
	"md2html/internal/target"
	"md2html/internal/theme"
)

// ---------------------------------------------------------------------------
// HTML renderer — delegates every class string to the Theme interface
// ---------------------------------------------------------------------------

func RenderNode(node *parser.Node, t theme.Theme) string {
	var buf strings.Builder
	renderInto(&buf, node, t, 0)
	return buf.String()
}

func renderInto(buf *strings.Builder, node *parser.Node, t theme.Theme, indent int) {
	pad := strings.Repeat("  ", indent)
	wln := func(s string) { buf.WriteString(s + "\n") }
	w := func(s string) { buf.WriteString(s) }

	switch node.Type {
	case parser.NodeDocument:
		for _, child := range node.Children {
			renderInto(buf, child, t, indent)
		}

	case parser.NodeHeading:
		hTag := "h" + string(rune('0'+node.Level))
		cardClasses := t.HeadingCardClasses()
		headerClasses := t.HeadingHeaderClasses()
		if cardClasses != "" && headerClasses != "" {
			wln(pad + `<div class="` + cardClasses + `">`)
			wln(pad + `  <div class="` + headerClasses + `">`)
			w(pad + `    <` + hTag + ` class="` + t.HeadingLevelClasses(node.Level) + `">`)
			renderInlines(buf, node.Inline, t)
			wln("</" + hTag + ">")
			wln(pad + `  </div>`)
			wln(pad + `</div>`)
		} else {
			w(pad + `<` + hTag + ` class="` + t.HeadingLevelClasses(node.Level) + `">`)
			renderInlines(buf, node.Inline, t)
			wln("</" + hTag + ">")
		}

	case parser.NodeParagraph:
		w(pad + `<p class="` + t.ParagraphClasses() + `">`)
		renderInlines(buf, node.Inline, t)
		wln("</p>")

	case parser.NodeList:
		if node.Ordered {
			wln(pad + `<ol class="` + t.OrderedListClasses() + `">`)
		} else {
			wln(pad + `<ul class="` + t.UnorderedListClasses() + `">`)
		}
		for _, child := range node.Children {
			renderInto(buf, child, t, indent+1)
		}
		if node.Ordered {
			wln(pad + `</ol>`)
		} else {
			wln(pad + `</ul>`)
		}

	case parser.NodeListItem:
		w(pad + `<li class="` + t.ListItemClasses() + `">`)
		renderInlines(buf, node.Inline, t)
		wln("</li>")

	case parser.NodeCodeBlock:
		lang := node.Language
		if lang == "" {
			lang = "plaintext"
		}
		codeContent := escapeHTML(strings.Join(node.Lines, "\n"))
		codeContent = strings.TrimRight(codeContent, "\n")

		wln(pad + t.CodeBlockWrapperOpen(lang))
		wln(pad + `    <pre class="`+t.CodeBlockInnerPreClasses()+`"><code class="language-` + lang + `">` + codeContent + `</code></pre>`)
		wln(pad + t.CodeBlockWrapperClose())

	case parser.NodeBlockquote:
		wln(pad + t.BlockquoteOpenTag())
		for _, child := range node.Children {
			renderInto(buf, child, t, indent+1)
		}
		wln(pad + t.BlockquoteCloseTag())

	case parser.NodeTable:
		if wrap := t.TableResponsiveWrapperOpen(); wrap != "" {
			wln(pad + wrap)
		}
		wln(pad + `<table class="` + t.TableClasses() + `">`)
		theadClass := t.TheadClasses()
		if theadClass != "" {
			wln(pad + `  <thead class="` + theadClass + `">`)
		} else {
			wln(pad + `  <thead>`)
		}
		for i, row := range node.Children {
			if i == 0 {
				wln(pad + `    <tr>`)
				thClass := t.ThClasses()
				for _, cell := range row.Children {
					if thClass != "" {
						w(pad + `      <th class="` + thClass + `">`)
					} else {
						w(pad + `      <th>`)
					}
					renderInlines(buf, cell.Inline, t)
					wln("</th>")
				}
				wln(pad + `    </tr>`)
				wln(pad + `  </thead>`)
				wln(pad + `  <tbody>`)
			} else {
				wln(pad + `    <tr>`)
				for _, cell := range row.Children {
					w(pad + `      <td>`)
					renderInlines(buf, cell.Inline, t)
					wln("</td>")
				}
				wln(pad + `    </tr>`)
			}
		}
		wln(pad + `  </tbody>`)
		wln(pad + `</table>`)
		if close := t.TableResponsiveWrapperClose(); close != "" {
			wln(pad + close)
		}

	case parser.NodeHorizontalRule:
		wln(pad + `<hr class="` + t.HRClasses() + `">`)

	default:
		for _, child := range node.Children {
			renderInto(buf, child, t, indent)
		}
	}
}

func renderInlines(buf *strings.Builder, inlines []parser.InlineElement, t theme.Theme) {
	for _, el := range inlines {
		renderInline(buf, el, t)
	}
}

func renderInline(buf *strings.Builder, el parser.InlineElement, t theme.Theme) {
	switch v := el.(type) {
	case parser.TextInline:
		buf.WriteString(escapeHTML(v.Value))

	case parser.BoldInline:
		buf.WriteString(`<strong class="` + t.BoldClasses() + `">`)
		for _, c := range v.Children {
			renderInline(buf, c, t)
		}
		buf.WriteString(`</strong>`)

	case parser.ItalicInline:
		buf.WriteString(`<em class="` + t.ItalicClasses() + `">`)
		for _, c := range v.Children {
			renderInline(buf, c, t)
		}
		buf.WriteString(`</em>`)

	case parser.CodeInline:
		buf.WriteString(`<code class="` + t.InlineCodeClasses() + `">`)
		buf.WriteString(escapeHTML(v.Value))
		buf.WriteString(`</code>`)

	case *parser.LinkInline:
		buf.WriteString(`<a href="` + escapeHTML(v.Dest) + `" class="` + t.LinkClasses() + `" target="_blank" rel="noopener noreferrer">`)
		for _, c := range v.Children {
			renderInline(buf, c, t)
		}
		buf.WriteString(`</a>`)

	case *parser.ImageInline:
		buf.WriteString(`<figure class="` + t.ImageFigureClasses() + `">`)
		buf.WriteString("\n  <img src=\""+escapeHTML(v.Src)+"\" class=\""+t.ImageClasses()+"\" alt=\""+escapeHTML(v.Alt)+"\">")
		if v.Alt != "" {
			buf.WriteString("\n  <figcaption class=\""+t.ImageCaptionClasses()+"\">"+escapeHTML(v.Alt)+"</figcaption>")
		}
		buf.WriteString("\n</figure>")

	case parser.StrikethroughInline:
		buf.WriteString(`<del class="` + t.StrikethroughClasses() + `">`)
		for _, c := range v.Children {
			renderInline(buf, c, t)
		}
		buf.WriteString(`</del>`)
	}
}

// ---------------------------------------------------------------------------
// HTML document wrapper — also driven by Theme
// ---------------------------------------------------------------------------

// PageInfo holds metadata for a single page used in the sidebar navigation.
type PageInfo struct {
	Title string // display title
	Path  string // relative .html path from the output root
}

// WrapInDocument wraps body HTML in a full document. If pages is non-nil, a
// sidebar navigation is rendered with currentPage highlighting the active entry.
// If navbarBrandText is empty, the theme's default brand text is used.
// If navbarBrandLink is empty, "index.html" is used as the brand href.
// If homeLink is empty, "index.html" is used as the Home link href.
// If faviconHref is non-empty, a <link rel="icon" href="faviconHref"> tag is
// emitted in the <head>.
// If customCSSLinks is non-empty, it replaces the theme's built-in CSS links.
// If customJSLinks is non-empty, it replaces the theme's built-in JS links.
func WrapInDocument(body string, t theme.Theme, colourScheme string, title string, pages []PageInfo, currentPage string, navbarBrandText string, navbarBrandLink string, homeLink string, faviconHref string, customCSSLinks []string, customJSLinks []string) string {
	htmlAttrs := `lang="en"`
	switch colourScheme {
	case "dark":
		htmlAttrs += ` data-bs-theme="dark"`
	case "light":
		htmlAttrs += ` data-bs-theme="light"`
	}

	var headLinks strings.Builder
	cssLinks := customCSSLinks
	if len(cssLinks) == 0 {
		cssLinks = t.DocumentCSSLinks()
	}
	for _, url := range cssLinks {
		headLinks.WriteString("  <link href=\"" + url + "\" rel=\"stylesheet\">\n")
	}

	// Favicon link
	if faviconHref != "" {
		headLinks.WriteString("  <link rel=\"icon\" href=\"" + escapeHTML(faviconHref) + "\">\n")
	}

	var jsScripts strings.Builder
	jsLinks := customJSLinks
	if len(jsLinks) == 0 {
		jsLinks = t.DocumentJSLinks()
	}
	for _, url := range jsLinks {
		jsScripts.WriteString("  <script src=\"" + url + "\"></script>\n")
	}

	displayTitle := title
	if displayTitle == "" {
		displayTitle = "Document"
	}

	brandText := navbarBrandText
	if brandText == "" {
		brandText = t.NavbarBrandText()
	}
	brandHref := navbarBrandLink
	if brandHref == "" {
		brandHref = "index.html"
	}
	hrefHome := homeLink
	if hrefHome == "" {
		hrefHome = "index.html"
	}

	var wrappedBody strings.Builder

	if len(pages) > 0 {
		sidebarID := "sidebarNav"

		// Page root flex container — fills viewport
		wrappedBody.WriteString("  <div class=\"page-root\">\n")

		// Top navbar with brand, Home/Docs links, and sidebar toggle
		wrappedBody.WriteString("    <nav class=\"" + t.NavbarClasses() + " top-navbar\">\n")
		wrappedBody.WriteString("      <div class=\"" + t.NavbarInnerClasses() + "\">\n")
		wrappedBody.WriteString("        <a class=\"" + t.NavbarBrandClasses() + "\" href=\"" + escapeHTML(brandHref) + "\">")
		wrappedBody.WriteString(escapeHTML(brandText))
		wrappedBody.WriteString("</a>\n")
		wrappedBody.WriteString("        <ul class=\"" + t.NavListClasses() + "\">\n")
		navItem := t.NavItemClass()
		if navItem != "" {
			wrappedBody.WriteString("        <li class=\"" + navItem + "\"><a class=\"" + t.NavLinkClasses() + "\" href=\""+escapeHTML(hrefHome)+"\">Home</a></li>\n")
			wrappedBody.WriteString("        <li class=\"" + navItem + "\"><a class=\"" + t.NavLinkClasses() + " " + t.NavLinkActiveClasses() + "\" href=\"#\">Docs</a></li>\n")
		} else {
			wrappedBody.WriteString("        <li><a class=\"" + t.NavLinkClasses() + "\" href=\""+escapeHTML(hrefHome)+"\">Home</a></li>\n")
			wrappedBody.WriteString("        <li><a class=\"" + t.NavLinkClasses() + " " + t.NavLinkActiveClasses() + "\" href=\"#\">Docs</a></li>\n")
		}
		wrappedBody.WriteString("        </ul>\n")
		wrappedBody.WriteString("        " + t.SidebarToggleHTML(sidebarID))
		wrappedBody.WriteString("\n")
		wrappedBody.WriteString("      </div>\n")
		wrappedBody.WriteString("    </nav>\n")

		// Row: sidebar (offcanvas on small, sticky column on md+) + main
		wrappedBody.WriteString("    <div class=\"" + t.LayoutRowClasses() + " layout-wrapper\">\n")

		// Sidebar column — acts as offcanvas on <md, permanent column on >=md
		sidebarColClasses := t.SidebarColumnClasses()
		offcanvasClasses := t.SidebarOffcanvasClasses(sidebarID)
		if offcanvasClasses != "" {
			sidebarColClasses += " " + offcanvasClasses
		}
		wrappedBody.WriteString("      <div class=\"" + sidebarColClasses + "\" id=\"" + sidebarID + "\">\n")
		wrappedBody.WriteString("        <div class=\"" + t.SidebarClasses() + " sidebar-sticky-inner\">")
		wrappedBody.WriteString("\n")
		// Close button inside offcanvas (visible on mobile only) — placed inside the inner
		// div so it positions correctly relative to the sidebar background.
		wrappedBody.WriteString("          " + t.SidebarCloseButtonHTML(sidebarID))
		wrappedBody.WriteString("\n")
		headingUtility := t.SidebarHeadingUtilityClasses()
		if headingUtility != "" {
			headingUtility = " " + headingUtility
		}
		wrappedBody.WriteString("          <span class=\"" + t.SidebarHeadingClasses() + headingUtility + "\">Navigation</span>")
		wrappedBody.WriteString("\n")
		wrappedBody.WriteString("          <ul class=\"" + t.SidebarNavClasses() + "\">")
		wrappedBody.WriteString("\n")

		for _, p := range pages {
			activeClass := ""
			if p.Path == currentPage || normalizePath(p.Path) == normalizePath(currentPage) {
				activeClass = " " + t.SidebarActiveClass()
			}
			linkPath := p.Path
			wrappedBody.WriteString("            <li>\n")
			wrappedBody.WriteString("              <a class=\"" + t.SidebarLinkClasses() + activeClass + "\" href=\"" + linkPath + "\">" + escapeHTML(p.Title) + "</a>\n")
			wrappedBody.WriteString("            </li>\n")
		}

		wrappedBody.WriteString("          </ul>\n")
		wrappedBody.WriteString("        </div>\n")
		wrappedBody.WriteString("      </div>\n")

		// Main content column
		mainClasses := t.MainColumnClasses()
		if mainClasses != "" {
			wrappedBody.WriteString("      <main class=\"" + mainClasses + " main-scrollable\">\n")
		} else {
			wrappedBody.WriteString("      <main class=\"main-scrollable\">\n")
		}
		wrappedBody.WriteString("        <div class=\"content-scroll\">\n")
		wrappedBody.WriteString("          <div class=\"" + t.ContainerClass() + "\">\n")
		wrappedBody.WriteString(body)
		wrappedBody.WriteString("\n")
		wrappedBody.WriteString("          </div>\n")
		wrappedBody.WriteString("        </div>\n")
		wrappedBody.WriteString("      </main>\n")

		wrappedBody.WriteString("    </div>\n")
		wrappedBody.WriteString("  </div>\n")
	} else {
		// No sidebar — plain container as before
		wrappedBody.WriteString("  <div class=\"" + t.ContainerClass() + "\">")
		wrappedBody.WriteString("\n")
		wrappedBody.WriteString(body)
		wrappedBody.WriteString("\n")
		wrappedBody.WriteString("  </div>")
		wrappedBody.WriteString("\n")
	}

	return "<!DOCTYPE html>\n<html " + htmlAttrs + ">\n<head>\n" +
		"  <meta charset=\"UTF-8\">\n" +
		"  <meta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\">\n" +
		"  <title>"+displayTitle+"</title>\n" +
		headLinks.String() +
		customCSS(t, pages) +
		colourScript(t, colourScheme) +
		"</head>\n<body>\n" +
		wrappedBody.String() +
		jsScripts.String() +
		"</body>\n</html>\n"
}

// normalizePath collapses ../ segments so we can compare paths that may
// reference the same file via different relative spellings.
func normalizePath(p string) string {
	clean := filepath.Clean(p)
	return strings.ReplaceAll(clean, string(filepath.Separator), "/")
}

// ResolveTheme returns a concrete Theme for the given Target.
// If no theme has been implemented for the requested target, it returns an error.
// To add a new framework, implement the theme.Theme interface in internal/theme/
// and add a case here — no parser or renderer changes required.
func ResolveTheme(tgt target.Target) (theme.Theme, error) {
	switch tgt {
	case target.TargetBS6:
		return nil, fmt.Errorf("target %q is not yet implemented — add internal/theme/bootstrap6.go", tgt)
	default:
		return &theme.BS5{}, nil
	}
}

// ---------------------------------------------------------------------------
// Utilities
// ---------------------------------------------------------------------------

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	s = strings.ReplaceAll(s, "'", "&#39;")
	return s
}

func customCSS(t theme.Theme, pages []PageInfo) string {
	var css string
	if len(pages) > 0 {
		css = t.DocumentWithSidebarCSS()
	} else {
		css = t.SinglePageDocumentCSS()
	}
	if css != "" {
		return "\n" + css
	}
	return ""
}

func colourScript(t theme.Theme, scheme string) string {
	if script := t.DocumentColourScript(scheme); script != "" {
		return "\n" + script
	}
	return ""
}
