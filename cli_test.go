package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func capture(t *testing.T, want string, args ...string) string {
	t.Helper()
	f, e := os.CreateTemp(t.TempDir(), "stdout")
	check(t, e)
	stdout := os.Stdout
	os.Stdout = f
	defer func() { os.Stdout = stdout }()
	err := run(t.Context(), args)
	check(t, f.Close())
	if want == "" {
		check(t, err)
	} else if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("%s: expected %q, got %v", args, want, err)
	}
	b, e := os.ReadFile(f.Name())
	check(t, e)
	return string(b)
}
func TestCLI(t *testing.T) {
	d := t.TempDir()
	for _, args := range [][]string{{}, {"version"}, {"start"}, {"guide"}, {"guide", "A01"}, {"guide", "skills.md"}, {"context", d}, {"context", d, "--format", "json"}, {"inspect", d}} {
		if capture(t, "", args...) == "" {
			t.Fatal(args)
		}
	}
	capture(t, "unknown guide", "guide", "../../anything")
	capture(t, "invalid scope", "inspect", d, "--frontend", "maybe")
	capture(t, "missing ROOT", "inspect")
	p := put(t, t.TempDir(), "report.json", capture(t, "", "inspect", d, "--format", "json"))
	identical := capture(t, "", "brief", "--report", p, "--changed-since", p)
	if !strings.Contains(identical, `"changes":[]`) {
		t.Fatal(identical)
	}
	b := capture(t, "", "brief", "--report", p, "--limit-bytes", "700")
	if len(b) > 700 || !json.Valid([]byte(b)) {
		t.Fatal(b)
	}
	capture(t, "limit", "brief", "--report", p, "--limit-bytes", "10")
	if !strings.Contains(capture(t, "", "explain", "MAKE.test", "--report", p), `"id":"A07"`) {
		t.Fatal("explain")
	}
	capture(t, "unknown ID", "explain", "invalid", "--report", p)
	put(t, d, "Makefile", "test:")
	p2 := put(t, t.TempDir(), "new.json", capture(t, "", "inspect", d, "--format", "json"))
	delta := capture(t, "", "brief", "--report", p2, "--changed-since", p)
	if !strings.Contains(delta, "MAKE.test") {
		t.Fatal(delta)
	}
}
func worktree(t *testing.T) (string, string) {
	t.Helper()
	base, e := filepath.EvalSymlinks(t.TempDir())
	check(t, e)
	root := filepath.Join(base, "primary")
	task := filepath.Join(base, "task")
	check(t, os.Mkdir(root, 0700))
	g := func(args ...string) { t.Helper(); _, e := git(t.Context(), root, args...); check(t, e) }
	g("init", "-b", "main")
	put(t, root, ".gitignore", "/.agents/work/harness/\n")
	put(t, root, ".agents/AGENTS.md", "keep this")
	g("add", ".")
	g("-c", "user.name=Test", "-c", "user.email=t@example.org", "-c", "commit.gpgSign=false", "commit", "-m", "initial")
	g("worktree", "add", "-b", "task", task)
	return root, task
}
func TestMigration(t *testing.T) {
	root, task := worktree(t)
	capture(t, "linked task", "plan", root)
	capture(t, "no active", "status", task)
	if !strings.Contains(capture(t, "", "plan", task), "A35") {
		t.Fatal("plan")
	}
	state := filepath.Join(root, statePath)
	if _, err := os.Stat(state); !os.IsNotExist(err) {
		t.Fatal("unexpected write")
	}
	plan := func(args ...string) progress {
		var p progress
		out := capture(t, "", append([]string{"plan", task, "--format", "json", "--save", "--frontend", "yes", "--handoff", "yes"}, args...)...)
		check(t, json.Unmarshal([]byte(out), &p))
		if p.Token == "" {
			t.Fatal("no token")
		}
		return p
	}
	p := plan()
	if len(p.Pending) < 5 {
		t.Fatal(p)
	}
	capture(t, "", "apply", task, "--dry-run")
	capture(t, "owner approval", "apply", task, "--approve", "wrong")
	capture(t, "", "apply", task, "--approve", p.Token)
	data, e := os.ReadFile(filepath.Join(task, ".agents/AGENTS.md"))
	check(t, e)
	if string(data) != "keep this" {
		t.Fatal("overwrite")
	}
	saved := plan()
	if len(saved.Pending) != 0 || saved.Token == p.Token {
		t.Fatal(saved)
	}
	capture(t, "", "apply", task, "--approve", saved.Token)
	capture(t, "", "status", task)
	capture(t, "", "next", task)
	capture(t, "resolve", "record", task, "--id", "A01", "--by", "agent", "--result", "pass", "--note", "cannot pass")
	capture(t, "", "record", task, "--id", "A01", "--by", "agent", "--result", "blocked", "--note", "no policy")
	capture(t, "", "record", task, "--id", "A03", "--by", "agent", "--result", "pass", "--note", "validated fixture")
	if !strings.Contains(capture(t, "", "status", task, "--format", "json"), "validated fixture") {
		t.Fatal("resume")
	}
	capture(t, "незакрытые", "verify", task)
	capture(t, "незакрытые", "verify", task, "--format", "json")
	put(t, task, "AGENTS.md", "project policy")
	if !strings.Contains(capture(t, "", "status", task, "--format", "json"), "stale") {
		t.Fatal("stale state not shown")
	}
	capture(t, "stale", "apply", task, "--approve", saved.Token)
	capture(t, "existing plan", "plan", task, "--save")
	p = plan("--replace", saved.Token)
	if len(p.Completed) != 0 || p.Recheck["A03"].Evidence != "validated fixture" {
		t.Fatal("stale evidence")
	}
	st, e := git(t.Context(), root, "status", "--porcelain")
	check(t, e)
	if st != "" {
		t.Fatal(st)
	}
	if _, err := os.Stat(filepath.Join(task, statePath)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("worktree state")
	}
}
func TestProtectState(t *testing.T) {
	root, task := worktree(t)
	put(t, root, ".gitignore", "")
	capture(t, "protect", "plan", task, "--save")
	check(t, os.Symlink(t.TempDir(), filepath.Join(root, ".agents/work")))
	capture(t, "invalid", "plan", task, "--save")
}

