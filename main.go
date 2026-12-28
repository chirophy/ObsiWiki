package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"gopkg.in/yaml.v3"
	"html"
	"io"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unicode"
)

//go:embed dist
var static embed.FS

func init() {
	_ = mime.AddExtensionType(".woff2", "font/woff2")
	_ = mime.AddExtensionType(".woff", "font/woff")
	_ = mime.AddExtensionType(".ttf", "font/ttf")
}

type Note struct {
	Links                                       []string `json:"links,omitempty"`
	Tags                                        []string `json:"tags,omitempty"`
	Words                                       int      `json:"words,omitempty"`
	doc                                         documentLinks
	id                                          string
	Permalink                                   string `json:"permalink,omitempty"`
	Key                                         string `json:"key"`
	Title                                       string `json:"title"`
	Body                                        string `json:"-"`
	Order                                       *int   `json:"-"`
	Route                                       string `json:"route"`
	Legacy                                      string `json:"legacy,omitempty"`
	Recent                                      int64  `json:"recent"`
	slug                                        string
	date                                        int64
	compact, text                               string
	searchTitle, searchPath, spelling, initials string
	searchTags                                  []string
}
type Stamp struct{ Size, Time int64 }
type Index struct {
	findings          []finding
	invalid           map[string]bool
	Redirect          bool              `json:"redirect"`
	Folders           map[string]string `json:"folders,omitempty"`
	folderKeys        map[string]string
	Version           int64             `json:"version"`
	Home              homeSettings      `json:"home"`
	Banner            bannerSettings    `json:"banner"`
	Site              string            `json:"site"`
	List              []*Note           `json:"list"`
	Images            []string          `json:"images"`
	TrustedImageHosts []string          `json:"trusted_image_hosts,omitempty"`
	Aliases           map[string]string `json:"aliases,omitempty"`
	notes             map[string]*Note
	files             map[string]Stamp
	routes            map[string]string
	config            navigation
}
type Wiki struct {
	root    string
	current atomic.Pointer[Index]
}

func env(key, fallback string) string {
	if s := os.Getenv(key); s != "" {
		return s
	}
	return fallback
}

func parseNote(key string, raw []byte) *Note {
	n, _ := parseDocument(key, raw)
	return n
}
func parseDocument(key string, raw []byte) (*Note, bool) {
	body := strings.ReplaceAll(strings.TrimPrefix(string(raw), "\ufeff"), "\r\n", "\n")
	var meta struct {
		ID      yaml.Node `yaml:"id"`
		Tags    yaml.Node `yaml:"tags"`
		Title   string
		Order   *int
		Slug    string
		Updated string
		Date    string
		When    string `yaml:"时间"`
		Draft   bool
		Publish *bool
	}
	if firstLine, _, hasNL := strings.Cut(body, "\n"); hasNL && strings.TrimRight(firstLine, " \t") == "---" {
		lines := strings.Split(body, "\n")
		i := 1
		for i < len(lines) && strings.TrimSpace(lines[i]) != "---" {
			i++
		}
		if i == len(lines) {
			return nil, true
		}
		fm := []byte(strings.Join(lines[1:i], "\n"))
		var rawFields map[string]yaml.Node
		if yaml.Unmarshal(fm, &meta) != nil || yaml.Unmarshal(fm, &rawFields) != nil {
			return nil, true
		}
		for k, v := range rawFields {
			if strings.EqualFold(k, "draft") {
				if v.Tag == "!!null" {
					continue
				}
				var b bool
				if v.Decode(&b) != nil {
					return nil, true
				}
				if b {
					return nil, false
				}
			} else if strings.EqualFold(k, "publish") {
				if v.Tag == "!!null" {
					continue
				}
				var b bool
				if v.Decode(&b) != nil {
					return nil, true
				}
				if !b {
					return nil, false
				}
			}
		}
		if meta.Draft || (meta.Publish != nil && !*meta.Publish) {
			return nil, false
		}
		body = strings.Join(lines[i+1:], "\n")
	}
	body = strings.TrimSpace(body)
	first, rest, _ := strings.Cut(body, "\n")
	if strings.HasPrefix(first, "# ") {
		h := strings.TrimSpace(first[2:])
		if meta.Title == "" {
			meta.Title = h
		}
		if h == meta.Title {
			body = rest
		}
	}
	if meta.Title == "" {
		meta.Title = strings.TrimSuffix(path.Base(key), path.Ext(key))
	}
	title := meta.Title
	for _, token := range []string{"**", "__", "`"} {
		if len(title) > 2*len(token) && strings.HasPrefix(title, token) && strings.HasSuffix(title, token) {
			title = strings.TrimSpace(title[len(token) : len(title)-len(token)])
		}
	}
	date := parseDate(meta.Date)
	if date == 0 {
		date = parseDate(meta.When)
	}
	recent := parseDate(meta.Updated)
	if recent == 0 {
		recent = date
	}
	id := ""
	switch meta.ID.Kind {
	case 0:
	case yaml.ScalarNode:
		if meta.ID.Tag != "!!null" {
			id = strings.TrimSpace(meta.ID.Value)
		}
	default:
		id = meta.ID.Tag
	}
	full, short := searchSpelling(title)
	compact := strings.Join(strings.Fields(body), " ")
	doc := extractLinks(body)
	tags, searchTags := mergeTags(parseYAMLTags(meta.Tags), doc.tags)
	return &Note{
		id: id, Key: key, Title: title, Body: body, Order: meta.Order,
		Tags: tags, Words: countWords(compact), searchTags: searchTags,
		slug: meta.Slug, date: date, Recent: recent,
		searchTitle: strings.ToLower(title), searchPath: strings.ToLower(key),
		spelling: full, initials: short, compact: compact, text: strings.ToLower(compact), doc: doc,
	}, false
}

