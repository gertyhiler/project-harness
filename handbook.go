// Command ph audits a checkout and guides an agent through a complete adoption.
package main

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

const version = "0.2.3"

//go:embed README.md audit.md skills.md checklist.md inspector.md docs/product-lifecycle*.md docs/principles*.md base/*.md capabilities/*.md prompts/*.md all:templates
var files embed.FS

type question struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Text   string `json:"question"`
	Guide  string `json:"guide"`
	State  string `json:"state"`
	Next   string `json:"next"`
}
type skill struct {
	group, name, repo, ref, dir string
	line                        int
}
type role struct {
	Name   string
	Model  string
	Mode   string `toml:"sandbox_mode"`
	Effort string `toml:"model_reasoning_effort"`
}
type handbook struct {
	docs      map[string]string
	questions []question
	skills    []skill
	roles     []role
	targets   []string
	digest    string
}

func hash(v any) string {
	// Internal JSON-compatible structures only.
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

func loadBook(fsys fs.FS) (handbook, error) {
	h := handbook{docs: map[string]string{}}
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, e error) error {
		if e != nil || d.IsDir() {
			return e
		}
		b, e := fs.ReadFile(fsys, p)
		if e != nil {
			return e
		}
		h.docs[p] = string(b)
		if path.Ext(p) == ".toml" && strings.HasPrefix(p, "templates/codex-agents/") {
			var r role
			if e = toml.Unmarshal(b, &r); e != nil || r.Name == "" || r.Mode == "" {
				return fmt.Errorf("invalid role %s", p)
			}
			h.roles = append(h.roles, r)
		}
		return nil
	})
	if err != nil {
		return h, err
	}
	h.digest = hash(h.docs)
	lines := strings.Split(h.docs["audit.md"], "\n")
	marker := regexp.MustCompile(`^<!-- ph (A[0-9]+) (\S+) \| (.+) -->$`)
	seen := map[string]bool{}
	for i, line := range lines {
		if !strings.HasPrefix(line, "- [ ] ") {
			continue
		}
		if i == 0 {
			return h, fmt.Errorf("missing rule metadata")
		}
		m := marker.FindStringSubmatch(lines[i-1])
		if m == nil || seen[m[1]] || h.docs[m[2]] == "" {
			return h, fmt.Errorf("invalid audit.md:%d", i+1)
		}
		seen[m[1]] = true
		q := question{ID: m[1], Source: fmt.Sprintf("audit.md:%d", i+1), Text: line[6:], Guide: m[2], Next: m[3]}
		for j := i + 1; j < len(lines) && strings.HasPrefix(lines[j], "  "); j++ {
			q.Text += " " + strings.TrimSpace(lines[j])
		}
		h.questions = append(h.questions, q)
	}
	target := regexp.MustCompile("(?m)^\\| `([\\w-]+)` \\|")
	for _, m := range target.FindAllStringSubmatch(h.docs["base/makefile.md"], -1) {
		h.targets = append(h.targets, m[1])
	}
	group := "required"
	link := regexp.MustCompile(`^- \[([^]]+)\]\(https://github.com/([^/]+/[^/]+)/blob/([^)]*)/SKILL.md\)`)
	for i, l := range strings.Split(h.docs["skills.md"], "\n") {
		switch l {
		case "## Обязательные при условии":
			group = "handoff"
		case "## Одобренные для сценария":
			group = "scenario"
		case "## Одобренные для стека":
			group = "stack"
		}
		if m := link.FindStringSubmatch(l); m != nil {
			ref, dir, _ := strings.Cut(m[3], "/")
			if before, after, ok := strings.Cut(m[3], "/skills/"); ok {
				ref, dir = before, "skills/"+after
			}
			h.skills = append(h.skills, skill{group, m[1], m[2], ref, dir, i + 1})
		}
	}
	if len(h.questions) == 0 || len(h.targets) == 0 || len(h.skills) == 0 {
		return h, fmt.Errorf("empty handbook")
	}
	return h, nil
}

// Use the embedded file list even in development. Never walk arbitrary files
// (including .git or local secrets) from a developer's checkout.
type localEdition struct {
	embed.FS
	root *os.Root
}

func (l localEdition) ReadFile(p string) ([]byte, error) {
	if err := checkPath(l.root, p); err != nil {
		return nil, err
	}
	return l.root.ReadFile(p)
}
func developerBook(dir string) (handbook, error) {
	r, e := openRoot(dir)
	if e != nil {
		return handbook{}, e
	}
	h, e := loadBook(localEdition{files, r})
	return h, errors.Join(e, r.Close())
}
