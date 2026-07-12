package theme

import "fmt"

// BS5 implements the Theme interface for Bootstrap 5.
type BS5 struct{}

var _ Theme = (*BS5)(nil)

func (b *BS5) DocumentCSSLinks() []string {
	return []string{
		"https://cdn.jsdelivr.net/npm/bootstrap@5.3.8/dist/css/bootstrap.min.css",
		"https://cdn.jsdelivr.net/npm/bootstrap-icons@1.13.1/font/bootstrap-icons.min.css",
	}
}
func (b *BS5) DocumentJSLinks() []string {
	return []string{
		"https://cdn.jsdelivr.net/npm/bootstrap@5.3.8/dist/js/bootstrap.bundle.min.js",
	}
}
func (b *BS5) ContainerClass() string       { return "container-lg py-4 px-3" }

func (b *BS5) HeadingCardClasses() string    { return "" }
func (b *BS5) HeadingHeaderClasses() string  { return "" }
func (b *BS5) HeadingLevelClasses(lvl int) string {
	switch {
	case lvl <= 1:
		return "mb-3 fw-bold"
	case lvl <= 2:
		return "mb-2 fw-semibold"
	default:
		return "mb-2 fw-medium"
	}
}

func (b *BS5) ParagraphClasses() string      { return "mb-2 lh-lg" }

func (b *BS5) UnorderedListClasses() string  { return "list-group mb-3" }
func (b *BS5) OrderedListClasses() string    { return "list-group list-group-numbered mb-3" }
func (b *BS5) ListItemClasses() string       { return "list-group-item" }

func (b *BS5) CodeBlockWrapperOpen(lang string) string {
	return fmt.Sprintf(
		"<div class=\"card bg-body-tertiary mb-3 shadow-sm\">\n"+
			"  <div class=\"card-header d-flex justify-content-between align-items-center bg-body-secondary\">\n"+
			"    <span class=\"badge rounded-pill bg-primary\">%s</span>\n"+
			"    <button class=\"btn btn-sm btn-outline-secondary copy-code-btn\" title=\"Copy code\">\n"+
			"      <i class=\"bi bi-clipboard\"></i> Copy\n"+
			"    </button>\n"+
			"  </div>\n"+
			"  <div class=\"card-body p-0\">", lang)
}
func (b *BS5) CodeBlockInnerOpen() string   { return "" /* rendered by caller with language class */ }
func (b *BS5) CodeBlockInnerClose() string  { return "</code></pre>" }
func (b *BS5) CodeBlockInnerPreClasses() string { return "mb-0" }
func (b *BS5) CodeBlockWrapperClose() string {
	return "\n  </div>\n</div>"
}

func (b *BS5) InlineCodeClasses() string   { return "bg-body-tertiary rounded px-1 py-0 font-monospace" }

func (b *BS5) DocumentColourScript(scheme string) string {
	if scheme != "adaptive" {
		return ""
	}
	return `<script>
(function() {
  function applyScheme(media) {
    document.documentElement.setAttribute('data-bs-theme', media.matches ? 'dark' : 'light');
  }
  var mql = window.matchMedia('(prefers-color-scheme: dark)');
  applyScheme(mql);
  mql.addEventListener('change', applyScheme);
})();
</script>`
}

func (b *BS5) BlockquoteOpenTag() string    { return `<blockquote class="blockquote border-start border-primary border-4 ps-3 mb-3">` }
func (b *BS5) BlockquoteCloseTag() string  { return `</blockquote>` }
func (b *BS5) BlockquoteParagraphClasses() string { return "" /* inherit paragraph classes */ }

func (b *BS5) TableResponsiveWrapperOpen() string  { return "" }
func (b *BS5) TableResponsiveWrapperClose() string { return "" }
func (b *BS5) TableClasses() string                { return "table table-striped table-hover table-bordered align-middle mb-3" }
func (b *BS5) TheadClasses() string                { return "" }
func (b *BS5) ThClasses() string                   { return "text-nowrap" }

func (b *BS5) HRClasses() string                   { return "my-4" }