func parseYAMLTags(node yaml.Node) []string {
	var out []string
	switch node.Kind {
	case yaml.SequenceNode:
		for _, item := range node.Content {
			if item.Kind == yaml.ScalarNode && item.Tag != "!!null" {
				out = append(out, item.Value)
			}
		}
	case yaml.ScalarNode:
		if node.Tag != "!!null" {
			for _, part := range strings.FieldsFunc(node.Value, func(r rune) bool { return r == ',' || unicode.IsSpace(r) }) {
				out = append(out, part)
			}
		}
	}
	return out
}

func mergeTags(groups ...[]string) ([]string, []string) {
	seen := map[string]bool{}
	var display, lower []string
	for _, group := range groups {
		for _, raw := range group {
			tag := strings.Trim(strings.TrimPrefix(strings.TrimSpace(raw), "#"), "/")
			if tag == "" {
				continue
			}
			key := strings.ToLower(tag)
			if seen[key] {
				continue
			}
			seen[key] = true
			display = append(display, tag)
			lower = append(lower, key)
		}
	}
	return display, lower
}

func countWords(compact string) int {
	total := 0
	for _, field := range strings.Fields(compact) {
		if strings.HasPrefix(field, "http://") || strings.HasPrefix(field, "https://") {
			continue
		}
		inWord := false
		for _, r := range field {
			if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
				if inWord {
					total++
					inWord = false
				}
				total++
			} else if unicode.IsLetter(r) || unicode.IsDigit(r) {
				inWord = true
			} else if inWord {
				total++
				inWord = false
			}
		}
		if inWord {
			total++
		}
	}
	return total
}

func excerpt(compact string, limit int) string {
	if compact == "" || limit <= 0 {
		return ""
	}
	runes := 0
	for i := range compact {
		if runes == limit {
			return strings.TrimSpace(compact[:i]) + "…"
		}
		runes++
	}
	return compact
}

func etagMatches(header, etag string) bool {
	if header == "" {
		return false
	}
	for _, part := range strings.Split(header, ",") {
		token := strings.TrimSpace(part)
		if token == "*" || token == etag || strings.TrimPrefix(token, "W/") == etag {
			return true
		}
	}
	return false
}

