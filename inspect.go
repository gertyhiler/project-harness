package main

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type scope struct {
	Runtime  string `json:"runtime"`
	Frontend string `json:"frontend"`
	Handoff  string `json:"handoff"`
}
type fact struct {
	Audit    string `json:"audit"`
	ID       string `json:"id"`
	State    string `json:"state"`
	Path     string `json:"path"`
	Line     *int   `json:"line"`
	Text     string `json:"fact"`
	Accepted *bool  `json:"acceptedFormat,omitempty"`
	Digest   string `json:"digest,omitempty"`
}
type report struct {
	Schema       int              `json:"schema"`
	Engine       string           `json:"engine"`
	Policy       string           `json:"policy"`
	PolicyDigest string           `json:"policyDigest"`
	Snapshot     string           `json:"snapshot"`
	Scope        scope            `json:"scope"`
	Inputs       map[string]input `json:"inputs"`
	Audit        []question       `json:"audit"`
	Facts        []fact           `json:"facts"`
	Graph        graph            `json:"context"`
}
type inspector struct {
	*snapshot
	*report
	book handbook
}

func (a *inspector) add(q int, id, state, p, msg string, line ...int) {
	f := fact{Audit: fmt.Sprintf("A%02d", q), ID: id, State: state, Path: p, Text: msg}
	if len(line) > 0 && line[0] > 0 {
		f.Line = &line[0]
	}
	a.Facts = append(a.Facts, f)
}
func (a *inspector) presence(q int, id, p string, dir bool) string {
	raw := a.read(p, dir, dir && p == ".agents/skills")
	state := a.state(p)
	a.add(q, id, state, p, map[string]string{"pass": "путь найден", "fail": "путь отсутствует", "unknown": "проверить тип, доступ или лимит чтения"}[state])
	return raw
}
func inspect(book handbook, root string, opt scope, evidence string) (report, error) {
	var prev map[string]input
	r := report{Schema: 1, Engine: version, Policy: version, PolicyDigest: book.digest, Scope: opt, Audit: append([]question(nil), book.questions...)}
	for i := 0; i < 2; i++ {
		dir, e := openRoot(root)
		if e != nil {
			return report{}, e
		}
		s := &snapshot{dir, map[string]input{}, map[string]string{}, map[string][]string{}, 12 * limit}
		r.Inputs = s.entries
		r.Facts = nil
		r.Graph = graph{}
		a := inspector{s, &r, book}
		a.collect()
		if e = dir.Close(); e != nil {
			return report{}, e
		}
		if i == 1 && !maps.Equal(prev, r.Inputs) {
			return report{}, fmt.Errorf("inputs changed during inspection")
		}
		prev = r.Inputs
	}
	r.Snapshot = hash([]any{r.Scope, r.Inputs})
	if evidence != "" {
		if err := r.external(evidence); err != nil {
			return report{}, err
		}
	}
	for i, q := range r.Audit {
		states := map[string]bool{}
		for _, f := range r.Facts {
			if f.Audit == q.ID {
				states[f.State] = true
			}
		}
		state := "unknown"
		switch {
		case states["fail"]:
			state = "fail"
		case states["decision"]:
			state = "decision"
		case len(states) == 1 && states["na"]:
			state = "na"
		case q.ID == "A04" && len(states) == 1 && states["pass"]:
			state = "pass"
		}
		r.Audit[i].State = state
	}
	return r, nil
}
func (a *inspector) collect() {
	a.presence(1, "ROOT.01", "AGENTS.md", false)
	a.presence(3, "LAYER.01", ".agents/AGENTS.md", false)
	ignore := ".agents/.gitignore"
	raw := a.presence(5, "LAYER.02", ignore, false)
	for _, z := range strings.Fields("local tmp work prompts scripts skills") {
		a.presence(4, "zone."+z, ".agents/"+z, true)
	}
	if a.state(ignore) == "pass" {
		state := "unknown"
		if strings.TrimSpace(raw) == strings.TrimSpace(a.book.docs["templates/agent-layer/"+ignore]) {
			state = "pass"
		}
		a.add(5, "ignore.template", state, ignore, "сверить с образцом и индексом Git")
		for i, z := range strings.Fields("local work tmp prompts scripts") {
			for _, name := range []string{strings.Fields("example.env example.md example.log example.md example.py")[i], "README.md"} {
				p := z + "/" + name
				a.add(5, "ignore."+z+"."+name, ignoreState(raw, p, i < 3 && name != "README.md"), ignore, "проверить git check-ignore --no-index для .agents/"+p)
			}
		}
	}
	for _, z := range strings.Fields("local tmp work prompts scripts skills") {
		a.presence(5, "readme."+z, ".agents/"+z+"/README.md", false)
	}
	for i, n := range strings.Fields("ARCHITECTURE CODING_STANDARDS TESTING") {
		a.presence(26, fmt.Sprintf("DOC.%02d", 2*i+1), "docs/"+n+".md", false)
	}
	for _, n := range strings.Fields("workflows agents agents/workflows domain modules") {
		a.presence(27, "docs."+n, "docs/"+n, true)
	}
	for _, n := range strings.Fields("domain issue-tracker") {
		a.presence(29, "matt."+n, "docs/agents/"+n+".md", false)
	}
	a.engineering()
	a.roles()
	a.registry()
	a.stack()
	a.routes()
}

