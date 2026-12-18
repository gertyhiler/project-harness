package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"strings"
)

const usage = `ph · Project Harness
Для внедрения, обновления или аудита начните с ph start. В обычной работе PH не нужен.
  start                           порядок внедрения для агента
  guide [list|A01|PATH]           встроенные документы и шаблоны
  inspect ROOT [--format json] [--evidence FILE]
  context ROOT [--trace PATH] [--format json]    связи с источниками и строками
  brief --report FILE [--changed-since FILE] [--limit-bytes 4096]
  explain ID --report FILE
  plan ROOT [--save] [--replace OLD_PLAN]
  apply ROOT --dry-run | --approve PLAN
  status ROOT | next ROOT | verify ROOT
  record ROOT --id A01 --result pass|na|blocked|decision --by agent|owner|tool --note EVIDENCE
  version
  --handbook TRUSTED_PH_ROOT COMMAND   локальная редакция для разработки
inspect, context, plan: --frontend auto|yes|no --handoff auto|yes|no --runtime auto|codex
Для рабочего проекта с передачей вопросов используйте --handoff yes.
Миграция работает в отдельном Git worktree. inspect, context не запускают Git.
Запись только у plan --save, apply --approve и record. Подробности: ph guide inspector.md`

var errOpen = errors.New("есть незакрытые требования")

type options struct {
	scope
	root, format, id, report, changed, evidence, replace, approve, result, by, note string
	save, dry                                                                       bool
	budget                                                                          int
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 || slices.Contains(args, "--help") || args[0] == "help" || args[0] == "-h" {
		fmt.Println(usage)
		return nil
	}
	local := ""
	if args[0] == "--handbook" {
		if len(args) < 3 || args[1] == "" {
			return fmt.Errorf("expected --handbook DIR COMMAND")
		}
		local, args = args[1], args[2:]
	}
	cmd, args := args[0], args[1:]
	if cmd == "version" || cmd == "--version" {
		fmt.Println("ph", version)
		return nil
	}
	var h handbook
	var err error
	if local != "" {
		h, err = developerBook(local)
	} else {
		h, err = loadBook(files)
	}
	if err != nil {
		return err
	}
	switch cmd {
	case "start":
		fmt.Print(h.docs["prompts/project-harness.md"])
		return nil
	case "guide":
		if len(args) == 0 || args[0] == "list" {
			fmt.Println(strings.Join(sortedKeys(h.docs), "\n"))
			return nil
		}
		if text, ok := h.docs[args[0]]; ok {
			fmt.Print(text)
			return nil
		}
		for _, q := range h.questions {
			if q.ID == args[0] {
				fmt.Printf("%s · %s\n%s\n%s\n\n%s", q.ID, q.Source, q.Text, q.Next, h.docs[q.Guide])
				return nil
			}
		}
		return fmt.Errorf("unknown guide, use ph guide list")
	}
	var o options
	var target string
	f := flag.NewFlagSet(cmd, flag.ContinueOnError)
	if cmd != "brief" && cmd != "explain" {
		f.StringVar(&o.format, "format", "markdown", "markdown/json")
	}
	if cmd == "inspect" || cmd == "context" || cmd == "plan" {
		f.StringVar(&o.Runtime, "runtime", "auto", "auto/codex")
		f.StringVar(&o.Frontend, "frontend", "auto", "auto/yes/no")
		f.StringVar(&o.Handoff, "handoff", "auto", "auto/yes/no")
	}
	switch cmd {
	case "inspect":
		f.StringVar(&o.evidence, "evidence", "", "external evidence")
	case "explain", "brief":
		f.StringVar(&o.report, "report", "", "report")
		if cmd == "brief" {
			f.IntVar(&o.budget, "limit-bytes", 4096, "size")
			f.StringVar(&o.changed, "changed-since", "", "baseline")
		}
	case "plan":
		f.BoolVar(&o.save, "save", false, "save")
		f.StringVar(&o.replace, "replace", "", "old token")
	case "apply":
		f.BoolVar(&o.dry, "dry-run", false, "preview")
		f.StringVar(&o.approve, "approve", "", "approved token")
	case "record":
		f.StringVar(&o.id, "id", "", "audit ID")
		f.StringVar(&o.result, "result", "", "result")
		f.StringVar(&o.by, "by", "", "by")
		f.StringVar(&o.note, "note", "", "evidence")
	case "context":
		f.StringVar(&target, "trace", "", "document path")
	case "status", "next", "verify":
	default:
		return fmt.Errorf("unknown command %q; use ph --help", cmd)
	}
	if cmd != "brief" && len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		o.root, args = args[0], args[1:]
	}
	if err = f.Parse(args); err != nil {
		return err
	}
	if f.NArg() == 1 && o.root == "" && cmd != "brief" {
		o.root = f.Arg(0)
	} else if f.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	if o.root == "" && cmd != "brief" {
		return fmt.Errorf("missing ROOT or ID; use ph --help")
	}
	if !slices.Contains([]string{"", "auto", "codex"}, o.Runtime) || !choice(o.Frontend) || !choice(o.Handoff) || !slices.Contains([]string{"", "markdown", "json"}, o.format) {
		return fmt.Errorf("invalid scope or format")
	}
	switch cmd {
	case "brief", "explain":
		r, e := getReport(o.report)
		if e != nil {
			return e
		}
		if cmd == "brief" {
			return r.brief(o.changed, o.budget)
		}
		return r.explain(o.root)
	case "inspect", "context":
		r, e := inspect(h, o.root, o.scope, o.evidence)
		if e != nil {
			return e
		}
		if cmd == "context" {
			if target != "" {
				edges, e := r.Graph.trace(target)
				if e != nil {
					return e
				}
				if o.format == "json" {
					return printJSON(map[string]any{"trace": edges, "target": target, "input": r.Inputs[target], "partial": r.Graph.Partial})
				}
				r.Graph.Edges = edges
			}
			if o.format == "json" {
				return printJSON(r.Graph)
			}
			fmt.Printf("Статический граф · обязательное чтение ~%d байт · описания ~%d байт · неполный обход %t\n", r.Graph.RequiredBytes, r.Graph.DescriptionBytes, r.Graph.Partial)
			for _, ed := range r.Graph.Edges {
				fmt.Printf("%s:%d [%s, %s] → %s\n", ed.From, ed.Line, ed.Kind, ed.Evidence, ed.To)
			}
			return nil
		}
		if o.format == "json" {
			return printJSON(r)
		}
		r.markdown()
		return nil
	default:
		return migrate(ctx, cmd, h, o)
	}
}
func choice(v string) bool { return v == "" || v == "auto" || v == "yes" || v == "no" }
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "ph:", err)
		if errors.Is(err, errOpen) {
			os.Exit(1)
		}
		os.Exit(2)
	}
}
