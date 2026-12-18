package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

const stateDir = ".agents/work/harness"
const statePath = stateDir + "/progress.json"

type checkout struct {
	Primary string `json:"primary"`
	Root    string `json:"root"`
	Branch  string `json:"branch"`
	Head    string `json:"head"`
}

func git(ctx context.Context, root string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root, "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null"}, args...)...)
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "GIT_") {
			cmd.Env = append(cmd.Env, v)
		}
	}
	b, e := cmd.Output()
	if e != nil {
		return "", fmt.Errorf("git %s: %w", args[0], e)
	}
	return strings.TrimSuffix(string(b), "\n"), nil
}
func locate(ctx context.Context, p string) (checkout, error) {
	var c checkout
	abs, e := filepath.Abs(p)
	if e != nil {
		return c, e
	}
	root, e := filepath.EvalSymlinks(abs)
	if e != nil {
		return c, e
	}
	info, e := git(ctx, root, "rev-parse", "--path-format=absolute", "--show-toplevel", "--git-common-dir", "--absolute-git-dir", "HEAD")
	if e != nil {
		return c, e
	}
	parts := strings.Split(info, "\n")
	if len(parts) != 4 || parts[0] != root || filepath.Base(parts[1]) != ".git" {
		return c, fmt.Errorf("use a Git checkout root with a canonical .git directory")
	}
	primary := filepath.Dir(parts[1])
	if parts[2] == parts[1] || primary == root || !strings.HasPrefix(parts[2], parts[1]+"/worktrees/") {
		return c, fmt.Errorf("use a linked task worktree, not the primary checkout")
	}
	link, e := os.ReadFile(filepath.Join(parts[2], "gitdir"))
	if e != nil || strings.TrimSpace(string(link)) != filepath.Join(root, ".git") {
		return c, fmt.Errorf("worktree registration mismatch")
	}
	branch, e := git(ctx, root, "symbolic-ref", "--short", "HEAD")
	if e != nil || branch == "" || branch == "main" || branch == "master" {
		return c, fmt.Errorf("use a named task branch")
	}
	return checkout{primary, root, branch, parts[3]}, nil
}

type receipt struct {
	Result   string `json:"result"`
	By       string `json:"by"`
	Evidence string `json:"evidence"`
}
type progress struct {
	Checkout  checkout           `json:"checkout"`
	Scope     scope              `json:"scope"`
	Policy    string             `json:"policyDigest"`
	Snapshot  string             `json:"snapshot"`
	Token     string             `json:"plan"`
	Pending   []string           `json:"create"`
	Completed map[string]receipt `json:"completed"`
	Recheck   map[string]receipt `json:"recheck,omitempty"`
}

func proposed(h handbook, c checkout, r report) progress {
	p := progress{Checkout: c, Scope: r.Scope, Policy: h.digest, Snapshot: r.Snapshot, Pending: []string{}, Completed: map[string]receipt{}}
	for _, src := range sortedKeys(h.docs) {
		dst, ok := strings.CutPrefix(src, "templates/agent-layer/")
		if ok && strings.HasPrefix(dst, ".agents/") && r.Inputs[dst].Error == "missing" {
			p.Pending = append(p.Pending, dst)
		}
	}
	p.Token = hash(p)
	return p
}
func create(r *os.Root, p, data string) error {
	if err := checkPath(r, p); err != nil {
		return err
	}
	if err := r.MkdirAll(path.Dir(p), 0700); err != nil {
		return err
	}
	f, e := r.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0600)
	if e != nil {
		return e
	}
	_, e = io.WriteString(f, data)
	return errors.Join(e, f.Close())
}
func save(r *os.Root, p progress) error {
	b, e := json.MarshalIndent(p, "", "  ")
	if e != nil {
		return e
	}
	tmp := fmt.Sprintf("%s/.progress-%d", stateDir, time.Now().UnixNano())
	if e = create(r, tmp, string(b)+"\n"); e != nil {
		return e
	}
	return r.Rename(tmp, statePath)
}

