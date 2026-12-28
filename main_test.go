package main

import (
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestBanner(t *testing.T) {
	t.Setenv("SITE_TITLE", "Default")
	w := Wiki{root: t.TempDir()}
	file := filepath.Join(w.root, ".obsiwiki.yaml")
	for _, title := range []string{"Notes", ""} {
		data := "banner:\n  title: " + title + "\n  label: Tools\n  links: [{name: Docs, url: /wiki/docs}]"
		if err := os.WriteFile(file, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if err := w.scan(); err != nil {
			t.Fatal(err)
		}
		idx := w.current.Load()
		if title == "" {
			title = "Default"
		}
		b := idx.Banner
		if idx.Site != title || b.Label != "Tools" || len(b.Links) != 1 || b.Links[0].URL != "/wiki/docs" {
			t.Fatal(idx.Site, b)
		}
	}
}

func TestBannerItems(t *testing.T) {
	w := Wiki{root: t.TempDir()}
	data := "banner:\n  label: Single\n  url: /wiki/one\n  items:\n    - {label: Docs, url: /wiki/docs}\n    - {label: Tools, links: [{name: Two, url: /wiki/two}]}"
	if err := os.WriteFile(filepath.Join(w.root, ".obsiwiki.yaml"), []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if err := w.scan(); err != nil {
		t.Fatal(err)
	}
	b := w.current.Load().Banner
	if b.URL != "/wiki/one" || len(b.Items) != 2 || b.Items[0].URL != "/wiki/docs" || len(b.Items[1].Links) != 1 {
		t.Fatal(b)
	}
}

func TestMovedNotes(t *testing.T) {
	w := Wiki{root: t.TempDir()}
	for file, body := range map[string]string{
		"new.md": "new", "other.md": "other", "draft.md": "---\ndraft: true\n---\nprivate",
		".obsiwiki.yaml": "aliases: {old/doc: new.md, other: new.md, private: draft.md, deleted: missing.md}",
	} {
		if err := os.WriteFile(filepath.Join(w.root, file), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.scan(); err != nil {
		t.Fatal(err)
	}
	if len(w.current.Load().Aliases) != 1 {
		t.Fatal(w.current.Load().Aliases)
	}
	for uri, code := range map[string]int{"/wiki/old/doc?x=1": 302, "/?note=old/doc.md&x=1": 302, "/wiki/other": 200, "/wiki/private": 404, "/wiki/deleted": 404} {
		r := httptest.NewRecorder()
		w.ServeHTTP(r, httptest.NewRequest("GET", uri, nil))
		if r.Code != code || code == 302 && r.Header().Get("Location") != "/wiki/new?x=1" {
			t.Fatal(uri, r.Code, r.Header())
		}
	}
}

func TestFolderSlugs(t *testing.T) {
	w := Wiki{root: t.TempDir()}
	add := func(k, s string) {
		f := filepath.Join(w.root, k)
		if err := os.MkdirAll(filepath.Dir(f), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte("---\nslug: "+s+"\n---\nx"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	scan := func() *Index {
		if err := w.scan(); err != nil {
			t.Fatal(err)
		}
		return w.current.Load()
	}
	add("Linux/Gitea.md", "gitea-number")
	add("NAS/笔记/标题.md", "intro")
	add("Linux/工具.md", "tools/git")
	add("Linux/根.md", "/root-page")
	x := scan()
	for k, expected := range map[string]string{
		"Linux/Gitea.md": "/wiki/Linux/gitea-number", "NAS/笔记/标题.md": wikiURL("NAS/笔记/intro"),
		"Linux/工具.md": "/wiki/tools/git", "Linux/根.md": "/wiki/root-page",
	} {
		if x.notes[k].Route != expected {
			t.Fatal(k, x.notes[k].Route)
		}
	}
	check := func(uri string, code int, to string) {
		r := httptest.NewRecorder()
		w.ServeHTTP(r, httptest.NewRequest("GET", uri, nil))
		if r.Code != code || r.Header().Get("Location") != to {
			t.Fatal(uri, r.Code, r.Header())
		}
	}
	check("/wiki/gitea-number?from=bookmark", 302, "/wiki/Linux/gitea-number?from=bookmark")
	check("/wiki/Linux/gitea-number", 200, "")
	check("/wiki/Linux/Gitea", 302, "/wiki/Linux/gitea-number")
	add("MacOS/Gitea.md", "gitea-number")
	x = scan()
	check("/wiki/gitea-number", 404, "")
	check("/wiki/MacOS/gitea-number", 200, "")
	if x.notes["Linux/Gitea.md"].Legacy != "" {
		t.Fatal("ambiguous legacy route")
	}
	add("intro.md", "intro")
	x = scan()
	if x.notes["NAS/笔记/标题.md"].Legacy != "" {
		t.Fatal("legacy shadows root")
	}
	check("/wiki/intro", 200, "")
	if err := os.WriteFile(filepath.Join(w.root, ".obsiwiki.yaml"), []byte("routes: {Linux/Gitea.md: custom}"), 0600); err != nil {
		t.Fatal(err)
	}
	if scan().notes["Linux/Gitea.md"].Route != "/wiki/custom" {
		t.Fatal("explicit override")
	}
}

func TestNavigation(t *testing.T) {
	w := Wiki{root: t.TempDir()}
	save := func(name, text string) {
		if err := os.WriteFile(filepath.Join(w.root, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	save("alpha.md", "---\ndate: 2025/01/20\nslug: linux/git\n---\n# **示例**")
	save("beta.md", "---\n时间: 2025/02/01 10:30\n---\nx")
	save("z.md", "---\norder: 9\n---\nx")
	save("none.md", "x")
	scan := func(want string) *Index {
		if e := w.scan(); e != nil {
			t.Fatal(e)
		}
		idx := w.current.Load()
		names := []string{}
		for _, n := range idx.List {
			names = append(names, n.Key)
		}
		if strings.Join(names, ",") != want {
			t.Fatalf("order: %v", names)
		}
		return idx
	}
	first := scan("z.md,beta.md,alpha.md,none.md")
	if n := first.notes["alpha.md"]; n.Title != "示例" || n.Route != "/wiki/linux/git" {
		t.Fatal(n)
	}
	for _, addr := range []string{"/wiki/linux/git", "/wiki/linux/git/"} {
		r := httptest.NewRecorder()
		w.ServeHTTP(r, httptest.NewRequest("GET", addr, nil))
		if r.Code != 200 {
			t.Fatal(addr, r.Code)
		}
	}
	save(".obsiwiki.yaml", "sort: date_asc\nnav: [none.md]\nroutes:\n  alpha.md: tools/alpha")
	second := scan("none.md,z.md,alpha.md,beta.md")
	if second.notes["alpha.md"].Route != "/wiki/tools/alpha" || first.notes["alpha.md"].Route != "/wiki/linux/git" {
		t.Fatal("config refresh")
	}
	save(".obsiwiki.yaml", "routes: {alpha.md: demo, beta.md: demo, z.md: none}")
	last := scan("z.md,beta.md,alpha.md,none.md")
	for _, n := range last.List {
		if n.Route != wikiURL(pathFor(n.Key)) {
			t.Fatal("route collision", n.Route)
		}
	}
}

func TestChanges(t *testing.T) {
	w := Wiki{root: t.TempDir()}
	save := func(k, s string) {
		if e := os.WriteFile(filepath.Join(w.root, k), []byte(s), 0600); e != nil {
			t.Fatal(e)
		}
	}
	scan := func() *Index {
		if e := w.scan(); e != nil {
			t.Fatal(e)
		}
		return w.current.Load()
	}
	save("A.md", "# 笔记\n家庭组网")
	save("B.md", "---\ndraft: true\n---\n私有")
	save("C.md", "---\npublish: false\n---\n秘密")
	save(".hidden.md", "隐藏")
	x := scan()
	if len(x.List) != 1 || len(x.search("组网")) != 1 || x.Version != scan().Version {
		t.Fatal(x.List)
	}
	save("A.md", "更新后的笔记")
	if x = scan(); len(x.search("组网")) != 0 || len(x.search("更新")) != 1 {
		t.Fatal("edit")
	}
	if e := os.Rename(filepath.Join(w.root, "A.md"), filepath.Join(w.root, "新.md")); e != nil {
		t.Fatal(e)
	}
	if scan().List[0].Key != "新.md" {
		t.Fatal("rename")
	}
	if e := os.Remove(filepath.Join(w.root, "新.md")); e != nil {
		t.Fatal(e)
	}
	if len(scan().List) != 0 {
		t.Fatal("delete")
	}
}
func TestRoutes(t *testing.T) {
	w := Wiki{root: "example"}
	if e := w.scan(); e != nil {
		t.Fatal(e)
	}
	for url, want := range map[string]string{"/": "id=\"app\"", "/wiki": "id=\"app\"", "/api/search?q=组网": "家庭组网", "/api/note?note=开始阅读.md": "ObsiWiki", "/api/index": "写作/排版指南.md", "/asset?file=../main.go": "404"} {
		r := httptest.NewRecorder()
		w.ServeHTTP(r, httptest.NewRequest("GET", url, nil))
		if !strings.Contains(r.Body.String(), want) {
			t.Error(url, r.Body.String())
		}
	}
}

func TestHomeSettingsAndDates(t *testing.T) {
	w := Wiki{root: t.TempDir()}
	for file, body := range map[string]string{
		".obsiwiki.yaml": "home:\n  title: Notes\n  icons: {Docs: monitor}\n  recent: {enabled: false, limit: 3}",
		"a.md":           "---\ndate: 2025-01-01\nupdated: 2026-01-01\n---\na",
		"b.md":           "---\n时间: 2025-02-01\n---\nb",
		"c.md":           "c",
	} {
		if err := os.WriteFile(filepath.Join(w.root, file), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.scan(); err != nil {
		t.Fatal(err)
	}
	x := w.current.Load()
	h := x.Home
	if h.Title != "Notes" || h.Icons["Docs"] != "monitor" || h.Recent.Enabled == nil || *h.Recent.Enabled || h.Recent.Limit != 3 {
		t.Fatal(h)
	}
	if x.List[0].Key != "b.md" || x.notes["a.md"].Recent != parseDate("2026-01-01") || x.notes["b.md"].Recent != parseDate("2025-02-01") || x.notes["c.md"].Recent != x.files["c.md"].Time/1e9 {
		t.Fatal("recent date or navigation order")
	}
}

func TestEnglishFolders(t *testing.T) {
	w := Wiki{root: t.TempDir()}
	if err := os.MkdirAll(filepath.Join(w.root, "系统", "工具"), 0700); err != nil {
		t.Fatal(err)
	}
	for key, src := range map[string]string{
		".obsiwiki.yaml": "folders:\n  系统: systems\n  系统/工具: systems/tools\n  草稿: drafts",
		"系统/工具/安装.md":    "---\nslug: install\n---\n正文",
	} {
		if err := os.WriteFile(filepath.Join(w.root, key), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.scan(); err != nil {
		t.Fatal(err)
	}
	if len(w.current.Load().Folders) != 2 {
		t.Fatal(w.current.Load().Folders)
	}
	for uri, to := range map[string]string{
		"/wiki/systems": "", "/wiki/systems/tools": "", "/wiki/systems/tools/install": "",
		"/wiki?folder=系统/工具&ref=1": "/wiki/systems/tools?ref=1",
		"/wiki/系统/工具/安装":           "/wiki/systems/tools/install",
		"/?note=系统/工具/安装.md":       "/wiki/systems/tools/install",
	} {
		r := httptest.NewRecorder()
		w.ServeHTTP(r, httptest.NewRequest("GET", uri, nil))
		if (to == "" && r.Code != 200) || (to != "" && (r.Code != 302 || r.Header().Get("Location") != to)) {
			t.Fatal(uri, r.Code, r.Header())
		}
	}
}

func makeVault(t *testing.T, files map[string]string) *Wiki {
	t.Helper()
	w := &Wiki{root: t.TempDir()}
	for k, v := range files {
		f := filepath.Join(w.root, k)
		if err := os.MkdirAll(filepath.Dir(f), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(v), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.scan(); err != nil {
		t.Fatal(err)
	}
	return w
}
func TestPinyinRouting(t *testing.T) {
	files := map[string]string{
		".obsiwiki.yaml": "routing: {mode: pinyin}",
		"技术笔记/Linux基础/Docker安装教程.md": "test",
		"📚 学习笔记/🎉.md":                "test",
		"文.md":                       "a", "闻.md": "b", "GitHub Actions.md": "c",
	}
	w := makeVault(t, files)
	x := w.current.Load()
	if x.notes["技术笔记/Linux基础/Docker安装教程.md"].Route != "/wiki/ji-shu-bi-ji/linux-ji-chu/docker-an-zhuang-jiao-cheng" || x.Folders["📚 学习笔记"] != "xue-xi-bi-ji" || x.notes["GitHub Actions.md"].Route != "/wiki/github-actions" {
		t.Fatal(x.Folders, x.routes)
	}
	seen := map[string]bool{}
	for _, n := range x.List {
		if !englishPath.MatchString(strings.TrimPrefix(n.Route, "/wiki/")) || seen[n.Route] {
			t.Fatal(n.Route)
		}
		seen[n.Route] = true
		raw, err := os.ReadFile(filepath.Join(w.root, n.Key))
		if err != nil || string(raw) != files[n.Key] {
			t.Fatal(n.Key)
		}
	}
	w2 := makeVault(t, files)
	for _, n := range x.List {
		if w2.current.Load().notes[n.Key].Route != n.Route {
			t.Fatal("unstable", n.Key)
		}
	}
}
func TestManualAndPermanent(t *testing.T) {
	for _, mode := range []string{"pinyin", "short", "original"} {
		w := makeVault(t, map[string]string{
			".obsiwiki.yaml": "routing: {mode: " + mode + "}\nfolders: {技术: tech}\nroutes: {技术/一.md: my/override}\n",
			"技术/一.md":        "---\nslug: other/path\n---\n1",
			"技术/二.md":        "---\nslug: My-Link\nid: stable_2\n---\n2",
			"技术/三.md":        "---\nslug: custom/path\n---\n3",
			"技术/四.md":        "---\nid: stable4\n---\n4",
			"五.md":           "5",
		})
		x := w.current.Load()
		for k, s := range map[string]string{"技术/一.md": "my/override", "技术/二.md": "tech/My-Link", "技术/三.md": "custom/path"} {
			if x.notes[k].Route != "/wiki/"+s {
				t.Fatal(mode, k, x.notes[k].Route)
			}
		}
		if x.notes["技术/四.md"].Route != map[string]string{"pinyin": "/wiki/tech/si", "original": wikiURL("技术/四"), "short": "/wiki/p/stable4"}[mode] {
			t.Fatal(mode, x.notes["技术/四.md"].Route)
		}
		if mode == "short" && !strings.HasPrefix(x.notes["五.md"].Route, "/wiki/p/") {
			t.Fatal("short")
		}
		a := httptest.NewRecorder()
		w.ServeHTTP(a, httptest.NewRequest("GET", "/wiki/p/stable_2?ref=1", nil))
		if a.Code != 302 || a.Header().Get("Location") != "/wiki/tech/My-Link?ref=1" {
			t.Fatal(mode, a.Header())
		}
	}
}
func TestAutoOptions(t *testing.T) {
	w := makeVault(t, map[string]string{
		".obsiwiki.yaml": "routing: {mode: pinyin, lowercase: false, separator: '_', redirect: false}\n",
		"Linux 文档.md":    "---\nid: dup\n---\nx", "写作.md": "---\nid: dup\n---\ny",
		"其他.md": "---\nslug: xie_zuo\n---\nz",
	})
	x := w.current.Load()
	if x.notes["Linux 文档.md"].Route != "/wiki/Linux_wen_dang" || x.notes["写作.md"].Permalink != "" || x.notes["其他.md"].Route != "/wiki/xie_zuo" || x.notes["写作.md"].Route == "/wiki/xie_zuo" {
		t.Fatal(x.routes)
	}
	a := httptest.NewRecorder()
	w.ServeHTTP(a, httptest.NewRequest("GET", "/wiki/写作", nil))
	if a.Code != 200 {
		t.Fatal(a.Code)
	}
}
func TestAssignIDsMixedNewlines(t *testing.T) {
	src := "---\nslug: hello\n---\n# Demo\r\nbody"
	data, err := withID([]byte(src), "abc")
	if err != nil || string(data) != "---\nid: abc\n"+src[4:] {
		t.Fatalf("unexpected metadata or body: %q, %v", data, err)
	}
}

func TestAssignIDs(t *testing.T) {
	files := map[string]string{"a.md": "\ufeff---\r\nslug: hello\r\n---\r\n# Demo\r\nbody", "b.md": "正文", "c.md": "---\nid: mine\n---\nC", "d.md": "---\ndraft: true\n---\nD"}
	w := makeVault(t, files)
	read := func(k string) string {
		b, e := os.ReadFile(filepath.Join(w.root, k))
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	if err := w.assignIDs(false); err != nil {
		t.Fatal(err)
	}
	for k, v := range files {
		if read(k) != v {
			t.Fatal("preview changed file")
		}
	}
	if err := w.assignIDs(true); err != nil {
		t.Fatal(err)
	}
	if err := w.scan(); err != nil {
		t.Fatal(err)
	}
	x := w.current.Load()
	if read("d.md") != files["d.md"] || read("c.md") != files["c.md"] || !strings.HasPrefix(read("a.md"), "\ufeff---\r\nid: ") || x.notes["a.md"].Route != "/wiki/hello" {
		t.Fatal("lost metadata")
	}
	before := read("b.md")
	if err := w.assignIDs(true); err != nil || before != read("b.md") {
		t.Fatal("not idempotent")
	}
	link := x.notes["b.md"].Permalink
	if link == "" {
		t.Fatal("missing permalink")
	}
	if err := os.Rename(filepath.Join(w.root, "b.md"), filepath.Join(w.root, "moved.md")); err != nil {
		t.Fatal(err)
	}
	if err := w.scan(); err != nil {
		t.Fatal(err)
	}
	if w.current.Load().notes["moved.md"].Permalink != link {
		t.Fatal("broken permalink")
	}
}

func TestOriginalDefault(t *testing.T) {
	for _, config := range []string{"", "routing: {redirect: true}", "routing: {mode: original}"} {
		files := map[string]string{
			"技术笔记/Linux 基础/C# 入门 100%.md": "# 不同的标题",
			"技术笔记/示例.md":                  "---\nslug: Keep-Me\n---\nbody",
			"文.md":                        "1", "闻.md": "2", "FAQ.md": "3", "FAQ/Guide.md": "4",
		}
		if config != "" {
			files[".obsiwiki.yaml"] = config
		}
		w := makeVault(t, files)
		x := w.current.Load()
		if x.Folders["技术笔记/Linux 基础"] != "技术笔记/Linux 基础" || x.Folders["FAQ"] != "" {
			t.Fatal(x.Folders)
		}
		for _, n := range x.List {
			s := pathFor(n.Key)
			if n.Key == "技术笔记/示例.md" {
				s = "技术笔记/Keep-Me"
			}
			if n.Route != wikiURL(s) {
				t.Fatal(n.Route, s)
			}
			rr := httptest.NewRecorder()
			w.ServeHTTP(rr, httptest.NewRequest("GET", n.Route, nil))
			if rr.Code != 200 {
				t.Fatal(n.Route, rr.Code)
			}
		}
	}
}

func TestRankedSearch(t *testing.T) {
	x := Index{}
	for i := 0; i < 65; i++ {
		x.List = append(x.List, parseNote("杂记.md", []byte("网络配置 家庭组网")))
	}
	x.List = append(x.List, parseNote("家庭组网/清单.md", []byte("清单")), parseNote("家庭组网.md", []byte("网络配置")))
	for _, q := range []string{"家庭组网", "jiatingzuwang", "JTZW", "jtzW 网络配置"} {
		hits := x.search(q)
		if len(hits) == 0 || hits[0]["title"] != "家庭组网" {
			t.Fatalf("%s: %v", q, hits)
		}
		if q == "家庭组网" && (len(hits) != 60 || hits[1]["title"] != "清单") {
			t.Fatal("path rank or cap")
		}
	}
	if len(x.search("jtzw 未命中")) != 0 {
		t.Fatal("all terms required")
	}
}

func TestImportedReferences(t *testing.T) {
	d := extractLinks("<aside>提示 [[说明]]</aside>\n\n[参考][id]\n\n[id]: other.md\n\nhttps://example.notion.site/old")
	if len(d.refs) != 3 || d.refs[0].raw != "说明" || d.refs[1].raw != "other.md" || d.refs[2].raw != "https://example.notion.site/old" {
		t.Fatalf("%+v", d.refs)
	}
}
func TestLinksAndReadOnlyHealth(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"Unraid/硬件.md": "---\nid: server\n---\n# 硬件\n## 内存\n[[软件]]",
		"Unraid/软件.md": "[[硬件#内存|配置]] ![[硬件]] [主机](硬件.md) [[软件]] ![[pic.png]]\n\n" + "\"`[[代码]]`\"" + "\n\n~~~md\n[[演示]]\n~~~",
		"其他/硬件.md":     "无",
		"总览.md":        "[[硬件]] [软件](Unraid/%E8%BD%AF%E4%BB%B6.md) [机器](/wiki/p/server) [旧链接](https://www.notion.so/server?token=secret) [[不存在]] ![[404.jpg]] [[草稿]]",
		"草稿.md":        "---\ndraft: true\n---\n[[软件]]",
		"异常.md":        "---\ntitle: [\n---\n[[软件]]",
		"重复1.md":       "---\nid: dup\nslug: same\n---\n[官网](https://example.com)",
		"重复2.md":       "---\nid: dup\nslug: same\n---\n无",
		"pic.png":      "sample", "unused.png": "sample",
	}
	for k, body := range files {
		f := filepath.Join(dir, k)
		if err := os.MkdirAll(filepath.Dir(f), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	w := &Wiki{root: dir}
	if err := w.scan(); err != nil {
		t.Fatal(err)
	}
	x := w.current.Load()
	for k, want := range map[string]string{"Unraid/硬件.md": "Unraid/软件.md", "Unraid/软件.md": "Unraid/硬件.md", "总览.md": "Unraid/软件.md,Unraid/硬件.md"} {
		if got := strings.Join(x.notes[k].Links, ","); got != want {
			t.Errorf("%s: %q", k, got)
		}
	}
	var report strings.Builder
	x.report(&report)
	for _, want := range []string{"同名目标不明确", "Notion 待迁移", "不存在", "图片缺失", "unused.png", "YAML 无效", "永久 ID 重复", "自定义地址重复", "孤立笔记"} {
		if !strings.Contains(report.String(), want) {
			t.Errorf("missing %s: %s", want, report.String())
		}
	}
	for _, bad := range []string{"代码", "演示", "小节需核对", "pic.png", "secret", "官网"} {
		if strings.Contains(report.String(), bad) {
			t.Errorf("unexpected %s: %s", bad, report.String())
		}
	}
	rr := httptest.NewRecorder()
	w.ServeHTTP(rr, httptest.NewRequest("GET", "/api/index", nil))
	for _, private := range []string{"草稿.md", "异常.md", "notion.so", "findings"} {
		if strings.Contains(rr.Body.String(), private) {
			t.Fatal("private report exposed", private)
		}
	}
	for k, body := range files {
		data, err := os.ReadFile(filepath.Join(dir, k))
		if err != nil || string(data) != body {
			t.Fatal("file changed", k)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "Unraid/硬件.md"), []byte("不再引用"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := w.scan(); err != nil {
		t.Fatal(err)
	}
	y := w.current.Load()
	if len(y.notes["Unraid/硬件.md"].Links) != 0 || len(x.notes["Unraid/硬件.md"].Links) != 1 || !y.invalid["异常.md"] {
		t.Fatal("snapshot or refresh")
	}
}

func TestSiteConfigContract(t *testing.T) {
	w := Wiki{root: t.TempDir()}
	save := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(w.root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	save("a.md", "---\ncustom: keep\nid: stable\n---\n# A\n[[b]]")
	save("b.md", "[[a]]")
	load := func(config string) *Index {
		t.Helper()
		save(".obsiwiki.yaml", config)
		if err := w.scan(); err != nil {
			t.Fatal(err)
		}
		idx := w.current.Load()
		if err := idx.checkConfig(w.root); err != nil {
			t.Fatal(err)
		}
		return idx
	}
	first := load("banner:\n  label: Old\n  links: [{name: A, url: /wiki/a}]\n")
	if len(first.findings) != 0 || len(first.Banner.Links) != 1 {
		t.Fatal(first.findings)
	}
	for _, bad := range []string{"routing: [", "routing: {mode: invalid}", "routing: {separator: '/'}", "nav: 3", "sort: name\nsort: date_desc"} {
		save(".obsiwiki.yaml", bad)
		if w.scan() == nil || w.current.Load() != first {
			t.Fatal("bad config replaced valid index", bad)
		}
	}
	next := load("sort: name\nnav: [a.md]\nrouting: {mode: original, redirect: false}\nroutes: {a.md: docs/a}\naliases: {old/a: a.md}\nhome: {recent: {enabled: false, limit: 3}}\nbanner: {title: New, items: [{label: A, url: /wiki/docs/a}]}")
	if len(next.findings) != 0 || next.Site != "New" || next.Redirect || next.Aliases["old/a"] != "a.md" || next.notes["a.md"].Route != "/wiki/docs/a" || next.notes["a.md"].Permalink != "/wiki/p/stable" {
		t.Fatal("configuration contract", next.findings)
	}
	typo := load("sort: descc\nhome: {recent: {limit: -1, enabld: true}}\nroutes: {missing.md: lost}\naliases: {old: gone.md}\nfolders: {docs: 'Bad Path'}\n---\nnav: []")
	var report strings.Builder
	typo.report(&report)
	for _, field := range []string{"descc", "enabld", "home.recent.limit", "missing.md", "gone.md", "Bad Path", "额外文档"} {
		if !strings.Contains(report.String(), field) {
			t.Fatal(field, report.String())
		}
	}
}

func TestConcurrentReadersDuringRefresh(t *testing.T) {
	w := Wiki{root: t.TempDir()}
	update := func(body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(w.root, "a.md"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		if err := w.scan(); err != nil {
			t.Fatal(err)
		}
	}
	update("# Alpha\nfirst")
	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, url := range []string{"/api/index", "/api/search?q=Alpha", "/api/note?note=a.md", "/api/version"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 100; i++ {
				rr := httptest.NewRecorder()
				w.ServeHTTP(rr, httptest.NewRequest("GET", url, nil))
				if rr.Code != 200 || !json.Valid(rr.Body.Bytes()) {
					t.Errorf("partial response for %s", url)
					return
				}
			}
		}()
	}
	close(start)
	defer wg.Wait()
	for i := 1; i <= 20; i++ {
		update("# Alpha\n[[a]] " + strings.Repeat("x", i))
	}
}

func TestSecurityAndEdgeRegressions(t *testing.T) {
	// 1. id: null / id: ~ must not become literal permalink /wiki/p/null; non-scalar id warns.
	w := makeVault(t, map[string]string{
		".obsiwiki.yaml": "routing: {mode: pinyin}\n",
		"null-id.md":     "---\nid: null\n---\nhello",
		"tilde-id.md":    "---\nid: ~\n---\nworld",
		"seq-id.md":      "---\nid: [a, b]\n---\nbad",
		"Note.MD":        "---\nslug: upper-ext\n---\nupper",
		"技术/文档.md":       "---\nslug: gong-ju\n---\noverride",
		"技术/工具/安装.md":    "child",
		"技术/工具/子目录/项.md": "grandchild",
		"target.md":      "## [[other|别名]]\n正文",
		"other.md":       "hi",
		"ref.md":         "[[target#别名]]",
		"pic.png":        "sample",
	})
	x := w.current.Load()
	if x.notes["null-id.md"].Permalink != "" || x.notes["tilde-id.md"].Permalink != "" || x.notes["seq-id.md"].Permalink != "" {
		t.Fatalf("unexpected permalink for null/invalid id: %+v %+v %+v", x.notes["null-id.md"], x.notes["tilde-id.md"], x.notes["seq-id.md"])
	}
	// 2. Single-segment slug colliding with subfolder route in pinyin mode must keep all routes valid English.
	if x.notes["技术/文档.md"].Route != "/wiki/ji-shu/gong-ju" {
		t.Fatalf("unexpected note route: %s", x.notes["技术/文档.md"].Route)
	}
	if x.Folders["技术/工具"] == "" || !englishPath.MatchString(x.Folders["技术/工具"]) {
		t.Fatalf("folder lost english route: %v", x.Folders)
	}
	for _, k := range []string{"技术/工具/安装.md", "技术/工具/子目录/项.md"} {
		slug := strings.TrimPrefix(x.notes[k].Route, "/wiki/")
		if !englishPath.MatchString(slug) {
			t.Fatalf("non-english child route for %s: %s", k, x.notes[k].Route)
		}
	}
	// 3. Uppercase .MD extension redirects like .md.
	rr := httptest.NewRecorder()
	w.ServeHTTP(rr, httptest.NewRequest("GET", "/?note=Note.MD", nil))
	if rr.Code != 302 || rr.Header().Get("Location") != "/wiki/upper-ext" {
		t.Fatalf("uppercase .MD redirect failed: %d %v", rr.Code, rr.Header())
	}
	// 4. HTTP method guard & Referrer-Policy header.
	rrPost := httptest.NewRecorder()
	w.ServeHTTP(rrPost, httptest.NewRequest("POST", "/api/index", nil))
	if rrPost.Code != 405 || rrPost.Header().Get("Allow") != "GET, HEAD" || rrPost.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("method guard or headers failed: %d %v", rrPost.Code, rrPost.Header())
	}
	// 5. /asset sets Cache-Control: no-cache and Last-Modified for conditional requests.
	rrImg := httptest.NewRecorder()
	w.ServeHTTP(rrImg, httptest.NewRequest("GET", "/asset?file=pic.png", nil))
	if rrImg.Code != 200 || rrImg.Header().Get("Cache-Control") != "no-cache" || rrImg.Header().Get("Last-Modified") == "" {
		t.Fatalf("asset caching headers failed: %d %v", rrImg.Code, rrImg.Header())
	}
	// 6. Search rejects excessive word count (>20) to prevent amplification.
	if hits := x.search(strings.Repeat("a ", 25)); len(hits) != 0 {
		t.Fatalf("expected empty hits for >20 search terms, got %d", len(hits))
	}
	// 7. Heading containing wiki link alias matches without false warning.
	var report strings.Builder
	x.report(&report)
	if strings.Contains(report.String(), "小节需核对") {
		t.Fatalf("unexpected heading warning: %s", report.String())
	}
	if !strings.Contains(report.String(), "永久 ID 格式异常") {
		t.Fatalf("expected non-scalar id warning: %s", report.String())
	}
	// 8. assign-ids handles empty front matter cleanly and rejects unclosed ---.
	if out, err := withID([]byte("---\n---\nbody"), "abc12345"); err != nil || string(out) != "---\nid: abc12345\n---\nbody" {
		t.Fatalf("empty front matter withID failed: %q %v", out, err)
	}
	if _, err := withID([]byte("---\n\n# Title\nBody"), "abc12345"); err == nil {
		t.Fatal("expected error on unclosed front matter")
	}
}

func TestHealthzETagSSRAndTags(t *testing.T) {
	w := makeVault(t, map[string]string{
		".obsiwiki.yaml": "banner: {title: MyWiki}\nhome: {subtitle: 首页简介}\n",
		"运维/Docker.md":   "---\ntitle: Docker <部署>\ntags: [Docker, homelab/server]\n---\n正文包含 #docker #网络/路由 #123 `#code` 和 https://example.com#frag\n\n```sh\n#not-a-tag\n```\n",
		"纯文.md":          "---\ntags: \"note, 阅读\"\n---\n你好 world 2026 https://example.com/a/b/c",
	})

	// 1. /healthz and /favicon.ico
	rrHealth := httptest.NewRecorder()
	w.ServeHTTP(rrHealth, httptest.NewRequest("GET", "/healthz", nil))
	if rrHealth.Code != 200 || rrHealth.Body.String() != "ok\n" {
		t.Fatalf("unexpected /healthz: %d %q", rrHealth.Code, rrHealth.Body.String())
	}
	rrFav := httptest.NewRecorder()
	w.ServeHTTP(rrFav, httptest.NewRequest("GET", "/favicon.ico", nil))
	if rrFav.Code != 302 || rrFav.Header().Get("Location") != "/assets/obsiwiki-v1.svg" {
		t.Fatalf("unexpected /favicon.ico: %d %v", rrFav.Code, rrFav.Header())
	}

	// 2. /api/index ETag & 304 Not Modified
	rrIdx := httptest.NewRecorder()
	w.ServeHTTP(rrIdx, httptest.NewRequest("GET", "/api/index", nil))
	etag := rrIdx.Header().Get("ETag")
	if rrIdx.Code != 200 || etag == "" || rrIdx.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("missing ETag headers: %d %v", rrIdx.Code, rrIdx.Header())
	}
	for _, headerVal := range []string{etag, "W/" + etag} {
		req304 := httptest.NewRequest("GET", "/api/index", nil)
		req304.Header.Set("If-None-Match", headerVal)
		rr304 := httptest.NewRecorder()
		w.ServeHTTP(rr304, req304)
		if rr304.Code != 304 || rr304.Body.Len() != 0 {
			t.Fatalf("expected 304 for %s, got %d (%d bytes)", headerVal, rr304.Code, rr304.Body.Len())
		}
	}

	// 3. SSR <title> & OpenGraph metadata with escaping
	rrNote := httptest.NewRecorder()
	w.ServeHTTP(rrNote, httptest.NewRequest("GET", "/wiki/%E8%BF%90%E7%BB%B4/Docker", nil))
	body := rrNote.Body.String()
	for _, want := range []string{
		"<title>Docker &lt;部署&gt; · MyWiki</title>",
		`property="og:title" content="Docker &lt;部署&gt; · MyWiki"`,
		`property="og:type" content="article"`,
		`name="description"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing SSR meta %q in:\n%s", want, body)
		}
	}
	rrHome := httptest.NewRecorder()
	w.ServeHTTP(rrHome, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(rrHome.Body.String(), "<title>MyWiki</title>") || !strings.Contains(rrHome.Body.String(), "首页简介") {
		t.Fatalf("unexpected home SSR meta: %s", rrHome.Body.String())
	}

	// 4. Tags (frontmatter + inline, ignoring code/digits/URLs) and word count
	x := w.current.Load()
	dockerNote := x.notes["运维/Docker.md"]
	wantTags := []string{"Docker", "homelab/server", "网络/路由"}
	if strings.Join(dockerNote.Tags, ",") != strings.Join(wantTags, ",") {
		t.Fatalf("unexpected tags: got %v, want %v", dockerNote.Tags, wantTags)
	}
	plain := x.notes["纯文.md"]
	if strings.Join(plain.Tags, ",") != "note,阅读" {
		t.Fatalf("unexpected scalar tags: %v", plain.Tags)
	}
	if plain.Words != 4 { // 你 + 好 + world + 2026 (URL skipped)
		t.Fatalf("unexpected word count: got %d, want 4", plain.Words)
	}

	// 5. Tag search (#prefix and nested tag)
	if hits := x.search("#homelab"); len(hits) != 1 || hits[0]["key"] != "运维/Docker.md" {
		t.Fatalf("nested tag search failed: %v", hits)
	}
	if hits := x.search("#网络/路由"); len(hits) != 1 || hits[0]["key"] != "运维/Docker.md" {
		t.Fatalf("cjk tag search failed: %v", hits)
	}
	if hits := x.search("#not-a-tag"); len(hits) != 0 {
		t.Fatalf("code block tag should not match: %v", hits)
	}
}

func TestTrustedImageHostsConfig(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("![ok](https://4b5aa40.webp.li/a.png)\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".obsiwiki.yaml"), []byte("images:\n  trusted_hosts:\n    - 4b5aa40.webp.li\n    - '*.example.net'\n    - '4B5AA40.WEBP.LI'\n    - 'https://bad.host/path'\n"), 0644); err != nil {
		t.Fatal(err)
	}
	w := &Wiki{root: dir}
	if err := w.scan(); err != nil {
		t.Fatal(err)
	}
	idx := w.current.Load()
	if len(idx.TrustedImageHosts) != 2 || idx.TrustedImageHosts[0] != "4b5aa40.webp.li" || idx.TrustedImageHosts[1] != "*.example.net" {
		t.Fatalf("unexpected trusted hosts: %v", idx.TrustedImageHosts)
	}
	if err := idx.checkConfig(dir); err != nil {
		t.Fatal(err)
	}
	foundWarn := false
	for _, f := range idx.findings {
		if f.kind == "可信图床域名格式异常" && f.target == "https://bad.host/path" {
			foundWarn = true
		}
	}
	if !foundWarn {
		t.Fatalf("expected invalid trusted host warning, got %v", idx.findings)
	}
}

func TestNoInlineFontAssets(t *testing.T) {
	entries, err := fs.ReadDir(static, "dist/assets")
	if err != nil {
		t.Fatal(err)
	}
	cssCount := 0
	foundSize3Woff2 := false
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, "KaTeX_Size3-Regular-") && strings.HasSuffix(name, ".woff2") {
			foundSize3Woff2 = true
		}
		if !strings.HasSuffix(name, ".css") {
			continue
		}
		cssCount++
		data, err := static.ReadFile("dist/assets/" + name)
		if err != nil {
			t.Fatal(err)
		}
		lower := strings.ToLower(string(data))
		if strings.Contains(lower, "data:font/") || strings.Contains(lower, "data:application/font") {
			t.Fatalf("CSS asset %s contains inlined font data URI blocked by CSP", name)
		}
	}
	if cssCount == 0 {
		t.Fatal("expected at least one built CSS asset in dist/assets")
	}
	if !foundSize3Woff2 {
		t.Fatal("expected KaTeX_Size3-Regular .woff2 to be emitted as a static asset")
	}
}

func TestHealthcheck(t *testing.T) {
	for _, tc := range []struct {
		host, port, want string
	}{
		{"", "8138", "http://127.0.0.1:8138/healthz"},
		{"0.0.0.0", "8138", "http://127.0.0.1:8138/healthz"},
		{"127.0.0.1", "9000", "http://127.0.0.1:9000/healthz"},
		{"::", "8138", "http://[::1]:8138/healthz"},
		{"::1", "8138", "http://[::1]:8138/healthz"},
		{"[::1]", "8138", "http://[::1]:8138/healthz"},
	} {
		if got := healthcheckURL(tc.host, tc.port); got != tc.want {
			t.Fatalf("healthcheckURL(%q, %q) = %q, want %q", tc.host, tc.port, got, tc.want)
		}
	}

	hostPort := func(rawURL string) (string, string) {
		t.Helper()
		u, err := url.Parse(rawURL)
		if err != nil {
			t.Fatal(err)
		}
		h, p, err := net.SplitHostPort(u.Host)
		if err != nil {
			t.Fatal(err)
		}
		return h, p
	}

	w := makeVault(t, map[string]string{"a.md": "hello"})
	okSrv := httptest.NewServer(w)
	h, p := hostPort(okSrv.URL)
	if err := runHealthcheck(h, p); err != nil {
		okSrv.Close()
		t.Fatalf("expected healthy server to pass healthcheck: %v", err)
	}
	okSrv.Close()
	if err := runHealthcheck(h, p); err == nil {
		t.Fatal("expected closed server to fail healthcheck")
	}

	failSrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer failSrv.Close()
	fh, fp := hostPort(failSrv.URL)
	if err := runHealthcheck(fh, fp); err == nil {
		t.Fatal("expected 503 server to fail healthcheck")
	}

	redirSrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		http.Redirect(rw, r, "/ok", http.StatusFound)
	}))
	defer redirSrv.Close()
	rh, rp := hostPort(redirSrv.URL)
	if err := runHealthcheck(rh, rp); err == nil {
		t.Fatal("expected redirect server to fail healthcheck")
	}
}

func TestStaticAssetsSecurityAndHeaders(t *testing.T) {
	w := makeVault(t, map[string]string{"a.md": "hello"})

	// Traversal out of /assets/, directory listings, and missing assets must return 404 with Cache-Control: no-store.
	for _, uri := range []string{
		"/assets/../pinyin.txt",
		"/assets/../index.html",
		"/assets/../theme-init.js",
		"/assets/",
		"/assets/emoji-v1/",
		"/assets/emoji-v1",
		"/assets/does-not-exist.js",
	} {
		req := httptest.NewRequest("GET", "/", nil)
		req.URL.Path = uri
		rr := httptest.NewRecorder()
		w.ServeHTTP(rr, req)
		if rr.Code != http.StatusNotFound {
			t.Fatalf("%s: expected 404, got %d (%q)", uri, rr.Code, rr.Body.String())
		}
		if cc := rr.Header().Get("Cache-Control"); cc != "no-store" {
			t.Fatalf("%s: expected Cache-Control no-store on 404, got %q", uri, cc)
		}
		if xfo := rr.Header().Get("X-Frame-Options"); xfo != "DENY" {
			t.Fatalf("%s: expected X-Frame-Options DENY, got %q", uri, xfo)
		}
		if csp := rr.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "form-action 'none'") {
			t.Fatalf("%s: expected form-action 'none' in CSP, got %q", uri, csp)
		}
	}

	// Valid static font asset must return 200 with font/woff2 and immutable caching.
	entries, err := fs.ReadDir(static, "dist/assets")
	if err != nil {
		t.Fatal(err)
	}
	var fontAsset string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "KaTeX_Size3-Regular-") && strings.HasSuffix(e.Name(), ".woff2") {
			fontAsset = "/assets/" + e.Name()
			break
		}
	}
	if fontAsset == "" {
		t.Fatal("missing KaTeX_Size3-Regular .woff2 in dist/assets")
	}
	rrFont := httptest.NewRecorder()
	w.ServeHTTP(rrFont, httptest.NewRequest("GET", fontAsset, nil))
	if rrFont.Code != http.StatusOK || !strings.HasPrefix(rrFont.Header().Get("Content-Type"), "font/woff2") || rrFont.Header().Get("Cache-Control") != "public,max-age=31536000,immutable" {
		t.Fatalf("unexpected font asset response: %d %v", rrFont.Code, rrFont.Header())
	}
}

func TestDraftFrontMatterFailClosedAndAssetTOCTOU(t *testing.T) {
	w := makeVault(t, map[string]string{
		"pub.md":           "---\ntitle: Public\n---\nvisible",
		"space-draft.md":   "---   \ndraft: true\n---\nsecret1",
		"tab-unpub.md":     "---\t\npublish: false\n---\nsecret2",
		"cap-draft.md":     "---\nDraft: true\n---\nsecret3",
		"cap-unpub.md":     "---\nPublish: false\n---\nsecret4",
		"bad-cap-draft.md": "---\nDraft: \"maybe\"\n---\nsecret5",
		"pic.png":          "sample-image",
	})
	x := w.current.Load()
	if len(x.List) != 1 || x.List[0].Key != "pub.md" {
		t.Fatalf("expected only pub.md to be published, got %+v", x.List)
	}
	if !x.invalid["bad-cap-draft.md"] {
		t.Fatal("expected bad-cap-draft.md to be marked invalid")
	}

	// withID must also recognize opening --- with trailing spaces without duplicating front matter.
	out, err := withID([]byte("---  \nslug: hello\n---\nbody"), "abc12345")
	if err != nil || string(out) != "---\nid: abc12345\nslug: hello\n---\nbody" {
		t.Fatalf("withID trailing-space front matter failed: %q %v", out, err)
	}

	// TOCTOU: if an indexed image is replaced by a directory or symlink before rescan, /asset must refuse it.
	picPath := filepath.Join(w.root, "pic.png")
	if err := os.Remove(picPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(picPath, 0700); err != nil {
		t.Fatal(err)
	}
	rrDir := httptest.NewRecorder()
	w.ServeHTTP(rrDir, httptest.NewRequest("GET", "/asset?file=pic.png", nil))
	if rrDir.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when /asset target becomes a directory, got %d", rrDir.Code)
	}
	if err := os.Remove(picPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(w.root, "cap-draft.md"), picPath); err == nil {
		rrSym := httptest.NewRecorder()
		w.ServeHTTP(rrSym, httptest.NewRequest("GET", "/asset?file=pic.png", nil))
		if rrSym.Code != http.StatusNotFound {
			t.Fatalf("expected 404 when /asset target becomes a symlink, got %d", rrSym.Code)
		}
	}
}
