package main

import (
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

type edge struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Kind     string `json:"kind"`
	Line     int    `json:"line,omitempty"`
	Anchor   string `json:"anchor,omitempty"`
	Evidence string `json:"evidence"`
}
type graph struct {
	Edges            []edge   `json:"edges"`
	Skills           []string `json:"skillFiles"`
	DescriptionBytes int      `json:"descriptionBytesEstimate"`
	RequiredBytes    int      `json:"requiredBytesEstimate"`
	Partial          bool     `json:"partial"`
}

var (
	links       = regexp.MustCompile("\\]\\(([^()\\s]+\\.md(?:#[^()\\s]*)?|#[^()\\s]+)(?:\\s+[^)]*)?\\)|`([^`\\s]+\\.md(?:#[^`\\s]*)?)`")
	fence       = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	conditional = regexp.MustCompile(`(?i)\b(if|when|before|after|for|unless|during|only)\b|(^|[ ,])(при|если|когда|перед|для|после) `)
	required    = regexp.MustCompile(`(?i)\b(read|load|always|must|start with)\b|проч(ти|итай)|обязательно|сначала изучи`)
)

func safeDoc(p string) bool {
	if !fs.ValidPath(p) || !strings.HasSuffix(p, ".md") || len(p) > 320 {
		return false
	}
	if p == ".agents/AGENTS.md" || (strings.HasPrefix(p, ".agents/skills/") && strings.HasSuffix(p, "/SKILL.md")) {
		return true
	}
	for _, n := range strings.Split(p, "/") {
		if !cleanName(n) || n == "node_modules" || n == "vendor" {
			return false
		}
	}
	return true
}
func slug(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
			return unicode.ToLower(r)
		}
		if unicode.IsSpace(r) {
			return '-'
		}
		return -1
	}, strings.TrimSpace(s))
}
func parseDoc(p, raw string) ([]edge, map[string]bool) {
	anchors := map[string]bool{}
	var edges []edge
	mark := ""
	for i, l := range strings.Split(raw, "\n") {
		if m := fence.FindStringSubmatch(l); m != nil {
			if mark == "" {
				mark = m[1]
			} else if strings.HasPrefix(m[1], mark) {
				mark = ""
			}
			continue
		}
		if mark != "" || strings.HasPrefix(l, "    ") || strings.HasPrefix(l, "\t") {
			continue
		}
		if strings.HasPrefix(l, "#") {
			anchors[slug(strings.TrimLeft(l, "#"))] = true
		}
		for _, m := range links.FindAllStringSubmatchIndex(l, -1) {
			inline := m[2] < 0
			start, end := m[2], m[3]
			if inline {
				start, end = m[4], m[5]
			}
			dest, anchor, _ := strings.Cut(l[start:end], "#")
			if strings.Contains(dest, ":") || strings.HasPrefix(dest, "//") {
				continue
			}
			dest, e := url.PathUnescape(dest)
			if e != nil {
				continue
			}
			if dest == "" {
				dest = p
			} else if strings.HasPrefix(dest, "/") {
				dest = strings.TrimPrefix(dest, "/")
			} else if inline && (strings.HasPrefix(dest, "docs/") || strings.HasPrefix(dest, ".agents/") || path.Base(p) == "AGENTS.md" && !strings.HasPrefix(dest, ".") && path.Dir(p) == ".agents") {
				dest = path.Clean(dest)
			} else {
				dest = path.Join(path.Dir(p), dest)
			}
			if !safeDoc(dest) {
				continue
			}
			clause := l[:m[0]]
			tail, _, _ := strings.Cut(l[m[1]:], ". ")
			if n := strings.LastIndex(clause, ". "); n >= 0 {
				clause = clause[n+2:]
			}
			kind := "reference"
			if conditional.MatchString(clause + " " + tail) {
				kind = "conditional"
			} else if required.MatchString(clause) {
				kind = "required"
			}
			source := "markdown"
			if inline {
				source = "inline"
			}
			edges = append(edges, edge{p, dest, kind, i + 1, anchor, source})
			if len(edges) >= 512 {
				return edges, anchors
			}
		}
	}
	return edges, anchors
}
func (a *inspector) routes() {
	queue := []string{"AGENTS.md", ".agents/AGENTS.md", "README.md", "CLAUDE.md"}
	var walk func(string, int)
	walk = func(dir string, depth int) {
		if depth > 12 || len(queue) > 1200 || len(a.entries) > 6000 {
			a.Graph.Partial = true
			return
		}
		if a.names[dir] == nil && a.state(dir) == "pass" {
			delete(a.entries, dir)
		}
		names := a.list(dir)
		if a.state(dir) == "unknown" {
			a.Graph.Partial = true
		}
		for _, n := range names {
			if !cleanName(n) || n == "node_modules" || n == "vendor" {
				continue
			}
			p := dir + "/" + n
			if strings.HasSuffix(n, ".md") {
				queue = append(queue, p)
				continue
			}
			if i, e := a.root.Lstat(p); e == nil && i.IsDir() {
				walk(p, depth+1)
			}
		}
	}
	walk("docs", 0)
	seen := map[string]bool{}
	anchors := map[string]map[string]bool{}
	adj := map[string][]string{}
	must := map[string][]string{}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if seen[p] {
			continue
		}
		if len(seen) >= 1200 || len(a.Graph.Edges) >= 5000 {
			a.Graph.Partial = true
			break
		}
		seen[p] = true
		raw := a.file(p)
		if a.state(p) == "unknown" {
			a.Graph.Partial = true
		}
		edges, heads := parseDoc(p, raw)
		anchors[p] = heads
		if len(edges) == 512 {
			a.Graph.Partial = true
		}
		for _, e := range edges {
			a.Graph.Edges = append(a.Graph.Edges, e)
			queue = append(queue, e.To)
			adj[p] = append(adj[p], e.To)
			if e.Kind == "required" {
				must[p] = append(must[p], e.To)
			}
		}
	}
	keys := map[string]bool{}
	for i, e := range a.Graph.Edges {
		if e.Kind == "depends-on" || !seen[e.To] {
			continue
		}
		key := fmt.Sprintf("link.%d", i)
		switch e.From {
		case "AGENTS.md":
			key = "route.root." + e.To
		case ".agents/AGENTS.md":
			key = "route.layer." + e.To
		}
		state := a.state(e.To)
		if state == "fail" && e.Evidence == "inline" {
			state = "unknown"
		}
		if !keys[key] && (strings.HasPrefix(key, "route.") || state != "pass") {
			msg := e.Kind + " → " + e.To
			if state != "pass" {
				msg = "PD-04 " + msg
			}
			a.add(28, key, state, e.From, msg, e.Line)
			keys[key] = true
		}
		if e.Anchor != "" && state == "pass" && !anchors[e.To][e.Anchor] {
			a.add(28, fmt.Sprintf("anchor.%d", i), "unknown", e.From, "PD-04 проверить якорь в "+e.To, e.Line)
		}
	}
	reachable := closure(adj, []string{"AGENTS.md", "README.md", "CLAUDE.md"})
	for _, p := range sortedKeys(seen) {
		if strings.HasPrefix(p, "docs/") && !reachable[p] && a.state(p) == "pass" {
			a.add(28, "unreachable."+p, "unknown", p, "PD-05 не найден маршрут из известных входов")
		}
	}
	for p := range closure(must, []string{"AGENTS.md"}) {
		a.Graph.RequiredBytes += a.entries[p].Bytes
	}
	color := map[string]int{}
	var visit func(string)
	visit = func(p string) {
		color[p] = 1
		for _, dest := range must[p] {
			if !seen[dest] {
				continue
			}
			switch color[dest] {
			case 1:
				k := "cycle." + p
				if !keys[k] {
					a.add(2, k, "unknown", p, "PD-03 проверить обязательный цикл через "+dest)
					keys[k] = true
				}
			case 0:
				visit(dest)
			}
		}
		color[p] = 2
	}
	for _, p := range sortedKeys(seen) {
		if color[p] == 0 {
			visit(p)
		}
	}
	if a.Graph.Partial {
		a.add(28, "graph.partial", "unknown", "docs", "обход неполный, проверить лимиты и доступ")
	}
}
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
func closure(adj map[string][]string, queue []string) map[string]bool {
	visited := map[string]bool{}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if !visited[p] {
			visited[p] = true
			queue = append(queue, adj[p]...)
		}
	}
	return visited
}

// trace returns the shortest known document path. Conditions still require
// interpretation using the referenced line and the actual request.
func (g graph) trace(target string) ([]edge, error) {
	const entry = "AGENTS.md"
	out := map[string][]edge{}
	for _, e := range g.Edges {
		out[e.From] = append(out[e.From], e)
	}
	prev := map[string]edge{entry: {}}
	queue := []string{entry}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if p == target {
			result := []edge{}
			for p != entry {
				item := prev[p]
				result = append(result, item)
				p = item.From
			}
			slices.Reverse(result)
			return result, nil
		}
		for _, e := range out[p] {
			if _, ok := prev[e.To]; !ok {
				prev[e.To] = e
				queue = append(queue, e.To)
			}
		}
	}
	return nil, fmt.Errorf("no known route from %s to %q; check nested entrypoints and inspection limits", entry, target)
}
