// Package markdown renders Pannier's guides: GitHub's heading anchors,
// tables, code with quiet highlighting and a copy button, images with
// their sizes, and links rewritten to the site or to GitHub. It also
// returns each guide's sections as plain text, for search.
package markdown

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Options say how a document's links and images are rewritten.
type Options struct {
	// Link returns where a link's destination leads, as written in the
	// Markdown (relative to the document's own place).
	Link func(dest string) string
	// Image returns an image's address and its size in pixels, or 0 when
	// unknown.
	Image func(dest string) (src string, width, height int)
}

// Heading is a heading of a document.
type Heading struct {
	Level    int
	ID, Text string
}

// Section is the text under a heading, for search: the document's first
// section, before any heading, has no ID.
type Section struct {
	ID, Title string
	Level     int
	// Text is the section's prose, Code its code blocks.
	Text, Code string
}

// Doc is a rendered document.
type Doc struct {
	// Title is the text of the first level-one heading, which is not in
	// HTML, since the page writes it itself.
	Title string
	// Lede is the first paragraph's plain text, for descriptions.
	Lede string
	// HTML is the document's body.
	HTML template.HTML
	// Headings are its level-two and level-three headings, for "On this
	// page"; Anchors every heading's ID, for checking links.
	Headings []Heading
	Anchors  []string
	Sections []Section
	// Links are every link's destination after rewriting.
	Links []string
}

// Render renders Markdown.
func Render(src []byte, opt Options) (*Doc, error) {
	doc := &Doc{}
	t := &transformer{opt: opt, doc: doc}
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(t, 100))),
		goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(&nodeRenderer{opt: opt}, 100))),
	)
	var buf bytes.Buffer
	if err := md.Convert(src, &buf); err != nil {
		return nil, err
	}
	doc.HTML = template.HTML(buf.String()) // #nosec G203 -- goldmark escapes text and drops raw HTML
	return doc, nil
}

// transformer gives headings their anchors, rewrites links and images,
// takes the title out, and collects the sections.
type transformer struct {
	opt Options
	doc *Doc
}

func (t *transformer) Transform(node *ast.Document, reader text.Reader, _ parser.Context) {
	src := reader.Source()
	var slugs Slugger
	var title ast.Node
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Heading:
			txt := PlainText(n, src)
			if n.Level == 1 && title == nil {
				title = n
				t.doc.Title = txt
				return ast.WalkSkipChildren, nil
			}
			id := slugs.Slug(txt)
			n.SetAttributeString("id", []byte(id))
			t.doc.Anchors = append(t.doc.Anchors, id)
			if n.Level == 2 || n.Level == 3 {
				t.doc.Headings = append(t.doc.Headings, Heading{Level: n.Level, ID: id, Text: txt})
			}
		case *ast.Link:
			if t.opt.Link != nil {
				n.Destination = []byte(t.opt.Link(string(n.Destination)))
			}
			t.doc.Links = append(t.doc.Links, string(n.Destination))
		case *ast.AutoLink:
			u := string(n.URL(src))
			if n.AutoLinkType == ast.AutoLinkEmail && !strings.HasPrefix(u, "mailto:") {
				u = "mailto:" + u
			}
			t.doc.Links = append(t.doc.Links, u)
		}
		return ast.WalkContinue, nil
	})
	if title != nil {
		if p, ok := title.NextSibling().(*ast.Paragraph); ok {
			p.SetAttributeString("class", []byte("lede"))
		}
		title.Parent().RemoveChild(title.Parent(), title)
	}
	for c := node.FirstChild(); c != nil; c = c.NextSibling() {
		if p, ok := c.(*ast.Paragraph); ok {
			t.doc.Lede = strings.Join(strings.Fields(PlainText(p, src)), " ")
			break
		}
	}
	t.sections(node, src)
}

// sections splits the document's text at its level-two and level-three
// headings; deeper headings stay in their section, as text.
func (t *transformer) sections(node *ast.Document, src []byte) {
	cur := Section{}
	var prose, code strings.Builder
	push := func() {
		cur.Text = strings.Join(strings.Fields(prose.String()), " ")
		cur.Code = strings.TrimSpace(code.String())
		if cur.Text != "" || cur.Code != "" || cur.ID != "" {
			t.doc.Sections = append(t.doc.Sections, cur)
		}
		prose.Reset()
		code.Reset()
	}
	for c := node.FirstChild(); c != nil; c = c.NextSibling() {
		if h, ok := c.(*ast.Heading); ok && (h.Level == 2 || h.Level == 3) {
			push()
			id, _ := h.AttributeString("id")
			idb, _ := id.([]byte)
			cur = Section{ID: string(idb), Title: PlainText(h, src), Level: h.Level}
			continue
		}
		switch c := c.(type) {
		case *ast.FencedCodeBlock, *ast.CodeBlock:
			lines := c.Lines()
			for i := 0; i < lines.Len(); i++ {
				seg := lines.At(i)
				code.Write(seg.Value(src))
			}
			code.WriteByte('\n')
		default:
			prose.WriteString(PlainText(c, src))
			prose.WriteString("\n")
		}
	}
	push()
}

