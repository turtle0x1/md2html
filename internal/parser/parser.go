package parser

import "strings"

// ---------------------------------------------------------------------------
// Markdown AST — minimal but covers the elements that map well to frameworks
// ---------------------------------------------------------------------------

type NodeType int

const (
	NodeDocument NodeType = iota
	NodeHeading
	NodeParagraph
	NodeList       // ordered or unordered
	NodeListItem
	NodeCodeBlock
	NodeBlockquote
	NodeTable
	NodeTableRow
	NodeTableCell
	NodeHorizontalRule
)

type Node struct {
	Type     NodeType
	Level    int      // heading level
	Ordered  bool     // for NodeList
	Language string   // for code block fence language
	Lines    []string // raw lines inside code blocks
	Children []*Node

	// Parsed inline elements (for headings, paragraphs, list items)
	Inline []InlineElement
}

// InlineElement represents a single inline token.
type InlineElement interface {
	isInline()
}

type TextInline struct{ Value string }
type BoldInline struct{ Children []InlineElement }
type ItalicInline struct{ Children []InlineElement }
type CodeInline struct{ Value string }
type LinkInline struct{ Dest string; Title string; Children []InlineElement }
type ImageInline struct{ Src string; Alt string }
type StrikethroughInline struct{ Children []InlineElement }

func (TextInline) isInline()              {}
func (BoldInline) isInline()              {}
func (ItalicInline) isInline()            {}
func (CodeInline) isInline()              {}
func (LinkInline) isInline()              {}
func (ImageInline) isInline()             {}
func (StrikethroughInline) isInline()     {}

// ---------------------------------------------------------------------------
// Block-level parser
// ---------------------------------------------------------------------------

func ParseMarkdown(input []byte) *Node {
	lines := strings.Split(string(input), "\n")
	doc := &Node{Type: NodeDocument}
	parseBlocks(doc, lines, 0)
	return doc
}

func parseBlocks(parent *Node, lines []string, start int) int {
	i := start
	for i < len(lines) {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if trimmed == "" {
			i++
			continue
		}

		if h := tryParseHeading(trimmed); h != nil {
			parent.Children = append(parent.Children, h)
			i++
			continue
		}
		if fb := tryParseFence(lines, i); fb != nil {
			parent.Children = append(parent.Children, fb.node)
			i = fb.end
			continue
		}
		if bq := tryParseBlockquote(lines, i); bq != nil {
			parent.Children = append(parent.Children, bq.node)
			i = bq.end
			continue
		}
		if tbl := tryParseTable(lines, i); tbl != nil {
			parent.Children = append(parent.Children, tbl.node)
			i = tbl.end
			continue
		}
		if tryParseHR(trimmed) {
			parent.Children = append(parent.Children, &Node{Type: NodeHorizontalRule})
			i++
			continue
		}
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") || strings.HasPrefix(trimmed, "+ ") {
			listNode, endIdx := parseList(lines, i, false)
			parent.Children = append(parent.Children, listNode)
			i = endIdx
			continue
		}
		if match, num := tryParseOrderedListStart(trimmed); match {
			_ = num
			listNode, endIdx := parseList(lines, i, true)
			parent.Children = append(parent.Children, listNode)
			i = endIdx
			continue
		}
		if p := tryParseParagraph(lines, i); p != nil {
			parent.Children = append(parent.Children, p.node)
			i = p.end
			continue
		}
		p := &Node{Type: NodeParagraph}
		p.Inline = parseInline(trimmed)
		parent.Children = append(parent.Children, p)
		i++
	}
	return i
}

func tryParseHeading(s string) *Node {
	runes := []rune(s)
	count := 0
	for count < len(runes) && runes[count] == '#' {
		count++
	}
	if count >= 1 && count <= 6 {
		if count == len(runes) || runes[count] == ' ' {
			text := strings.TrimPrefix(s, strings.Repeat("#", count))
			text = strings.TrimSpace(text)
			text = strings.TrimRightFunc(text, func(r rune) bool { return r == '#' || r == ' '; })
			node := &Node{Type: NodeHeading, Level: count}
			node.Inline = parseInline(text)
			return node
		}
	}
	return nil
}

