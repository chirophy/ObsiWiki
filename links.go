package main

import (
	"bytes"
	"fmt"
	"io"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Parse wiki syntax before ordinary Markdown links, but never inside code.
type wikiParser struct{}

func (wikiParser) Trigger() []byte { return []byte{'[', '!'} }
func (wikiParser) Parse(_ ast.Node, r text.Reader, _ parser.Context) ast.Node {
	line, _ := r.PeekLine()
	offset := 0
	if bytes.HasPrefix(line, []byte("!")) {
		offset = 1
	}
	if !bytes.HasPrefix(line[offset:], []byte("[[")) {
		return nil
	}
	start := offset + 2
	end := bytes.IndexByte(line[start:], ']') + start
	if end <= start || end+1 >= len(line) || line[end+1] != ']' {
		return nil
	}
	target, label, hasLabel := bytes.Cut(line[start:end], []byte("|"))
	node := ast.NewLink()
	node.Destination = target
	node.SetAttributeString("wiki", true)
	display := label
	if !hasLabel {
		name, heading, _ := bytes.Cut(target, []byte("#"))
		if i := bytes.LastIndexByte(name, '/'); i >= 0 {
			name = name[i+1:]
		}
		if len(name) > 0 {
			display = name
		} else {
			display = heading
		}
	}
	if len(display) > 0 {
		node.AppendChild(node, ast.NewString(display))
	}
	r.Advance(end + 2)
	return node
}

// The reader treats HTML as text, including Markdown in imported Notion asides.
var markdownLinks = func() parser.Parser {
	blocks := parser.DefaultBlockParsers()
	filtered := blocks[:0]
	for _, block := range blocks {
		if block.Value != parser.NewHTMLBlockParser() {
			filtered = append(filtered, block)
		}
	}
	p := parser.NewParser(parser.WithBlockParsers(filtered...),
		parser.WithInlineParsers(parser.DefaultInlineParsers()...),
		parser.WithInlineParsers(util.Prioritized(wikiParser{}, 150)),
		parser.WithParagraphTransformers(parser.DefaultParagraphTransformers()...))
	return goldmark.New(goldmark.WithParser(p), goldmark.WithExtensions(extension.Linkify)).Parser()
}()

type reference struct {
	raw         string
	wiki, image bool
}
type documentLinks struct {
	refs     []reference
	headings map[string]bool
	tags     []string
}

func isTagBoundary(r rune) bool {
	return !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '/' || r == '#' || r == '&')
}

func isTagChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' || r == '/'
}

func scanInlineTags(src []byte, seg text.Segment, out *[]string) {
	chunk := src[seg.Start:seg.Stop]
	for i := 0; i < len(chunk); {
		if chunk[i] != '#' {
			_, sz := utf8.DecodeRune(chunk[i:])
			i += sz
			continue
		}
		abs := seg.Start + i
		if abs > 0 {
			prev, _ := utf8.DecodeLastRune(src[:abs])
			if !isTagBoundary(prev) {
				i++
				continue
			}
		}
		j := i + 1
		hasNonDigit := false
		for j < len(chunk) {
			r, sz := utf8.DecodeRune(chunk[j:])
			if !isTagChar(r) {
				break
			}
			if !unicode.IsDigit(r) {
				hasNonDigit = true
			}
			j += sz
		}
		tag := strings.Trim(string(chunk[i+1:j]), "/")
		if tag != "" && hasNonDigit {
			*out = append(*out, tag)
		}
		i = j
	}
}

