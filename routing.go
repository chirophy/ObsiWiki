package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"
)

type routingSettings struct {
	Mode      string
	Lowercase *bool
	Separator string
	Redirect  *bool
}

func (r routingSettings) validate() error {
	switch r.Mode {
	case "", "pinyin", "short", "original":
	default:
		return fmt.Errorf("routing.mode must be pinyin, original or short")
	}
	if r.Separator != "" && r.Separator != "-" && r.Separator != "_" {
		return fmt.Errorf("routing.separator must be - or _")
	}
	return nil
}

var syllables = func() map[rune]string {
	data, err := static.ReadFile("dist/pinyin.txt")
	if err != nil {
		panic("missing pinyin dictionary: run npm run build")
	}
	m := map[rune]string{}
	for _, line := range strings.Split(string(data), "\n") {
		sound, chars, ok := strings.Cut(line, " ")
		if ok {
			for _, ch := range chars {
				m[ch] = sound
			}
		}
	}
	return m
}()

func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s)))[:12] }
func (r routingSettings) segment(name string) string {
	var words []string
	var word strings.Builder
	flush := func() {
		if word.Len() > 0 {
			words = append(words, word.String())
			word.Reset()
		}
	}
	if r.Lowercase == nil || *r.Lowercase {
		name = strings.ToLower(name)
	}
	for _, c := range name {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
			word.WriteRune(c)
			continue
		}
		flush()
		if py := syllables[c]; py != "" {
			words = append(words, py)
		}
	}
	flush()
	sep := r.Separator
	if sep == "" {
		sep = "-"
	}
	return strings.Join(words, sep)
}