func renderPageHTML(tpl []byte, title, desc, ogType string) []byte {
	t := html.EscapeString(title)
	var b strings.Builder
	b.WriteString("<title>")
	b.WriteString(t)
	b.WriteString("</title>")
	if d := strings.TrimSpace(desc); d != "" {
		ed := html.EscapeString(d)
		b.WriteString("\n  <meta name=\"description\" content=\"")
		b.WriteString(ed)
		b.WriteString("\">\n  <meta property=\"og:description\" content=\"")
		b.WriteString(ed)
		b.WriteString("\">")
	}
	b.WriteString("\n  <meta property=\"og:title\" content=\"")
	b.WriteString(t)
	b.WriteString("\">\n  <meta property=\"og:type\" content=\"")
	b.WriteString(html.EscapeString(ogType))
	b.WriteString("\">")
	return bytes.Replace(tpl, []byte("<title>ObsiWiki</title>"), []byte(b.String()), 1)
}

type homeSettings struct {
	Title    string            `json:"title,omitempty"`
	Subtitle string            `json:"subtitle,omitempty"`
	Icons    map[string]string `json:"icons,omitempty"`
	Recent   struct {
		Enabled *bool `json:"enabled,omitempty"`
		Limit   int   `json:"limit,omitempty"`
	} `json:"recent"`
}

type bannerSettings struct {
	Title      string       `yaml:"title" json:"-"`
	Items      []BannerItem `yaml:"items" json:"items,omitempty"`
	BannerItem `yaml:",inline"`
}

