package main

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"strings"
)

// Only the explicit assign-ids --write command ever changes notes.
func withID(src []byte, id string) ([]byte, error) {
	bom := []byte("\xef\xbb\xbf")
	body := bytes.TrimPrefix(src, bom)
	nl := "\n"
	if first, _, ok := bytes.Cut(body, []byte("\n")); ok && bytes.HasSuffix(first, []byte("\r")) {
		nl = "\r\n"
	}
	prefix := string(src[:len(src)-len(body)]) + "---" + nl + "id: " + id + nl
	if first, rest, hasNL := strings.Cut(string(body), nl); hasNL && strings.TrimRight(first, " \t") == "---" {
		lines := strings.Split(strings.ReplaceAll(string(body), "\r\n", "\n"), "\n")
		i := 1
		for i < len(lines) && strings.TrimSpace(lines[i]) != "---" {
			i++
		}
		if i == len(lines) {
			return nil, fmt.Errorf("unclosed front matter")
		}
		var fields map[string]any
		if err := yaml.Unmarshal([]byte(strings.Join(lines[1:i], "\n")), &fields); err != nil {
			return nil, err
		}
		for k := range fields {
			if strings.EqualFold(k, "id") {
				return nil, nil
			}
		}
		return []byte(prefix + rest), nil
	}
	return []byte(prefix + "---" + nl + string(body)), nil
}

func saveNote(file string, src, data []byte) error {
	info, err := os.Lstat(file)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file: %s", file)
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), ".obsiwiki-id-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Chmod(tmp.Name(), info.Mode().Perm()); err != nil {
		return err
	}
	if err = os.Chtimes(tmp.Name(), info.ModTime(), info.ModTime()); err != nil {
		return err
	}
	now, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if !bytes.Equal(now, src) {
		return fmt.Errorf("file changed: %s", file)
	}
	return os.Rename(tmp.Name(), file)
}
func (w *Wiki) assignIDs(write bool) error {
	x := w.current.Load()
	count := 0
	for _, n := range x.List {
		if n.id != "" {
			if n.Permalink == "" {
				fmt.Println("ID 无效、重复或地址冲突，已跳过", n.Key)
			}
			continue
		}
		file := filepath.Join(w.root, filepath.FromSlash(n.Key))
		src, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		var b [8]byte
		rand.Read(b[:])
		id := fmt.Sprintf("%x", b)
		data, err := withID(src, id)
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		if data == nil {
			continue
		}
		if check := parseNote(n.Key, data); check == nil || check.id != id || check.Body != n.Body || check.Title != n.Title {
			return fmt.Errorf("cannot safely add id to %s", file)
		}
		if write {
			if err := saveNote(file, src, data); err != nil {
				return err
			}
		}
		count++
		fmt.Println(n.Key)
	}
	if write {
		fmt.Printf("写入 %d 篇\n", count)
	} else {
		fmt.Printf("预览 %d 篇，未写入。追加 --write 才会写入。\n", count)
	}
	return nil
}