var validID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$`)

func cleanRoute(raw string) string {
	s := strings.Trim(strings.TrimSpace(raw), "/")
	if !fs.ValidPath(s) || s == "." || strings.ContainsAny(s, "?#\\\r\n") {
		return ""
	}
	return s
}

func (x *Index) buildRoutes() {
	r := x.config.Routing
	if r.Mode == "" {
		r.Mode = "original"
	}
	x.Redirect = r.Redirect == nil || *r.Redirect
	x.routes = map[string]string{}
	x.Aliases = map[string]string{}
	x.Folders = map[string]string{}
	x.folderKeys = map[string]string{}
	ids, live, manualDirs := map[string]int{}, map[string]bool{}, map[string]int{}
	reserved := map[string]bool{}
	singleSlugs := map[string][]string{}
	for _, n := range x.List {
		n.Legacy, n.Permalink, n.Route = "", "", ""
		x.routes[pathFor(n.Key)] = n.Key
		ids[n.id]++
		for d := path.Dir(n.Key); d != "." && d != "/" && !live[d]; d = path.Dir(d) {
			live[d] = true
			manualDirs[x.config.Folders[d]]++
		}
		// Reserve explicit complete paths before assigning automatic folders.
		raw, custom := x.config.Routes[n.Key]
		if !custom {
			raw = n.slug
		}
		if custom || strings.Contains(raw, "/") || path.Dir(n.Key) == "." {
			if s := cleanRoute(raw); s != "" {
				reserved[s] = true
			}
		} else if s := cleanRoute(raw); s != "" {
			singleSlugs[path.Dir(n.Key)] = append(singleSlugs[path.Dir(n.Key)], s)
		}
	}
	for a, k := range x.config.Aliases {
		if x.notes[k] != nil {
			reserved[a] = true
		}
	}
	var dirs []string
	for d := range live {
		dirs = append(dirs, d)
		s := x.config.Folders[d]
		if manualDirs[s] == 1 && englishPath.MatchString(s) && !reserved[s] && x.routes[s] == "" {
			x.Folders[d] = s
			x.folderKeys[s] = d
		}
	}
	// Parents precede their descendants so single-segment note slugs can reserve paths before child folders allocate.
	sort.Slice(dirs, func(i, j int) bool {
		di, dj := strings.Count(dirs[i], "/"), strings.Count(dirs[j], "/")
		if di != dj {
			return di < dj
		}
		return dirs[i] < dirs[j]
	})
	// Explicit routes, aliases and original filenames always beat generated paths.
	free := func(s, key string) bool {
		return x.folderKeys[s] == "" && ((key != "" && x.routes[s] == key) || (!reserved[s] && x.routes[s] == ""))
	}
	allocate := func(base, identity, key string) string {
		s := base
		for i := 0; !free(s, key); i++ {
			s = base + "-" + digest(fmt.Sprintf("%s:%d", identity, i))
		}
		return s
	}
	dirOf := func(k string) string {
		d := path.Dir(k)
		if s := x.Folders[d]; s != "" {
			return s
		}
		if d == "." {
			return ""
		}
		return d
	}
	reservedParents := map[string]bool{}
	reserveSingleSlugs := func(parent string) {
		if reservedParents[parent] {
			return
		}
		reservedParents[parent] = true
		base := x.Folders[parent]
		if base == "" && parent != "." {
			base = parent
		}
		for _, slug := range singleSlugs[parent] {
			s := path.Join(base, slug)
			reserved[s] = true
			if dir := x.folderKeys[s]; dir != "" {
				delete(x.Folders, dir)
				delete(x.folderKeys, s)
			}
		}
	}
	for _, d := range dirs {
		reserveSingleSlugs(path.Dir(d))
		if x.Folders[d] != "" {
			continue
		}
		if r.Mode == "original" {
			// A note and a folder may have the same name. Keep the query URL for that folder.
			if free(d, "") {
				x.Folders[d] = d
				x.folderKeys[d] = d
			}
			continue
		}
		part := r.segment(path.Base(d))
		s := path.Join(dirOf(d), part)
		if part == "" || r.Mode == "short" {
			s = "f/" + digest(d)
		}
		s = allocate(s, "folder:"+d, "")
		x.Folders[d] = s
		x.folderKeys[s] = d
	}
	type candidate struct {
		note     *Note
		slug     string
		priority int
	}
	var explicit []candidate
	legacyCount := map[string]int{}
	previous := map[string]string{}
	counts := map[candidate]int{}
	for _, n := range x.List {
		s := cleanRoute(x.config.Routes[n.Key])
		priority := 0
		if s == "" {
			priority = 1
			s = cleanRoute(n.slug)
			if s != "" && !strings.Contains(n.slug, "/") && path.Dir(n.Key) != "." {
				priority = 2
				n.Legacy = s
				legacyCount[s]++
				a := path.Join(path.Dir(n.Key), s)
				if _, exists := previous[a]; exists {
					previous[a] = ""
				} else {
					previous[a] = n.Key
				}
				s = path.Join(dirOf(n.Key), s)
			}
		}
		if s != "" {
			counts[candidate{nil, s, priority}]++
			explicit = append(explicit, candidate{n, s, priority})
		}
	}
	sort.SliceStable(explicit, func(i, j int) bool { return explicit[i].priority < explicit[j].priority })
	for _, c := range explicit {
		if counts[candidate{nil, c.slug, c.priority}] > 1 {
			x.warn("自定义地址重复", c.note.Key, c.slug)
			continue
		}
		if owner := x.routes[c.slug]; owner != "" && owner != c.note.Key {
			x.warn("自定义地址冲突", c.note.Key, owner)
			continue
		}
		if dir := x.folderKeys[c.slug]; dir != "" {
			delete(x.Folders, dir)
			delete(x.folderKeys, c.slug)
		}
		x.routes[c.slug] = c.note.Key
		c.note.Route = wikiURL(c.slug)
	}
	addAlias := func(s, k string) {
		if s != "" && x.notes[k] != nil && x.routes[s] == "" && x.folderKeys[s] == "" && x.Aliases[s] == "" {
			x.Aliases[s] = k
			reserved[s] = true
		}
	}
	for a, k := range x.config.Aliases {
		if cleanRoute(a) == a {
			addAlias(a, k)
		}
	}
	for a, k := range previous {
		addAlias(a, k)
	}
	for _, n := range x.List {
		if validID.MatchString(n.id) && ids[n.id] == 1 {
			s := "p/" + n.id
			if free(s, n.Key) || n.Route == wikiURL(s) || x.Aliases[s] == n.Key {
				n.Permalink = wikiURL(s)
				addAlias(s, n.Key)
			}
		}
	}
	for _, n := range x.List {
		if n.Route != "" {
			continue
		}
		s := pathFor(n.Key)
		switch r.Mode {
		case "original":
		case "short":
			if n.Permalink != "" {
				s = strings.TrimPrefix(n.Permalink, "/wiki/")
				delete(x.Aliases, s)
			} else {
				s = allocate("p/"+digest(n.Key), n.Key, n.Key)
			}
		default:
			part := r.segment(path.Base(s))
			if part == "" {
				part = "note-" + digest(n.Key)
			}
			s = allocate(path.Join(dirOf(n.Key), part), n.Key, n.Key)
		}
		x.routes[s] = n.Key
		n.Route = wikiURL(s)
		if n.Permalink == n.Route {
			delete(x.Aliases, s)
		}
	}
	for _, n := range x.List {
		s := n.Legacy
		if s == "" || legacyCount[s] != 1 || x.routes[s] != "" || x.folderKeys[s] != "" || x.Aliases[s] != "" {
			n.Legacy = ""
			continue
		}
		x.routes[s] = n.Key
	}
}
