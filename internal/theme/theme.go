package theme

// Theme defines the CSS classes and structural templates a framework uses
// to render each Markdown AST node type.  Every method returns the class
// string(s) or template snippets needed; the renderer assembles the final HTML.
type Theme interface {
	// Document-level
	DocumentCSSLinks() []string
	DocumentJSLinks()  []string
	DocumentColourScript(scheme string) string // <script> for adaptive colour, or "" if none
	ContainerClass()   string

	// Headings — wrapped in a card-like structure
	HeadingCardClasses()       string
	HeadingHeaderClasses()     string
	HeadingLevelClasses(lvl int) string // extra classes on the <hN> itself

	// Paragraphs
	ParagraphClasses() string

	// Lists
	UnorderedListClasses()  string
	OrderedListClasses()    string
	ListItemClasses()       string

	// Code blocks
	CodeBlockWrapperOpen(lang string) string // multi-line opening block
	CodeBlockInnerPreClasses()     string    // classes on <pre> element
	CodeBlockInnerOpen()           string    // <pre><code ...>
	CodeBlockInnerClose()          string    // </code></pre>
	CodeBlockWrapperClose()        string    // closing </div>...

	// Inline code
	InlineCodeClasses() string

	// Blockquotes
	BlockquoteOpenTag()  string
	BlockquoteCloseTag() string
	BlockquoteParagraphClasses() string

	// Tables
	TableResponsiveWrapperOpen() string // may be "" if none
	TableResponsiveWrapperClose() string
	TableClasses()        string
	TheadClasses()        string
	ThClasses()           string

	// Sidebar navigation
	SidebarClasses()              string
	SidebarOffcanvasClasses(id string) string // extra classes for offcanvas wrapper; may be ""
	SidebarToggleHTML(id string)   string     // <button> markup that toggles the offcanvas
	SidebarNavClasses()            string
	SidebarLinkClasses()           string
	SidebarActiveClass()           string
	SidebarHeadingClasses()        string

	// Top navbar
	NavbarClasses()        string
	NavbarInnerClasses()   string // container inside the navbar (e.g. container-fluid)
	NavbarBrandClasses()   string
	NavbarBrandText()      string
	NavLinkClasses()         string
	NavLinkActiveClasses()   string
	NavListClasses()         string // classes on the <ul> (e.g. navbar-nav me-auto ...)
	NavItemClass()           string // class on each <li> in the navbar

	// Layout — document wrapper with sidebar
	LayoutRowClasses()         string // outer row wrapper (e.g. row g-0)
	SidebarColumnClasses()     string // column wrapper for sidebar (e.g. col-auto)
	MainColumnClasses()        string // main content column class (e.g. col)
	DocumentWithSidebarCSS()   string // <style> block for multi-page documents with sidebar layout
	SinglePageDocumentCSS()    string // <style> block for single-file documents (no sidebar)
	SidebarCloseButtonHTML(id string) string // <button> for close inside offcanvas
	SidebarHeadingUtilityClasses() string    // extra utility classes on heading span (e.g. d-lg-none)

	// Horizontal rule
	HRClasses() string

	// Inline elements
	BoldClasses()          string
	ItalicClasses()        string
	StrikethroughClasses() string
	LinkClasses()          string
	ImageFigureClasses()   string
	ImageClasses()         string
	ImageCaptionClasses()  string
}