func TestTraceAndEdition(t *testing.T) {
	d := t.TempDir()
	put(t, d, "AGENTS.md", "Read [map](docs/map.md)")
	put(t, d, "docs/map.md", "[back](../AGENTS.md)\n[topic](topic.md)")
	put(t, d, "docs/topic.md", "ok")
	raw := capture(t, "", "context", d, "--trace", "docs/topic.md", "--format", "json")
	var result struct{ Trace []edge }
	check(t, json.Unmarshal([]byte(raw), &result))
	if len(result.Trace) != 2 || result.Trace[1].Line != 2 {
		t.Fatal(raw)
	}
	capture(t, "no known route", "context", d, "--trace", "docs/other.md")
	h := bookFor(t)
	for p, data := range h.docs {
		put(t, d, p, data)
	}
	put(t, d, "base/practice.md", "local revision")
	if capture(t, "", "--handbook", d, "guide", "base/practice.md") != "local revision" {
		t.Fatal("wrong edition")
	}
}

// Exercise the acceptance path with a synthetic inventory. These receipts
// represent fixture input only, never a claim about an actual installation.
func TestAcceptedSnapshot(t *testing.T) {
	root, task := worktree(t)
	h := bookFor(t)
	for p, raw := range h.docs {
		if dest, ok := strings.CutPrefix(p, "templates/agent-layer/"); ok && strings.HasPrefix(dest, ".agents/") {
			put(t, task, dest, raw)
		}
	}
	for _, dir := range []string{"docs/workflows", "docs/agents/workflows", "docs/domain", "docs/modules", "scripts/checks"} {
		check(t, os.MkdirAll(filepath.Join(task, dir), 0700))
	}
	for _, file := range []string{"AGENTS.md", "docs/ARCHITECTURE.md", "docs/CODING_STANDARDS.md", "docs/TESTING.md", "docs/agents/domain.md", "docs/agents/issue-tracker.md"} {
		put(t, task, file, "fixture")
	}
	put(t, task, "Makefile", strings.Join(h.targets, " ")+":\n")
	entries := map[string]any{}
	sources := map[string]any{}
	for _, s := range h.skills {
		if s.group != "required" {
			continue
		}
		id := filepath.Base(s.dir)
		entries[id] = map[string]any{"source": map[string]string{"id": s.repo, "path": s.dir}}
		sources[s.repo] = map[string]string{"url": "https://github.com/" + s.repo, "ref": s.ref}
		put(t, task, ".agents/skills/external/"+id+"/SKILL.md", "---\nname: "+id+"\ndescription: test\n---")
	}
	b, e := json.Marshal(map[string]any{"version": 1, "agents": map[string]any{}, "skills": entries, "sources": sources, "categories": map[string]any{}})
	check(t, e)
	put(t, task, ".agents/skills.registry.json", string(b))
	capture(t, "", "plan", task, "--save", "--frontend", "no", "--handoff", "no")
	var p progress
	check(t, readJSON(filepath.Join(root, statePath), &p))
	for _, q := range scan(t, task, p.Scope).Audit {
		if q.State == "fail" {
			t.Fatal(q)
		}
		p.Completed[q.ID] = receipt{"pass", "agent", "synthetic"}
	}
	p.Completed["A34"] = receipt{"na", "agent", "no UI"}
	dir, e := openRoot(root)
	check(t, e)
	check(t, save(dir, p))
	check(t, dir.Close())
	capture(t, "", "verify", task)
	put(t, task, "docs/agents/domain.md", "changed")
	capture(t, "stale", "verify", task)
}