func headingID(s string) string { return strings.Join(strings.Fields(s), "-") }
func headingText(n ast.Node, src []byte) string {
	var b strings.Builder
	ast.Walk(n, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := node.(type) {
		case *ast.Text:
			b.Write(t.Segment.Value(src))
		case *ast.String:
			b.Write(t.Value)
		case *ast.CodeSpan:
			for c := t.FirstChild(); c != nil; c = c.NextSibling() {
				if txt, ok := c.(*ast.Text); ok {
					b.Write(txt.Segment.Value(src))
				}
			}
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}
func extractLinks(body string) documentLinks {
	src := []byte(body)
	tree := markdownLinks.Parse(text.NewReader(src))
	doc := documentLinks{headings: map[string]bool{}}
	counts := map[string]int{}
	ast.Walk(tree, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := node.(type) {
		case *ast.CodeBlock, *ast.FencedCodeBlock, *ast.CodeSpan:
			return ast.WalkSkipChildren, nil
		case *ast.Link:
			_, wiki := n.AttributeString("wiki")
			doc.refs = append(doc.refs, reference{raw: string(n.Destination), wiki: wiki})
			return ast.WalkSkipChildren, nil
		case *ast.Image:
			doc.refs = append(doc.refs, reference{raw: string(n.Destination), image: true})
			return ast.WalkSkipChildren, nil
		case *ast.AutoLink:
			doc.refs = append(doc.refs, reference{raw: string(n.URL(src))})
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			scanInlineTags(src, n.Segment, &doc.tags)
		case *ast.Heading:
			id := headingID(headingText(n, src))
			count := counts[id]
			counts[id]++
			if count > 0 {
				id = fmt.Sprintf("%s-%d", id, count)
			}
			doc.headings[id] = true
		}
		return ast.WalkContinue, nil
	})
	return doc
}

// Match render.js: relative path, exact vault path, then unique suffix.
type linkLookup map[string]string

func (lookup linkLookup) add(k string) {
	for suffix := strings.ToLower(k); suffix != ""; {
		if _, exists := lookup[suffix]; exists {
			lookup[suffix] = ""
		} else {
			lookup[suffix] = k
		}
		_, suffix, _ = strings.Cut(suffix, "/")
	}
}
func (x *Index) resolveFile(lookup linkLookup, from, name string) (string, bool) {
	if name == "" {
		return from, false
	}
	k := strings.TrimLeft(strings.TrimSpace(name), "/")
	if !imageFile(k) && !strings.HasSuffix(strings.ToLower(k), ".md") {
		k += ".md"
	}
	exists := func(s string) bool { _, ok := x.files[s]; return x.notes[s] != nil || ok && imageFile(s) }
	if rel := path.Join(path.Dir(from), k); !strings.HasPrefix(name, "/") && exists(rel) {
		return rel, false
	}
	if exists(k) {
		return k, false
	}
	key, ok := lookup[strings.ToLower(k)]
	return key, ok && key == ""
}

type finding struct{ kind, source, target string }

func (x *Index) warn(kind, source, target string) {
	x.findings = append(x.findings, finding{kind, source, target})
}

var notionHost = regexp.MustCompile("(^|[.])notion[.](so|site|com)$")

func (x *Index) resolveReference(lookup linkLookup, from string, r reference) (key, fragment string) {
	name, fragment, _ := strings.Cut(r.raw, "#")
	if !r.wiki {
		u, err := url.Parse(r.raw)
		if err != nil {
			x.warn("地址格式异常", from, r.raw)
			return "", ""
		}
		if u.IsAbs() || u.Host != "" {
			if notionHost.MatchString(strings.ToLower(u.Hostname())) {
				x.warn("Notion 待迁移", from, u.Hostname()+u.EscapedPath())
			}
			return "", ""
		}
		name, fragment = u.Path, u.Fragment
		if !r.image && (name == "/wiki" || strings.HasPrefix(name, "/wiki/") || name == "/") {
			slug := strings.Trim(strings.TrimPrefix(name, "/wiki"), "/")
			if slug == "" {
				k := u.Query().Get("note")
				if k == "" {
					return "", ""
				}
				if x.notes[k] != nil {
					return k, fragment
				}
				slug = pathFor(k)
			}
			if k := x.routes[slug]; k != "" {
				return k, fragment
			}
			if k := x.Aliases[slug]; k != "" {
				return k, fragment
			}
			if x.folderKeys[slug] == "" {
				x.warn("失效站内地址", from, r.raw)
			}
			return "", ""
		}
	}
	key, ambiguous := x.resolveFile(lookup, from, name)
	switch {
	case ambiguous:
		x.warn("同名目标不明确", from, r.raw)
	case r.image && !imageFile(key) || key == "" && imageFile(name):
		x.warn("图片缺失", from, r.raw)
		return "", ""
	case key == "":
		x.warn("笔记缺失或未发布", from, r.raw)
	}
	return key, fragment
}

func (x *Index) buildLinks() {
	lookup := linkLookup{}
	used := map[string]bool{}
	ids := map[string]string{}
	for _, k := range x.Images {
		lookup.add(k)
	}
	for _, n := range x.List {
		lookup.add(n.Key)
		if n.id != "" {
			if first := ids[n.id]; first != "" {
				x.warn("永久 ID 重复", n.Key, first)
			} else {
				ids[n.id] = n.Key
			}
			if !validID.MatchString(n.id) {
				x.warn("永久 ID 格式异常", n.Key, n.id)
			}
		}
	}
	for _, n := range x.List {
		// Unchanged notes are shallow copies. Never mutate an older snapshot.
		n.Links = nil
		seen := map[string]bool{}
		for _, r := range n.doc.refs {
			key, h := x.resolveReference(lookup, n.Key, r)
			if key == "" {
				continue
			}
			if imageFile(key) {
				used[key] = true
				continue
			}
			if target := x.notes[key]; target != nil && h != "" && !strings.HasPrefix(h, "^") && !target.doc.headings[headingID(h)] {
				x.warn("小节需核对", n.Key, r.raw)
			}
			if key == n.Key || seen[key] {
				continue
			}
			seen[key] = true
			n.Links = append(n.Links, key)
			used[key] = true
		}
		if len(n.Links) > 0 {
			used[n.Key] = true
		}
	}
	for _, k := range x.Images {
		if !used[k] {
			x.warn("公开笔记未引用的图片", k, "")
		}
	}
	for _, n := range x.List {
		if !used[n.Key] {
			x.warn("孤立笔记", n.Key, "")
		}
	}
}

func (x *Index) report(w io.Writer) {
	lines := map[string]bool{}
	for _, f := range x.findings {
		line := fmt.Sprintf("[%s] %q", f.kind, f.source)
		if f.target != "" {
			line += fmt.Sprintf(" → %q", f.target)
		}
		lines[line] = true
	}
	sorted := make([]string, 0, len(lines))
	for l := range lines {
		sorted = append(sorted, l)
	}
	sort.Strings(sorted)
	fmt.Fprintf(w, "只读检查：%d 篇公开笔记，%d 张图片，%d 项待核对\n", len(x.List), len(x.Images), len(sorted))
	for _, l := range sorted {
		fmt.Fprintln(w, l)
	}
}