// Preserve the latest note for each requirement as a hint, never as a pass.
func (p *progress) invalidate(prev progress) {
	if p.Checkout.Root != prev.Checkout.Root || p.Checkout.Branch != prev.Checkout.Branch {
		return
	}
	p.Recheck = map[string]receipt{}
	for id, x := range prev.Recheck {
		p.Recheck[id] = x
	}
	for id, x := range prev.Completed {
		p.Recheck[id] = x
	}
}

func showPlan(p progress, r report) error {
	fmt.Printf("Plan %s · %s · %s\n", p.Token, p.Checkout.Branch, p.Checkout.Root)
	fmt.Printf("Автоматически только новые файлы (%d):\n", len(p.Pending))
	for _, n := range p.Pending {
		fmt.Println(" +", n)
	}
	fmt.Println("Весь план по требованиям (проверить до записи):")
	for _, q := range r.Audit {
		fmt.Printf("%s [%s] %s · %s\n", q.ID, q.State, q.Next, q.Guide)
	}
	fmt.Println("Для подробностей: inspect, guide ID. Сохранить план после проверки: plan ROOT --save с теми же параметрами.")
	return nil
}

func migrate(ctx context.Context, cmd string, h handbook, o options) (result error) {
	c, err := locate(ctx, o.root)
	if err != nil {
		return err
	}
	primary, err := openRoot(c.Primary)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, primary.Close()) }()
	if err = checkPath(primary, statePath); err != nil {
		return err
	}
	if cmd == "plan" && !o.save {
		r, e := inspect(h, c.Root, o.scope, "")
		if e != nil {
			return e
		}
		p := proposed(h, c, r)
		if o.format == "json" {
			return printJSON(struct {
				progress
				Requirements []question `json:"requirements"`
			}{p, r.Audit})
		}
		return showPlan(p, r)
	}
	if _, err = git(ctx, c.Primary, "check-ignore", "-q", "--", statePath); err != nil {
		return fmt.Errorf("protect %s/ in primary first (local .git/info/exclude for a new project), ensure untracked", stateDir)
	}
	tracked, err := git(ctx, c.Primary, "ls-files", "--", stateDir)
	if err != nil || tracked != "" {
		return fmt.Errorf("state directory must be untracked")
	}
	// A directory lock leaves no stale sentinel after interruption.
	lock, err := primary.Open(".")
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, lock.Close()) }()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("cannot lock primary: %w", err)
	}
	var prev progress
	old, err := primary.Lstat(statePath)
	exists := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if exists {
		if !old.Mode().IsRegular() || old.Size() > limit || old.Sys().(*syscall.Stat_t).Nlink != 1 {
			return fmt.Errorf("invalid progress file")
		}
		b, e := primary.ReadFile(statePath)
		if e != nil {
			return e
		}
		if decode(b, &prev) != nil || prev.Completed == nil || prev.Token == "" {
			return fmt.Errorf("invalid progress file")
		}
		if cmd != "plan" {
			if prev.Checkout.Root != c.Root || prev.Checkout.Branch != c.Branch {
				return fmt.Errorf("other active worktree: %s", prev.Checkout.Root)
			}
			o.scope = prev.Scope
		}
	} else if cmd != "plan" {
		return fmt.Errorf("no active migration, use plan ROOT --save")
	}
	r, err := inspect(h, c.Root, o.scope, "")
	if err != nil {
		return err
	}
	p := proposed(h, c, r)
	if cmd == "plan" {
		if exists && prev.Token != p.Token && o.replace != prev.Token {
			return fmt.Errorf("existing plan %s in %s; inspect first, then explicitly --replace OLD_PLAN to reset evidence", prev.Token, prev.Checkout.Root)
		}
		if exists && prev.Token == p.Token {
			p = prev
		} else {
			p.invalidate(prev)
			if err = save(primary, p); err != nil {
				return err
			}
		}
		if o.format == "json" {
			return printJSON(struct {
				progress
				Requirements []question `json:"requirements"`
			}{p, r.Audit})
		}
		return showPlan(p, r)
	}
	if p.Token != prev.Token {
		if cmd == "status" {
			if o.format == "json" {
				return printJSON(map[string]any{"stale": true, "previous": prev, "current": p})
			}
			fmt.Printf("STALE · previous %s · current %s · review evidence before replanning\n", prev.Token, p.Token)
			for _, id := range sortedKeys(prev.Completed) {
				fmt.Printf("%s · %q\n", id, prev.Completed[id].Evidence)
			}
			return nil
		}
		return fmt.Errorf("plan stale: %s. Reinspect changes, use plan ROOT --save --replace %s with scope %+v; old evidence requires recheck", prev.Token, prev.Token, prev.Scope)
	}
	p.Completed = prev.Completed
	p.Recheck = prev.Recheck
	switch cmd {
	case "apply":
		if o.dry {
			return showPlan(p, r)
		}
		if o.approve != p.Token {
			return fmt.Errorf("review dry-run, then --approve PLAN with owner approval")
		}
		target, e := openRoot(c.Root)
		if e != nil {
			return e
		}
		defer func() { result = errors.Join(result, target.Close()) }()
		for _, dst := range p.Pending {
			if e = create(target, dst, h.docs["templates/agent-layer/"+dst]); e != nil {
				return fmt.Errorf("partial apply, inspect before resuming: %w", e)
			}
		}
		if len(p.Pending) > 0 {
			after, e := inspect(h, c.Root, o.scope, "")
			if e != nil {
				return e
			}
			p = proposed(h, c, after)
			p.invalidate(prev)
			if e = save(primary, p); e != nil {
				return e
			}
		}
		fmt.Printf("Created %d. Current plan %s. Continue with next ROOT.\n", len(prev.Pending), p.Token)
		return nil
	case "record":
		if !slices.Contains([]string{"pass", "na", "blocked", "decision"}, o.result) || !slices.Contains([]string{"agent", "owner", "tool"}, o.by) || strings.TrimSpace(o.note) == "" || len(o.note) > 2048 {
			return fmt.Errorf("require --by agent|owner|tool --result pass|na|blocked|decision --note EVIDENCE (1..2048 bytes)")
		}
		if !slices.ContainsFunc(r.Audit, func(q question) bool { return q.ID == o.id }) {
			return fmt.Errorf("unknown --id")
		}
		for _, f := range r.Facts {
			if f.Audit == o.id && f.State == "fail" && (o.result == "pass" || o.result == "na") {
				return fmt.Errorf("resolve %s before closing %s", f.ID, o.id)
			}
		}
		delete(p.Recheck, o.id)
		p.Completed[o.id] = receipt{o.result, o.by, o.note}
		return save(primary, p)
	}
	open := []question{}
	for _, q := range r.Audit {
		x := p.Completed[q.ID]
		if x.Result != "pass" && x.Result != "na" {
			if _, stale := p.Recheck[q.ID]; stale {
				q.State = "recheck"
			}
			if x.Result != "" {
				q.State = x.Result
			}
			if cmd != "next" || x.Result == "" {
				open = append(open, q)
			}
		}
	}
	if cmd == "next" && len(open) > 0 {
		open = open[:1]
	}
	if o.format == "json" {
		if err = printJSON(map[string]any{"progress": p, "open": open, "scope": "static inputs plus declared evidence only"}); err != nil {
			return err
		}
	} else {
		fmt.Printf("Plan %s · %d/%d recorded · %s\n", p.Token, len(p.Completed), len(r.Audit), p.Checkout.Branch)
		for _, q := range open {
			fmt.Printf("%s [%s] %s · %s · guide %s\n", q.ID, q.State, q.Text, q.Next, q.ID)
		}
		if len(open) == 0 && cmd == "next" {
			fmt.Println("No unrecorded items. Review status and verify for unresolved decisions.")
			return nil
		}
		if len(open) == 0 {
			fmt.Println("Checklist accounted for. Independently verify actual diff, runtime and acceptance. No publication authority.")
		}
	}
	if cmd == "verify" && len(open) > 0 {
		return errOpen
	}
	return nil
}
