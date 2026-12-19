package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func check(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func put(t *testing.T, dir, p, text string) string {
	t.Helper()
	f := filepath.Join(dir, p)
	check(t, os.MkdirAll(filepath.Dir(f), 0700))
	check(t, os.WriteFile(f, []byte(text), 0600))
	return f
}
func bookFor(t *testing.T) handbook {
	t.Helper()
	b, e := loadBook(files)
	check(t, e)
	return b
}

var auto = scope{"auto", "auto", "auto"}

func scan(t *testing.T, dir string, s scope) report {
	t.Helper()
	r, e := inspect(bookFor(t), dir, s, "")
	check(t, e)
	seen := map[string]bool{}
	for _, f := range r.Facts {
		if seen[f.ID] {
			t.Fatal("duplicate", f.ID)
		}
		seen[f.ID] = true
	}
	return r
}
func expect(t *testing.T, r report, id, state string) fact {
	t.Helper()
	for _, f := range r.Facts {
		if f.ID == id {
			if f.State != state {
				t.Fatalf("%s expected %s got %s", id, state, f.State)
			}
			return f
		}
	}
	if state != "" {
		t.Fatal("missing", id)
	}
	return fact{}
}
func TestEmpty(t *testing.T) {
	d := t.TempDir()
	r := scan(t, d, auto)
	if len(r.Audit) != 35 || !strings.HasSuffix(r.Audit[34].Text, "отдельно.") || hash(r) != hash(scan(t, t.TempDir(), auto)) {
		t.Fatal("unstable")
	}
	b, e := json.Marshal(r)
	check(t, e)
	if strings.Contains(string(b), d) {
		t.Fatal("absolute path")
	}
	entries, e := os.ReadDir(d)
	check(t, e)
	if len(entries) != 0 {
		t.Fatal(entries)
	}
	for _, q := range r.Audit {
		if q.State == "pass" {
			t.Fatal(q)
		}
	}
	expect(t, r, "MAKE.setup", "fail")
}
func TestBook(t *testing.T) {
	h := bookFor(t)
	if len(h.targets) != 12 || len(h.roles) != 5 || len(h.skills) != 55 {
		t.Fatal(len(h.targets), len(h.roles), len(h.skills))
	}
	groups := map[string]int{}
	for _, s := range h.skills {
		groups[s.group]++
	}
	if groups["required"] != 40 || groups["handoff"] != 1 {
		t.Fatal(groups)
	}
}
func TestMake(t *testing.T) {
	d := t.TempDir()
	put(t, d, "Makefile", "# test:\n.PHONY: build\ncheck verify \\\n setup:\n\t$(MAKE) check\nifdef A\nclean:\nendif\n")
	r := scan(t, d, auto)
	for _, k := range []string{"check", "verify", "setup"} {
		if *expect(t, r, "MAKE."+k, "pass").Line != 3 {
			t.Fatal(k)
		}
	}
	expect(t, r, "MAKE.clean", "unknown")
	expect(t, r, "MAKE.test", "fail")
	expect(t, r, "MAKE.build", "fail")
	expect(t, r, "make.delegate", "unknown")
	put(t, d, "Makefile", "include targets.mk\n")
	expect(t, scan(t, d, auto), "MAKE.test", "unknown")
}
func TestNoExecution(t *testing.T) {
	d := t.TempDir()
	marker := filepath.Join(d, "EXECUTED")
	put(t, d, "Makefile", "X := $(shell touch "+marker+")")
	hook := put(t, d, ".githooks/pre-push", "#!/bin/sh\ntouch "+marker+"\nexec scripts/checks/check-outgoing")
	check(t, os.Chmod(hook, 0700))
	put(t, d, "scripts/checks/check-outgoing", "touch "+marker)
	put(t, d, ".env", "SENTINEL")
	put(t, d, ".agents/local/token", "SENTINEL")
	r := scan(t, d, auto)
	expect(t, r, "hook.ref.githooks.pre-push", "pass")
	b, e := json.Marshal(r)
	check(t, e)
	if strings.Contains(string(b), "SENTINEL") || strings.Contains(string(b), "EXECUTED") {
		t.Fatal("leak")
	}
	if _, e := os.Stat(marker); !os.IsNotExist(e) {
		t.Fatal("execution")
	}
}
func TestUnsafe(t *testing.T) {
	d, out := t.TempDir(), t.TempDir()
	p := put(t, out, "AGENTS.md", "outside")
	check(t, os.Symlink(out, filepath.Join(d, ".agents")))
	check(t, os.Link(p, filepath.Join(d, "AGENTS.md")))
	check(t, syscall.Mkfifo(filepath.Join(d, "Makefile"), 0600))
	put(t, d, "docs/TESTING.md", strings.Repeat("x", limit+1))
	r := scan(t, d, auto)
	for _, id := range []string{"ROOT.01", "LAYER.01", "MAKE.verify", "DOC.05"} {
		expect(t, r, id, "unknown")
	}
}
func TestRoutes(t *testing.T) {
	d := t.TempDir()
	put(t, d, "AGENTS.md", "~~~\n[x](docs/workflows/fake.md)\n~~~\nRead [y](docs/workflows/actual.md)\n[x](../../outside.md)\nRead `DESIGN.md` before UI work.")
	r := scan(t, d, auto)
	expect(t, r, "route.root.docs/workflows/fake.md", "")
	expect(t, r, "route.root.docs/workflows/actual.md", "fail")
	put(t, d, "docs/workflows/actual.md", "[back](../../AGENTS.md)")
	r = scan(t, d, auto)
	expect(t, r, "route.root.docs/workflows/actual.md", "pass")
	expect(t, r, "cycle.docs/workflows/actual.md", "")
	if r.Graph.RequiredBytes != r.Inputs["AGENTS.md"].Bytes+r.Inputs["docs/workflows/actual.md"].Bytes {
		t.Fatal(r.Graph)
	}
	put(t, d, "docs/workflows/actual.md", "Read [back](../../AGENTS.md)")
	put(t, d, "docs/lost.md", "dead")
	r = scan(t, d, auto)
	expect(t, r, "cycle.docs/workflows/actual.md", "unknown")
	expect(t, r, "unreachable.docs/lost.md", "unknown")
}
func TestIgnore(t *testing.T) {
	d := t.TempDir()
	p := ".agents/.gitignore"
	put(t, d, p, bookFor(t).docs["templates/agent-layer/"+p])
	for _, f := range scan(t, d, auto).Facts {
		if strings.HasPrefix(f.ID, "ignore.") && f.State != "pass" {
			t.Fatal(f)
		}
	}
	put(t, d, p, "/local/\n!/local/README.md")
	expect(t, scan(t, d, auto), "ignore.local.README.md", "decision")
	put(t, d, p, "**/*")
	expect(t, scan(t, d, auto), "ignore.local.README.md", "unknown")
}
func TestRoles(t *testing.T) {
	d := t.TempDir()
	s := scope{"codex", "auto", "auto"}
	expect(t, scan(t, d, s), "ROLE.scan_lite.file", "fail")
	raw := bookFor(t).docs["templates/codex-agents/scan_lite.toml"]
	p := ".codex/agents/reader.toml"
	put(t, d, p, raw)
	expect(t, scan(t, d, s), "ROLE.scan_lite.model", "pass")
	put(t, d, p, strings.ReplaceAll(raw, "read-only", "workspace-write"))
	expect(t, scan(t, d, s), "ROLE.scan_lite.mode", "fail")
	put(t, d, ".codex/agents/again.toml", raw)
	expect(t, scan(t, d, s), "ROLE.scan_lite.file", "fail")
	put(t, d, ".codex/agents/again.toml", "invalid")
	expect(t, scan(t, d, s), "ROLE.impl_spark.file", "unknown")
}
func TestRegistry(t *testing.T) {
	d := t.TempDir()
	p := ".agents/skills.registry.json"
	put(t, d, p, `{"version":1,"version":1}`)
	expect(t, scan(t, d, auto), "registry", "unknown")
	put(t, d, p, `{"version":1,"agents":{},"categories":{},"sources":{"v":{"url":"https://github.com/vercel-labs/agent-skills.git","ref":"main"}},"skills":{"react-best-practices":{"source":{"id":"v","path":"skills/react-best-practices"}}}}`)
	r := scan(t, d, auto)
	expect(t, r, "SK.vercel-react-best-practices", "pass")
	expect(t, r, "SK.architecture-audit", "fail")
	expect(t, r, "SK.commit", "fail")
	expect(t, r, "SK.review-design", "decision")
	for _, tc := range []struct{ value, state string }{{"yes", "fail"}, {"no", "na"}, {"auto", "decision"}} {
		t.Run(tc.value, func(t *testing.T) {
			expect(t, scan(t, d, scope{"auto", "auto", tc.value}), "SK.to-questionnaire", tc.state)
		})
	}
}
func TestExternal(t *testing.T) {
	d := t.TempDir()
	b := bookFor(t)
	file := put(t, t.TempDir(), "evidence.json", fmt.Sprintf(`{"snapshot":"%s","reports":{"skillsx":{"version":"test","exit":0,"result":{"ok":true,"findings":[],"warnings":[]}},"setup-workflows":{"version":"test","exit":1,"result":{"status":"needs-attention","skills":[],"documents":[],"findings":["SENTINEL"]}}}}`, scan(t, d, auto).Snapshot))
	r, e := inspect(b, d, auto, file)
	check(t, e)
	for _, id := range []string{"skillsx", "setup-workflows"} {
		if !*expect(t, r, "external."+id, "unknown").Accepted {
			t.Fatal(id)
		}
	}
	data, e := json.Marshal(r)
	check(t, e)
	if strings.Contains(string(data), "SENTINEL") {
		t.Fatal("leak")
	}
	put(t, d, "Makefile", "test:")
	r, e = inspect(b, d, auto, file)
	check(t, e)
	if *expect(t, r, "external.skillsx", "unknown").Accepted {
		t.Fatal("stale")
	}
}
func TestDesign(t *testing.T) {
	d := t.TempDir()
	expect(t, scan(t, d, auto), "DESIGN.01", "decision")
	expect(t, scan(t, d, scope{"auto", "no", "auto"}), "DESIGN.01", "na")
	s := scope{"auto", "yes", "auto"}
	expect(t, scan(t, d, s), "DESIGN.02", "fail")
	put(t, d, "DESIGN.md", "# demo")
	expect(t, scan(t, d, s), "DESIGN.02", "pass")
}
