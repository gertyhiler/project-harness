package main

import (
	"regexp"
	"strings"
)

var (
	makeBlock   = regexp.MustCompile(`^(override\s+)?(define|ifeq|ifneq|ifdef|ifndef)\b`)
	endBlock    = regexp.MustCompile(`^(endif|endef)\b`)
	dynamicMake = regexp.MustCompile(`^(-?include|sinclude)\b|\$[({]eval\b`)
	makeName    = regexp.MustCompile(`^[\w./ \t-]+$`)
	makeCall    = regexp.MustCompile(`\$[({]MAKE[)}]`)
	hookRef     = regexp.MustCompile(`scripts/checks/\w[\w.-]*`)
)

func (a *inspector) engineering() {
	const makefile = "Makefile"
	raw := a.file(makefile)
	dynamic := a.state(makefile) == "unknown"
	declared := map[string]int{}
	conditional := map[string]bool{}
	depth, start := 0, 0
	joined := ""
	delegated := false
	for i, l := range strings.Split(raw, "\n") {
		if !delegated && strings.HasPrefix(l, "\t") && makeCall.MatchString(l) {
			a.add(8, "make.delegate", "unknown", makefile, "вложенный вызов Make", i+1)
			delegated = true
		}
		if joined == "" {
			start = i + 1
		}
		l = joined + l
		if strings.HasSuffix(l, "\\") {
			joined = strings.TrimSuffix(l, "\\") + " "
			continue
		}
		joined = ""
		if strings.HasPrefix(l, "\t") {
			continue
		}
		l, _, _ = strings.Cut(l, "#")
		l = strings.TrimSpace(l)
		if makeBlock.MatchString(l) {
			depth++
			continue
		}
		if endBlock.MatchString(l) {
			depth = max(0, depth-1)
			continue
		}
		dynamic = dynamic || dynamicMake.MatchString(l)
		left, right, ok := strings.Cut(l, ":")
		if !ok || strings.HasPrefix(right, "=") || strings.HasPrefix(right, ":=") || strings.Contains(left, "=") {
			continue
		}
		if !makeName.MatchString(left) {
			dynamic = true
			continue
		}
		for _, name := range strings.Fields(left) {
			if depth != 0 {
				conditional[name] = true
			} else if declared[name] == 0 {
				declared[name] = start
			}
		}
	}
	for _, name := range a.book.targets {
		state := "fail"
		if declared[name] > 0 {
			state = "pass"
		} else if dynamic || conditional[name] || joined != "" || depth != 0 {
			state = "unknown"
		}
		a.add(7, "MAKE."+name, state, makefile, "объявление цели "+name, declared[name])
	}
	for _, dir := range []string{".githooks", ".husky"} {
		for _, hook := range strings.Fields("pre-commit commit-msg pre-push") {
			p := dir + "/" + hook
			raw := a.file(p)
			if a.state(p) != "pass" {
				continue
			}
			a.add(14, p, "unknown", p, "проверить активную цепочку")
			for i, l := range strings.Split(raw, "\n") {
				if strings.HasPrefix(strings.TrimSpace(l), "#") {
					continue
				}
				if ref := hookRef.FindString(l); ref != "" {
					a.file(ref)
					state := "unknown"
					if a.state(ref) == "pass" {
						state = "pass"
					}
					a.add(15, "hook.ref."+dir[1:]+"."+hook, state, p, "ссылка "+ref, i+1)
					break
				}
			}
		}
	}
	a.presence(15, "checks.dir", "scripts/checks", true)
	for _, p := range []string{".github/workflows", ".gitlab-ci.yml"} {
		a.read(p, p == ".github/workflows", false)
		if a.state(p) == "pass" {
			a.add(21, "ci."+p, "unknown", p, "подтвердить запуск на дереве кандидата")
		}
	}
}
