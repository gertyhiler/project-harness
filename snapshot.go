package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"syscall"
	"unicode/utf8"
)

const limit = 1 << 20

type input struct {
	Mode   uint32 `json:"mode,omitempty"`
	Digest string `json:"digest,omitempty"`
	Error  string `json:"error,omitempty"`
	Bytes  int    `json:"bytes,omitempty"`
}
type snapshot struct {
	root      *os.Root
	entries   map[string]input
	texts     map[string]string
	names     map[string][]string
	remaining int
}

func openRoot(p string) (*os.Root, error) {
	i, e := os.Lstat(p)
	if e != nil {
		return nil, e
	}
	if !i.IsDir() {
		return nil, fmt.Errorf("expected real directory: %s", p)
	}
	return os.OpenRoot(p)
}

// Reject links in every component, including links to other files inside the checkout.
func checkPath(r *os.Root, p string) error {
	if !fs.ValidPath(p) || p == "." {
		return fs.ErrInvalid
	}
	part := ""
	for _, component := range strings.Split(p, "/") {
		part = path.Join(part, component)
		i, e := r.Lstat(part)
		if e != nil {
			if errors.Is(e, fs.ErrNotExist) {
				continue
			}
			return e
		}
		if i.Mode()&fs.ModeSymlink != 0 {
			return fs.ErrInvalid
		}
	}
	return nil
}
func (s *snapshot) load(p string, dir, list bool) (result error) {
	if err := checkPath(s.root, p); err != nil {
		return err
	}
	i, err := s.root.Lstat(p)
	if err != nil {
		return err
	}
	stat := i.Sys().(*syscall.Stat_t)
	meta := input{Mode: uint32(stat.Mode)}
	if dir {
		if !i.IsDir() {
			return fs.ErrInvalid
		}
		names := []string{}
		if list {
			f, e := s.root.OpenFile(p, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY, 0)
			if e != nil {
				return e
			}
			defer func() { result = errors.Join(result, f.Close()) }()
			names, e = f.Readdirnames(1025)
			if (e != nil && e != io.EOF) || len(names) > 1024 {
				return fs.ErrInvalid
			}
			slices.Sort(names)
			s.names[p] = names
		}
		meta.Digest = hash(names)
	} else {
		if !i.Mode().IsRegular() || stat.Nlink != 1 || i.Size() > int64(min(limit, s.remaining)) {
			return fs.ErrInvalid
		}
		f, e := s.root.OpenFile(p, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if e != nil {
			return e
		}
		defer func() { result = errors.Join(result, f.Close()) }()
		info, e := f.Stat()
		if e != nil || !os.SameFile(i, info) {
			return fs.ErrInvalid
		}
		data, e := io.ReadAll(io.LimitReader(f, i.Size()+1))
		if e != nil {
			return e
		}
		after, e := f.Stat()
		if e != nil || len(data) != int(i.Size()) || !after.ModTime().Equal(i.ModTime()) || !utf8.Valid(data) {
			return fs.ErrInvalid
		}
		s.remaining -= len(data)
		s.texts[p] = string(data)
		meta.Digest = hash(string(data))
		meta.Bytes = len(data)
	}
	s.entries[p] = meta
	return nil
}
func (s *snapshot) read(p string, dir, list bool) string {
	if _, seen := s.entries[p]; !seen {
		if err := s.load(p, dir, list); err != nil {
			code := "unsupported"
			if errors.Is(err, fs.ErrNotExist) {
				code = "missing"
			}
			s.entries[p] = input{Error: code}
		}
	}
	return s.texts[p]
}
func (s *snapshot) file(p string) string   { return s.read(p, false, false) }
func (s *snapshot) list(p string) []string { s.read(p, true, true); return s.names[p] }
func (s *snapshot) state(p string) string {
	switch s.entries[p].Error {
	case "missing":
		return "fail"
	case "":
		return "pass"
	default:
		return "unknown"
	}
}

// Reject duplicate keys at any depth before decoding a registry or evidence.
func decode(b []byte, v any) error {
	if !utf8.Valid(b) {
		return fs.ErrInvalid
	}
	d := json.NewDecoder(bytes.NewReader(b))
	var value func(int) error
	value = func(depth int) error {
		if depth > 96 {
			return fs.ErrInvalid
		}
		t, e := d.Token()
		if e != nil {
			return e
		}
		if t != json.Delim('{') && t != json.Delim('[') {
			return nil
		}
		keys := map[string]bool{}
		for d.More() {
			if t == json.Delim('{') {
				k, e := d.Token()
				if e != nil {
					return e
				}
				key, ok := k.(string)
				if !ok || keys[key] {
					return fs.ErrInvalid
				}
				keys[key] = true
			}
			if e = value(depth + 1); e != nil {
				return e
			}
		}
		_, e = d.Token()
		return e
	}
	if err := value(0); err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}
func readJSON(p string, v any) (result error) {
	f, e := os.Open(p)
	if e != nil {
		return e
	}
	defer func() { result = errors.Join(result, f.Close()) }()
	b, e := io.ReadAll(io.LimitReader(f, 32*limit+1))
	if e != nil {
		return e
	}
	if len(b) > 32*limit {
		return fmt.Errorf("report too large")
	}
	return decode(b, v)
}
func cleanName(s string) bool {
	return s != "" && !strings.HasPrefix(s, ".") && strings.IndexFunc(s, func(r rune) bool { return r < 32 || r == 127 }) < 0
}