type BannerItem struct {
	Label string `yaml:"label" json:"label,omitempty"`
	URL   string `yaml:"url" json:"url,omitempty"`
	Links []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"links,omitempty"`
}

type imageSettings struct {
	TrustedHosts []string `yaml:"trusted_hosts" json:"trusted_hosts,omitempty"`
}

var trustedHostPattern = regexp.MustCompile(`^(?:\*\.)?[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$`)

func normalizeTrustedHosts(raw []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, entry := range raw {
		host := strings.ToLower(strings.TrimSpace(entry))
		if !trustedHostPattern.MatchString(host) || seen[host] {
			continue
		}
		seen[host] = true
		out = append(out, host)
	}
	return out
}

type navigation struct {
	Banner  bannerSettings    `yaml:"banner"`
	Routing routingSettings   `yaml:"routing"`
	Images  imageSettings     `yaml:"images"`
	Folders map[string]string `yaml:"folders"`
	Home    homeSettings      `yaml:"home"`
	Sort    string            `yaml:"sort"`
	Nav     []string          `yaml:"nav"`
	Routes  map[string]string `yaml:"routes"`
	Aliases map[string]string `yaml:"aliases"`
}

// Preserve the permissive site loader for existing vaults. Report typos only
// in the local check command, never in the public index or note front matter.
func (x *Index) checkConfig(root string) error {
	const file = ".obsiwiki.yaml"
	if _, ok := x.files[file]; !ok {
		return nil
	}
	f, err := os.Open(filepath.Join(root, file))
	if err != nil {
		return err
	}
	defer f.Close()
	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)
	var config navigation
	if err := dec.Decode(&config); err != nil && err != io.EOF {
		x.warn("配置字段需核对", file, err.Error())
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); err != io.EOF {
		x.warn("配置包含额外文档或格式错误", file, "仅使用第一个 YAML 文档")
	}
	switch x.config.Sort {
	case "", "name", "date_asc", "date_desc":
	default:
		x.warn("排序方式需核对", file, x.config.Sort)
	}
	if x.config.Home.Recent.Limit < 0 {
		x.warn("最近笔记数量不能为负数", file, "home.recent.limit")
	}
	for k, v := range x.config.Folders {
		if !englishPath.MatchString(v) {
			x.warn("目录地址格式异常", k, v)
		}
	}
	for k, v := range x.config.Routes {
		if x.notes[k] == nil || cleanRoute(v) == "" {
			x.warn("笔记地址配置需核对", k, v)
		}
	}
	for k, v := range x.config.Aliases {
		if x.notes[v] == nil || cleanRoute(k) != k || k == "" {
			x.warn("旧地址映射需核对", k, v)
		}
	}
	for _, raw := range x.config.Images.TrustedHosts {
		host := strings.ToLower(strings.TrimSpace(raw))
		if !trustedHostPattern.MatchString(host) {
			x.warn("可信图床域名格式异常", file, raw)
		}
	}
	return nil
}

func parseDate(s string) int64 {
	for _, layout := range []string{"2006/1/2", "2006/1/2 15:04", "2006-1-2", "2006-1-2 15:04", time.RFC3339} {
		if d, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
			return d.Unix()
		}
	}
	return 0
}
func pathFor(k string) string { return strings.TrimSuffix(k, path.Ext(k)) }
func wikiURL(slug string) string {
	parts := strings.Split(slug, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return "/wiki/" + strings.Join(parts, "/")
}

var englishPath = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*(/[a-z0-9]+(-[a-z0-9]+)*)*$`)

func (x *Index) organize() {
	x.buildRoutes()
	if x.config.Sort == "" {
		x.config.Sort = "date_desc"
	}
	rank := map[string]int{}
	for i, s := range x.config.Nav {
		rank[strings.Trim(s, "/")] = i + 1
	}
	// Compare the first differing sibling so the pager follows the sidebar tree.
	sort.Slice(x.List, func(i, j int) bool {
		a, b := x.List[i], x.List[j]
		aa, bb := strings.Split(a.Key, "/"), strings.Split(b.Key, "/")
		for d := 0; d < min(len(aa), len(bb)); d++ {
			if aa[d] == bb[d] {
				continue
			}
			ra, rb := rank[strings.Join(aa[:d+1], "/")], rank[strings.Join(bb[:d+1], "/")]
			if ra != rb {
				return rb == 0 || ra != 0 && ra < rb
			}
			leafA, leafB := d == len(aa)-1, d == len(bb)-1
			if leafA != leafB {
				return leafA
			}
			if leafA {
				if (a.Order == nil) != (b.Order == nil) {
					return a.Order != nil
				}
				if a.Order != nil && *a.Order != *b.Order {
					return *a.Order < *b.Order
				}
				if (x.config.Sort == "date_desc" || x.config.Sort == "date_asc") && a.date != b.date {
					if a.date == 0 || b.date == 0 {
						return b.date == 0
					}
					if x.config.Sort == "date_desc" {
						return a.date > b.date
					}
					return a.date < b.date
				}
			}
			return aa[d] < bb[d]
		}
		return a.Key < b.Key
	})
}
func imageFile(k string) bool {
	switch strings.ToLower(path.Ext(k)) {
	case ".png", ".jpg", ".jpeg", ".webp", ".avif", ".gif":
		return true
	}
	return false
}
func (w *Wiki) scan() error {
	old := w.current.Load()
	idx := &Index{invalid: map[string]bool{}, Version: time.Now().UnixMilli(), Site: env("SITE_TITLE", "ObsiWiki"), List: []*Note{}, Images: []string{}, notes: map[string]*Note{}, files: map[string]Stamp{}}
	changed := old == nil
	err := filepath.WalkDir(w.root, func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			if file != w.root && os.IsNotExist(err) {
				changed = true
				return nil
			}
			return err
		}
		if file == w.root {
			return nil
		}
		if file == filepath.Join(w.root, ".obsiwiki.yaml") && d.Type().IsRegular() {
			info, e := d.Info()
			if e != nil {
				if os.IsNotExist(e) {
					changed = true
					return nil
				}
				return e
			}
			stamp := Stamp{info.Size(), info.ModTime().UnixNano()}
			idx.files[d.Name()] = stamp
			if old != nil && old.files[d.Name()] == stamp {
				idx.config = old.config
				return nil
			}
			data, e := os.ReadFile(file)
			if e != nil {
				if os.IsNotExist(e) {
					delete(idx.files, d.Name())
					changed = true
					return nil
				}
				return e
			}
			if e = yaml.Unmarshal(data, &idx.config); e != nil {
				return fmt.Errorf(".obsiwiki.yaml: %w", e)
			}
			changed = true
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || d.Type()&fs.ModeSymlink != 0 {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(w.root, file)
		if err != nil {
			return err
		}
		k := filepath.ToSlash(rel)
		if !imageFile(k) && !strings.EqualFold(path.Ext(k), ".md") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			if os.IsNotExist(err) {
				changed = true
				return nil
			}
			return err
		}
		stamp := Stamp{info.Size(), info.ModTime().UnixNano()}
		idx.files[k] = stamp
		same := old != nil && old.files[k] == stamp
		if !same {
			changed = true
		}
		if imageFile(k) {
			idx.Images = append(idx.Images, k)
			return nil
		}
		var n *Note
		var invalid bool
		if same {
			invalid = old.invalid[k]
			if prev := old.notes[k]; prev != nil {
				copyNote := *prev
				n = &copyNote
			}
		} else {
			data, e := os.ReadFile(file)
			if e != nil {
				if os.IsNotExist(e) {
					delete(idx.files, k)
					changed = true
					return nil
				}
				return e
			}
			n, invalid = parseDocument(k, data)
		}
		if invalid {
			idx.invalid[k] = true
			idx.warn("YAML 无效或未闭合", k, "")
		}
		if n != nil {
			if n.Recent == 0 {
				n.Recent = info.ModTime().Unix()
			}
			idx.notes[k] = n
			idx.List = append(idx.List, n)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if !changed && len(old.files) == len(idx.files) {
		return nil
	}
	if old != nil && idx.Version <= old.Version {
		idx.Version = old.Version + 1
	}
	if err := idx.config.Routing.validate(); err != nil {
		return err
	}
	idx.Home = idx.config.Home
	idx.Banner = idx.config.Banner
	idx.TrustedImageHosts = normalizeTrustedHosts(idx.config.Images.TrustedHosts)
	if title := strings.TrimSpace(idx.Banner.Title); title != "" {
		idx.Site = title
	}
	idx.organize()
	idx.buildLinks()
	w.current.Store(idx)
	return nil
}

// Reuse the routing dictionary without changing the published URL.
func searchSpelling(title string) (string, string) {
	var full, short strings.Builder
	for _, ch := range strings.ToLower(title) {
		if py := syllables[ch]; py != "" {
			full.WriteString(py)
			short.WriteByte(py[0])
		} else if ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' {
			full.WriteRune(ch)
			short.WriteRune(ch)
		}
	}
	return full.String(), short.String()
}

func snippetAround(compact, lower string, words []string) string {
	start := 0
	for _, word := range words {
		if idx := strings.Index(lower, word); idx >= 0 {
			start = max(0, len([]rune(lower[:idx]))-18)
			break
		}
	}
	// Walk only until start+84 runes instead of converting the entire note to []rune.
	byteStart, byteEnd := len(compact), len(compact)
	runes := 0
	for i := range compact {
		if runes == start {
			byteStart = i
		}
		if runes == start+84 {
			byteEnd = i
			break
		}
		runes++
	}
	if byteStart >= len(compact) {
		return ""
	}
	return compact[byteStart:byteEnd]
}

func (x *Index) search(q string) []map[string]string {
	out := []map[string]string{}
	if len(q) > 500 {
		return out
	}
	words := strings.Fields(strings.ToLower(q))
	if len(words) == 0 || len(words) > 20 {
		return out
	}
	// Keep the existing catalog order within each rank, even after the first 60 matches.
	exact := strings.Join(words, " ")
	var ranks [5][]*Note
next:
	for _, n := range x.List {
		rank := 0
		for _, word := range words {
			if strings.HasPrefix(word, "#") && len(word) > 1 {
				want := strings.TrimPrefix(word, "#")
				matched := false
				for _, t := range n.searchTags {
					if t == want || strings.HasPrefix(t, want+"/") {
						matched = true
						break
					}
				}
				if !matched {
					continue next
				}
				rank = max(rank, 1)
				continue
			}
			tagMatch := false
			for _, t := range n.searchTags {
				if strings.Contains(t, word) {
					tagMatch = true
					break
				}
			}
			switch {
			case strings.Contains(n.searchTitle, word):
				rank = max(rank, 1)
			case tagMatch || (len(word) >= 2 && (strings.Contains(n.spelling, word) || strings.Contains(n.initials, word))):
				rank = max(rank, 2)
			case strings.Contains(n.searchPath, word):
				rank = max(rank, 3)
			case strings.Contains(n.text, word):
				rank = 4
			default:
				continue next
			}
		}
		if n.searchTitle == exact {
			rank = 0
		}
		if len(ranks[rank]) < 60 {
			ranks[rank] = append(ranks[rank], n)
		}
	}
	for _, bucket := range ranks {
		for _, n := range bucket {
			out = append(out, map[string]string{"key": n.Key, "title": n.Title, "snippet": snippetAround(n.compact, n.text, words)})
			if len(out) == 60 {
				return out
			}
		}
	}
	return out
}
func (w *Wiki) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	h := rw.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: https:; style-src 'self' 'unsafe-inline'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	h.Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		h.Set("Allow", "GET, HEAD")
		http.Error(rw, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	x := w.current.Load()
	key := r.URL.Query().Get("note")
	reply := func(v any) { h.Set("Content-Type", "application/json; charset=utf-8"); json.NewEncoder(rw).Encode(v) }
	switch r.URL.Path {
	case "/healthz":
		h.Set("Content-Type", "text/plain; charset=utf-8")
		rw.Write([]byte("ok\n"))
	case "/favicon.ico":
		h.Set("Cache-Control", "public,max-age=86400")
		http.Redirect(rw, r, "/assets/obsiwiki-v1.svg", http.StatusFound)
	case "/api/index":
		etag := fmt.Sprintf("\"%d\"", x.Version)
		h.Set("Cache-Control", "no-cache")
		h.Set("ETag", etag)
		if etagMatches(r.Header.Get("If-None-Match"), etag) {
			rw.WriteHeader(http.StatusNotModified)
			return
		}
		reply(x)
	case "/api/version":
		reply(x.Version)
	case "/api/search":
		reply(x.search(r.URL.Query().Get("q")))
	case "/api/note":
		if n := x.notes[key]; n != nil {
			reply(n.Body)
			return
		}
		http.NotFound(rw, r)
	case "/asset":
		k := r.URL.Query().Get("file")
		if _, ok := x.files[k]; !ok || !imageFile(k) {
			http.NotFound(rw, r)
			return
		}
		root, err := os.OpenRoot(w.root)
		if err != nil {
			http.NotFound(rw, r)
			return
		}
		defer root.Close()
		rel := filepath.FromSlash(k)
		if linfo, err := root.Lstat(rel); err != nil || !linfo.Mode().IsRegular() {
			http.NotFound(rw, r)
			return
		}
		file, err := root.Open(rel)
		if err != nil {
			http.NotFound(rw, r)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(rw, r)
			return
		}
		h.Set("Cache-Control", "no-cache")
		http.ServeContent(rw, r, k, info.ModTime(), file)
	case "/theme-init.js":
		b, _ := static.ReadFile("dist/theme-init.js")
		h.Set("Content-Type", "text/javascript; charset=utf-8")
		rw.Write(b)
	default:
		if r.URL.Path == "/" || r.URL.Path == "/wiki" || strings.HasPrefix(r.URL.Path, "/wiki/") {
			h.Set("Content-Type", "text/html; charset=utf-8")
			var pageNote *Note
			var folderName string
			if r.URL.Path == "/" || r.URL.Path == "/wiki" || r.URL.Path == "/wiki/" {
				q := r.URL.Query()
				target := ""
				if strings.HasSuffix(strings.ToLower(key), ".md") {
					n := x.notes[key]
					if n == nil {
						n = x.notes[x.Aliases[pathFor(key)]]
					}
					if n != nil {
						pageNote = n
						target = n.Route
					}
				} else if f := q.Get("folder"); f != "" && key == "" && r.URL.Path != "/" {
					folderName = path.Base(strings.Trim(f, "/"))
					if folder := x.Folders[f]; folder != "" {
						target = wikiURL(folder)
					}
				}
				if x.Redirect && target != "" {
					q.Del("note")
					q.Del("folder")
					if len(q) > 0 {
						target += "?" + q.Encode()
					}
					http.Redirect(rw, r, target, http.StatusFound)
					return
				}
			}
			if strings.HasPrefix(r.URL.Path, "/wiki/") {
				slug := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/wiki/"), "/")
				n := x.notes[x.routes[slug]]
				if n == nil {
					n = x.notes[x.Aliases[slug]]
				}
				pageNote = n
				if fk := x.folderKeys[slug]; fk != "" {
					folderName = path.Base(fk)
				}
				if x.Redirect && n != nil && slug != "" && wikiURL(slug) != n.Route {
					target := n.Route
					if r.URL.RawQuery != "" {
						target += "?" + r.URL.RawQuery
					}
					http.Redirect(rw, r, target, http.StatusFound)
					return
				}
				if slug != "" && n == nil && x.folderKeys[slug] == "" {
					rw.WriteHeader(404)
				}
			}
			title, desc, ogType := x.Site, x.Home.Subtitle, "website"
			if desc == "" {
				desc = "在这里，翻阅笔记，串联知识。"
			}
			if pageNote != nil {
				title = pageNote.Title + " · " + x.Site
				desc = excerpt(pageNote.compact, 140)
				ogType = "article"
			} else if folderName != "" {
				title = folderName + " · " + x.Site
			}
			b, _ := static.ReadFile("dist/index.html")
			rw.Write(renderPageHTML(b, title, desc, ogType))
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/assets/") {
			http.NotFound(rw, r)
			return
		}
		rel := strings.TrimPrefix(r.URL.Path, "/")
		sub, _ := fs.Sub(static, "dist")
		if !fs.ValidPath(rel) {
			http.NotFound(rw, r)
			return
		}
		info, err := fs.Stat(sub, rel)
		if err != nil || info.IsDir() {
			http.NotFound(rw, r)
			return
		}
		h.Set("Cache-Control", "public,max-age=31536000,immutable")
		http.ServeFileFS(rw, r, sub, rel)
	}
}
func healthcheckURL(host, port string) string {
	h := strings.Trim(strings.TrimSpace(host), "[]")
	switch h {
	case "", "0.0.0.0":
		h = "127.0.0.1"
	case "::":
		h = "::1"
	}
	return "http://" + net.JoinHostPort(h, port) + "/healthz"
}

func runHealthcheck(host, port string) error {
	client := &http.Client{
		Timeout:   3 * time.Second,
		Transport: &http.Transport{Proxy: nil},
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Get(healthcheckURL(host, port))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1024))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck: HTTP %d", resp.StatusCode)
	}
	return nil
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		if len(os.Args) != 2 {
			log.Fatal("usage: ObsiWiki [check | healthcheck | assign-ids [--write]]")
		}
		if err := runHealthcheck(env("HOST", "127.0.0.1"), env("PORT", "8138")); err != nil {
			log.Fatal(err)
		}
		return
	}
	dir, err := filepath.Abs(env("VAULT_DIR", "example"))
	if err != nil {
		log.Fatal(err)
	}
	if info, e := os.Stat(dir); e != nil || !info.IsDir() {
		log.Fatal("请检查笔记目录 ", dir)
	}
	w := &Wiki{root: dir}
	if err = w.scan(); err != nil {
		log.Fatal(err)
	}
	if len(os.Args) == 2 && os.Args[1] == "check" {
		x := w.current.Load()
		if err := x.checkConfig(dir); err != nil {
			log.Fatal(err)
		}
		x.report(os.Stdout)
		return
	}
	if len(os.Args) > 1 {
		if os.Args[1] != "assign-ids" || len(os.Args) > 3 || (len(os.Args) == 3 && os.Args[2] != "--write") {
			log.Fatal("usage: ObsiWiki [check | healthcheck | assign-ids [--write]]")
		}
		if err := w.assignIDs(len(os.Args) == 3); err != nil {
			log.Fatal(err)
		}
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := w.scan(); err != nil {
					log.Println(err)
				}
			}
		}
	}()
	addr := env("HOST", "127.0.0.1") + ":" + env("PORT", "8138")
	fmt.Println("ObsiWiki http://" + addr)
	s := http.Server{
		Addr:              addr,
		Handler:           w,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}
	errCh := make(chan error, 1)
	go func() {
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()
	select {
	case err := <-errCh:
		if err != nil {
			log.Fatal(err)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}
}