type fenceResult struct {
	node *Node
	end  int
}

func tryParseFence(lines []string, start int) *fenceResult {
	trimmed := strings.TrimSpace(lines[start])
	if len(trimmed) < 3 || trimmed[0] != '`' {
		return nil
	}
	fenceChar := trimmed[0]
	fenceLen := 0
	for fenceLen < len(trimmed) && trimmed[fenceLen] == fenceChar {
		fenceLen++
	}
	if fenceLen < 3 {
		return nil
	}
	lang := strings.TrimSpace(trimmed[fenceLen:])

	node := &Node{Type: NodeCodeBlock, Language: lang}
	var blockLines []string
	for i := start + 1; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if t == "" {
			blockLines = append(blockLines, "")
			continue
		}
		fenceStr := string(fenceChar) + string(fenceChar) + string(fenceChar)
		if strings.HasPrefix(t, fenceStr) && strings.TrimRightFunc(t, func(r rune) bool { return r == rune(fenceChar) || r == ' '; }) == "" {
			node.Lines = blockLines
			return &fenceResult{node: node, end: i + 1}
		}
		blockLines = append(blockLines, lines[i])
	}
	node.Lines = blockLines
	return &fenceResult{node: node, end: len(lines)}
}

type bqResult struct {
	node *Node
	end  int
}

func tryParseBlockquote(lines []string, start int) *bqResult {
	trimmed := strings.TrimSpace(lines[start])
	if !strings.HasPrefix(trimmed, "> ") && trimmed != ">" {
		return nil
	}
	var contentLines []string
	i := start
	for i < len(lines) {
		t := strings.TrimSpace(lines[i])
		if t == "" {
			i++
			continue
		}
		if strings.HasPrefix(t, "> ") {
			contentLines = append(contentLines, t[2:])
			i++
		} else if t == ">" {
			contentLines = append(contentLines, "")
			i++
		} else {
			break
		}
	}
	doc := ParseMarkdown([]byte(strings.Join(contentLines, "\n")))
	node := &Node{Type: NodeBlockquote, Children: doc.Children}
	return &bqResult{node: node, end: i}
}

type tableResult struct {
	node *Node
	end  int
}

func tryParseTable(lines []string, start int) *tableResult {
	i := start
	rows := [][]string{}
	for i < len(lines) {
		t := strings.TrimSpace(lines[i])
		if t == "" || !strings.Contains(t, "|") {
			break
		}
		cells := parseTableRowCells(t)
		rows = append(rows, cells)
		i++
	}
	if len(rows) < 2 {
		return nil
	}
	sep := rows[1]
	isSep := true
	for _, c := range sep {
		cleaned := strings.ReplaceAll(strings.TrimSpace(c), "-", "")
		cleaned = strings.ReplaceAll(cleaned, ":", "")
		if cleaned != "" {
			isSep = false
			break
		}
	}
	if !isSep {
		return nil
	}

	tableNode := &Node{Type: NodeTable}
	headerRow := &Node{Type: NodeTableRow}
	for _, cell := range rows[0] {
		cellNode := &Node{Type: NodeTableCell}
		cellNode.Inline = parseInline(strings.TrimSpace(cell))
		headerRow.Children = append(headerRow.Children, cellNode)
	}
	tableNode.Children = append(tableNode.Children, headerRow)

	for _, row := range rows[2:] {
		bodyRow := &Node{Type: NodeTableRow}
		for _, cell := range row {
			cellNode := &Node{Type: NodeTableCell}
			cellNode.Inline = parseInline(strings.TrimSpace(cell))
			bodyRow.Children = append(bodyRow.Children, cellNode)
		}
		tableNode.Children = append(tableNode.Children, bodyRow)
	}

	return &tableResult{node: tableNode, end: i}
}