var simplePattern = regexp.MustCompile(`^!?/?[\w.*-]+(/[\w.*-]*)?$`)

func ignoreState(raw, p string, want bool) string {
	parent, child := false, false
	dir, name, _ := strings.Cut(p, "/")
	for _, line := range strings.Split(raw, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if len(line) > 256 || !simplePattern.MatchString(line) || strings.Contains(line, "**") {
			return "unknown"
		}
		flag := !strings.HasPrefix(line, "!")
		pattern := strings.TrimPrefix(line, "!")
		pat := strings.TrimPrefix(pattern, "/")
		if ok, _ := path.Match(strings.TrimSuffix(pat, "/"), dir); ok {
			parent = flag
		}
		target := p
		if !strings.Contains(pattern, "/") {
			target = name
		}
		if ok, _ := path.Match(pat, target); ok {
			child = flag
		}
	}
	if (parent || child) == want {
		return "pass"
	}
	return "decision"
}
func (a *inspector) roles() {
	dir := ".codex/agents"
	files := a.list(dir)
	if a.Scope.Runtime == "auto" {
		a.add(22, "runtime", "decision", dir, "подтвердить набор рантаймов")
		if files == nil {
			return
		}
	}
	type match struct {
		p string
		r role
	}
	found := map[string][]match{}
	incomplete := a.state(dir) == "unknown"
	for _, n := range files {
		if !strings.HasSuffix(n, ".toml") {
			continue
		}
		if !cleanName(n) {
			incomplete = true
			continue
		}
		p := dir + "/" + n
		var r role
		if toml.Unmarshal([]byte(a.file(p)), &r) != nil || r.Name == "" {
			incomplete = true
			a.add(22, "invalid."+n, "unknown", p, "проверить TOML и имя")
			continue
		}
		found[r.Name] = append(found[r.Name], match{p, r})
	}
	for _, ref := range a.book.roles {
		id := "ROLE." + ref.Name
		items := found[ref.Name]
		if len(items) != 1 {
			state := "fail"
			if len(items) == 0 && incomplete {
				state = "unknown"
			}
			a.add(22, id+".file", state, dir, fmt.Sprintf("ожидается одна роль, найдено %d", len(items)))
			continue
		}
		m := items[0]
		a.add(22, id+".file", "pass", m.p, "имя найдено")
		state := "pass"
		if m.r.Mode == "" {
			state = "unknown"
		} else if m.r.Mode != ref.Mode {
			state = "fail"
		}
		a.add(22, id+".mode", state, m.p, "ожидается "+ref.Mode)
		state = "pass"
		if m.r.Model != ref.Model || m.r.Effort != ref.Effort {
			state = "decision"
		}
		a.add(22, id+".model", state, m.p, "сверить локальную модель с образцом")
	}
}
func (a *inspector) stack() {
	for _, p := range strings.Fields("package.json go.mod Cargo.toml pyproject.toml index.html pnpm-workspace.yaml Package.swift packages/web/package.json") {
		raw := a.file(p)
		if a.state(p) != "pass" {
			continue
		}
		a.add(35, "signal."+p, "unknown", p, "признак стека, уточнить область")
		if strings.HasSuffix(p, "package.json") {
			var pkg struct{ Dependencies, DevDependencies map[string]any }
			if decode([]byte(raw), &pkg) != nil {
				a.add(35, "manifest."+p, "unknown", p, "проверить манифест")
				continue
			}
			for _, lib := range strings.Fields("react next vue svelte astro @angular/core") {
				if pkg.Dependencies[lib] != nil || pkg.DevDependencies[lib] != nil {
					a.add(35, "ui."+p+"."+lib, "unknown", p, "зависимость "+lib)
				}
			}
		}
	}
	switch a.Scope.Frontend {
	case "yes":
		a.presence(34, "DESIGN.02", "DESIGN.md", false)
	case "no":
		a.add(34, "DESIGN.01", "na", "--frontend no", "исключено")
	default:
		a.file("DESIGN.md")
		a.add(34, "DESIGN.01", "decision", "DESIGN.md", "указать --frontend yes для любого проекта с интерфейсом, иначе no")
	}
}