func (b *BS5) BoldClasses() string                 { return "fw-bold text-body-emphasis" }
func (b *BS5) ItalicClasses() string               { return "text-body-secondary fst-italic" }
func (b *BS5) StrikethroughClasses() string        { return "text-decoration-line-through text-muted" }
func (b *BS5) LinkClasses() string                 { return "link-offset-2 link-underline link-underline-opacity-0 hover-link-underline-opacity-100" }
func (b *BS5) ImageFigureClasses() string          { return "figure mx-auto mb-3" }
func (b *BS5) ImageClasses() string               { return "figure-img img-fluid rounded shadow-sm" }
func (b *BS5) ImageCaptionClasses() string        { return "figure-caption text-center" }

func (b *BS5) SidebarClasses()        string       { return "d-flex flex-column flex-shrink-0 p-3 bg-body-tertiary min-vh-100 border-end" }
func (b *BS5) SidebarOffcanvasClasses(string) string { return "offcanvas-md offcanvas-start" }
func (b *BS5) SidebarToggleHTML(id string) string {
	return `<button class="btn btn-outline-primary d-md-none ms-2" type="button" data-bs-toggle="offcanvas" data-bs-target="#` + id + `" aria-controls="` + id + `"><i class="bi bi-list"></i></button>`
}
func (b *BS5) SidebarNavClasses()     string       { return "nav nav-pills flex-column" }
func (b *BS5) SidebarLinkClasses()    string       { return "nav-link link-body-emphasis font-weight-semibold" }
func (b *BS5) SidebarActiveClass()    string       { return "active" }
func (b *BS5) SidebarHeadingClasses() string       { return "fs-6 fw-bold mb-3 text-body-emphasis" }

func (b *BS5) NavbarClasses()          string      { return "navbar navbar-expand-lg bg-body-tertiary border-bottom" }
func (b *BS5) NavbarInnerClasses()     string      { return "container-fluid" }
func (b *BS5) NavbarBrandClasses()     string      { return "navbar-brand d-none d-lg-block" }
func (b *BS5) NavbarBrandText()        string      { return "md2html" }
func (b *BS5) NavLinkClasses()         string      { return "nav-link" }
func (b *BS5) NavLinkActiveClasses()   string      { return "active" }
func (b *BS5) NavListClasses()         string      { return "navbar-nav me-auto flex-row gap-3 align-items-center" }
func (b *BS5) NavItemClass()           string      { return "nav-item" }

func (b *BS5) LayoutRowClasses()             string { return "row g-0" }
func (b *BS5) SidebarColumnClasses()         string { return "col-auto" }
func (b *BS5) MainColumnClasses()            string { return "col" }
func (b *BS5) SidebarCloseButtonHTML(id string) string {
	return `<button type="button" class="btn-close d-md-none float-end me-2 mt-1" data-bs-dismiss="offcanvas" data-bs-target="#` + id + `" aria-label="Close"></button>`
}
func (b *BS5) SidebarHeadingUtilityClasses() string { return "d-lg-none" }

func (b *BS5) DocumentWithSidebarCSS() string {
	return `<style>
  html, body {
    margin: 0;
    padding: 0;
    height: 100%;
    overflow: hidden;
  }
  .page-root {
    display: flex;
    flex-direction: column;
    height: 100%;
  }
  .top-navbar {
    flex-shrink: 0 !important;
  }
  .layout-wrapper {
    flex: 1 1 auto;
    display: flex !important;
    flex-wrap: nowrap !important;
    min-height: 0;
    overflow: hidden;
  }
  .sidebar-sticky-inner {
    height: 100% !important;
    min-height: 0 !important;
    max-height: 100% !important;
    overflow-y: auto !important;
    overflow-x: hidden;
  }
  .main-scrollable {
    flex: 1 1 auto;
    min-height: 0;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }
  .content-scroll {
    flex: 1 1 auto;
    min-height: 0;
    overflow-y: auto !important;
    overflow-x: hidden;
  }
  @media (max-width: 767.98px) {
    html, body { overflow: auto !important; }
    .layout-wrapper { display: block !important; min-height: 0; overflow: visible; }
    .sidebar-sticky-inner { height: auto !important; max-height: none !important; overflow: visible !important; }
    .main-scrollable { min-height: 0; overflow: visible; display: block; }
    .content-scroll { min-height: 0; overflow: visible !important; }
  }
</style>`
}

func (b *BS5) SinglePageDocumentCSS() string { return "" }