func parseTableRowCells(line string) []string {
	trimmed := strings.Trim(line, "| \t")
	cells := strings.Split(trimmed, "|")
	result := make([]string, 0, len(cells))
	for _, c := range cells {
		result = append(result, strings.TrimSpace(c))
	}
	return result
}

func tryParseHR(s string) bool {
	cleaned := strings.ReplaceAll(s, " ", "")
	cleaned = strings.ReplaceAll(cleaned, "\t", "")
	if len(cleaned) < 3 {
		return false
	}
	first := rune(cleaned[0])
	if first != '-' && first != '*' && first != '_' {
		return false
	}
	for _, r := range cleaned {
		if r != first {
			return false
		}
	}
	return true
}

func tryParseOrderedListStart(s string) (bool, int) {
	for i, r := range s {
		if r >= '0' && r <= '9' {
			continue
		}
		if (r == '.' || r == ')') && i+1 < len(s) && s[i+1] == ' ' {
			return true, i
		}
		return false, 0
	}
	return false, 0
}

type paraResult struct {
	node *Node
	end  int
}

func tryParseParagraph(lines []string, start int) *paraResult {
	var paraLines []string
	i := start
	for i < len(lines) {
		t := strings.TrimSpace(lines[i])
		if t == "" {
			if i > start {
				break
			}
			i++
			continue
		}
		if isBlockStarter(t) {
			break
		}
		paraLines = append(paraLines, lines[i])
		i++
	}
	if len(paraLines) == 0 {
		return nil
	}
	text := strings.Join(paraLines, " ")
	node := &Node{Type: NodeParagraph}
	node.Inline = parseInline(text)
	return &paraResult{node: node, end: i}
}

func isBlockStarter(s string) bool {
	if strings.HasPrefix(s, "# ") || strings.HasPrefix(s, "##") {
		return true
	}
	if strings.HasPrefix(s, "> ") || s == ">" {
		return true
	}
	if strings.HasPrefix(s, "```") || strings.HasPrefix(s, "~~~") {
		return true
	}
	if s == "* " || (len(s) > 1 && s[0] == '*' && s[1] == ' ') {
		return true
	}
	if strings.HasPrefix(s, "- ") || strings.HasPrefix(s, "+ ") {
		return true
	}
	if match, _ := tryParseOrderedListStart(s); match {
		return true
	}
	if tryParseHR(s) {
		return true
	}
	if strings.Contains(s, "|") && strings.HasPrefix(strings.TrimSpace(s), "|") {
		return true
	}
	return false
}

func parseList(lines []string, start int, ordered bool) (*Node, int) {
	listNode := &Node{Type: NodeList, Ordered: ordered}
	i := start
	for i < len(lines) {
		t := strings.TrimSpace(lines[i])
		if t == "" {
			i++
			continue
		}
		var content string
		if ordered {
			match, pos := tryParseOrderedListStart(t)
			if !match {
				break
			}
			content = strings.TrimSpace(t[pos+2:])
		} else {
			for _, prefix := range []string{"- ", "* ", "+ "} {
				if strings.HasPrefix(t, prefix) {
					content = strings.TrimSpace(t[len(prefix):])
					break
				}
			}
			if content == "" {
				break
			}
		}
		item := &Node{Type: NodeListItem}
		item.Inline = parseInline(content)
		listNode.Children = append(listNode.Children, item)
		i++
	}
	return listNode, i
}

// ---------------------------------------------------------------------------
// Inline parser
// ---------------------------------------------------------------------------