// PlainText returns a node's text without its markup.
func PlainText(n ast.Node, src []byte) string {
	var b strings.Builder
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			switch c := c.(type) {
			case *ast.Text:
				b.Write(c.Segment.Value(src))
				if c.SoftLineBreak() || c.HardLineBreak() {
					b.WriteByte(' ')
				}
			case *ast.String:
				b.Write(c.Value)
			case *ast.AutoLink:
				b.Write(c.Label(src))
			case *ast.FencedCodeBlock, *ast.CodeBlock:
				// Code blocks are not prose.
			default:
				walk(c)
				if c.Type() == ast.TypeBlock {
					b.WriteByte(' ')
				}
			}
		}
	}
	if t, ok := n.(*ast.Text); ok {
		return string(t.Segment.Value(src))
	}
	walk(n)
	return strings.TrimSpace(b.String())
}

// nodeRenderer writes headings with a link to themselves, code blocks as
// figures with a copy button, tables in a scrolling region, and images
// with their sizes.
type nodeRenderer struct {
	opt    Options
	tables int
}

func (r *nodeRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindHeading, r.heading)
	reg.Register(ast.KindFencedCodeBlock, r.code)
	reg.Register(ast.KindCodeBlock, r.code)
	reg.Register(east.KindTable, r.table)
	reg.Register(ast.KindImage, r.image)
}

func (r *nodeRenderer) heading(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	n := node.(*ast.Heading)
	v, _ := n.AttributeString("id")
	id, _ := v.([]byte)
	if entering {
		fmt.Fprintf(w, `<h%d id="%s">`, n.Level, html.EscapeString(string(id)))
		return ast.WalkContinue, nil
	}
	fmt.Fprintf(w, ` <a class="anchor" href="#%s" aria-label="Link to this section">#</a></h%d>`+"\n", html.EscapeString(string(id)), n.Level)
	return ast.WalkContinue, nil
}

// Languages are the names code blocks show above them.
var Languages = map[string]string{
	"go": "Go", "sh": "Shell", "bash": "Shell", "shell": "Shell", "console": "Shell", "json": "JSON",
	"html": "HTML", "js": "JavaScript", "jsx": "JSX", "ts": "TypeScript", "tsx": "TSX", "yaml": "YAML",
	"yml": "YAML", "sql": "SQL", "http": "HTTP", "dockerfile": "Dockerfile", "": "Text",
}

// CopyIcon is the copy button's picture.
const CopyIcon = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="12" height="12" rx="2"/><path d="M5 15V5a2 2 0 0 1 2-2h10"/></svg>`

// CodeFigure writes code as the figure the site shows it in, with a
// heading naming its language and a copy button that appears with
// JavaScript.
func CodeFigure(code, lang, label string) string {
	if label == "" {
		label = Languages[strings.ToLower(lang)]
		if label == "" {
			label = lang
		}
	}
	var b strings.Builder
	b.WriteString(`<figure class="code"><figcaption class="code-head"><span>`)
	b.WriteString(html.EscapeString(label))
	b.WriteString(`</span><button class="copy" type="button" hidden>` + CopyIcon + `<span>Copy</span><span class="visually-hidden"> the code</span></button></figcaption><pre tabindex="0"><code>`)
	b.WriteString(Highlight(strings.TrimRight(code, "\n"), lang))
	b.WriteString("</code></pre></figure>\n")
	return b.String()
}

func (r *nodeRenderer) code(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	lang := ""
	if f, ok := node.(*ast.FencedCodeBlock); ok {
		lang = string(f.Language(src))
	}
	var code strings.Builder
	lines := node.Lines()
	for i := 0; i < lines.Len(); i++ {
		seg := lines.At(i)
		code.Write(seg.Value(src))
	}
	_, _ = w.WriteString(CodeFigure(code.String(), lang, ""))
	return ast.WalkSkipChildren, nil
}

func (r *nodeRenderer) table(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</table></div>\n")
		return ast.WalkContinue, nil
	}
	r.tables++
	label := fmt.Sprintf("Table %d", r.tables)
	for p := node.PreviousSibling(); p != nil; p = p.PreviousSibling() {
		if h, ok := p.(*ast.Heading); ok {
			label = fmt.Sprintf("Table %d, under “%s”", r.tables, PlainText(h, src))
			break
		}
	}
	fmt.Fprintf(w, `<div class="table-wrap" tabindex="0" role="region" aria-label="%s"><table>`+"\n", html.EscapeString(label))
	return ast.WalkContinue, nil
}

func (r *nodeRenderer) image(w util.BufWriter, src []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.Image)
	dest, width, height := string(n.Destination), 0, 0
	if r.opt.Image != nil {
		dest, width, height = r.opt.Image(dest)
	}
	fmt.Fprintf(w, `<img src="%s" alt="%s"`, html.EscapeString(dest), html.EscapeString(PlainText(n, src)))
	if width > 0 && height > 0 {
		fmt.Fprintf(w, ` width="%d" height="%d"`, width, height)
	}
	_, _ = w.WriteString(` loading="lazy" decoding="async">`)
	return ast.WalkSkipChildren, nil
}