func parseInline(input string) []InlineElement {
	pos := 0
	result := []InlineElement{}

	for pos < len(input) {
		rest := input[pos:]

		if rest[0] == '`' {
			end := strings.Index(rest[1:], "`")
			if end != -1 {
				result = append(result, CodeInline{Value: rest[1 : end+1]})
				pos += end + 2
				continue
			}
		}
		if strings.HasPrefix(rest, "![") {
			if img, consumed := tryParseImage(rest); img != nil {
				result = append(result, img)
				pos += consumed
				continue
			}
		}
		if rest[0] == '[' {
			if link, consumed := tryParseLink(rest); link != nil {
				result = append(result, link)
				pos += consumed
				continue
			}
		}
		if len(rest) >= 2 && ((rest[0] == '*' && rest[1] == '*') || (rest[0] == '_' && rest[1] == '_')) {
			ch := rest[0]
			end := findClosingMarker(rest[2:], ch)
			if end != -1 {
				result = append(result, BoldInline{Children: parseInline(rest[2 : 2+end])})
				pos += 2 + end + 2
				continue
			}
		}
		if len(rest) >= 2 && rest[0] == '~' && rest[1] == '~' {
			end := strings.Index(rest[2:], "~~")
			if end != -1 {
				result = append(result, StrikethroughInline{Children: parseInline(rest[2 : 2+end])})
				pos += 2 + end + 2
				continue
			}
		}
		if (rest[0] == '*' || rest[0] == '_') && len(rest) > 1 && rest[1] != '*' && rest[1] != '_' {
			ch := rest[0]
			end := strings.IndexByte(rest[1:], ch)
			if end != -1 && end > 0 {
				result = append(result, ItalicInline{Children: parseInline(rest[1 : 1+end])})
				pos += 1 + end + 1
				continue
			}
		}
		nextSpecial := findNextSpecial(rest, 1)
		if nextSpecial == -1 {
			result = append(result, TextInline{Value: rest})
			pos = len(input)
		} else {
			result = append(result, TextInline{Value: rest[:nextSpecial]})
			pos += nextSpecial
		}
	}
	return result
}

func tryParseImage(s string) (*ImageInline, int) {
	if !strings.HasPrefix(s, "![") {
		return nil, 0
	}
	bracketEnd := strings.Index(s, "](")
	if bracketEnd == -1 {
		return nil, 0
	}
	alt := s[2:bracketEnd]
	parenEnd := strings.Index(s[bracketEnd+2:], ")")
	if parenEnd == -1 {
		return nil, 0
	}
	src := s[bracketEnd+2 : bracketEnd+2+parenEnd]
	return &ImageInline{Src: src, Alt: alt}, bracketEnd + 2 + parenEnd + 1
}

func tryParseLink(s string) (*LinkInline, int) {
	if s[0] != '[' {
		return nil, 0
	}
	bracketEnd := strings.Index(s, "](")
	if bracketEnd == -1 {
		return nil, 0
	}
	textInline := parseInline(s[1:bracketEnd])
	parenEnd := strings.Index(s[bracketEnd+2:], ")")
	if parenEnd == -1 {
		return nil, 0
	}
	dest := s[bracketEnd+2 : bracketEnd+2+parenEnd]
	return &LinkInline{Dest: dest, Children: textInline}, bracketEnd + 2 + parenEnd + 1
}

func findClosingMarker(s string, ch byte) int {
	end := strings.IndexByte(s, ch)
	if end == -1 {
		return -1
	}
	if end+1 < len(s) && s[end] == ch && s[end+1] == ch {
		return end
	}
	return -1
}

func findNextSpecial(s string, startPos int) int {
	specialChars := []byte{'*', '_', '~', '[', ']', '`', '!', '('}
	minPos := -1
	for _, ch := range specialChars {
		pos := strings.IndexByte(s[startPos:], ch)
		if pos != -1 {
			pos += startPos
			if minPos == -1 || pos < minPos {
				minPos = pos
			}
		}
	}
	return minPos
}

// ---------------------------------------------------------------------------
// Utilities
// ---------------------------------------------------------------------------

func EscapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	s = strings.ReplaceAll(s, "'", "&#39;")
	return s
}
