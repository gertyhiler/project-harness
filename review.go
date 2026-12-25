package main

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

var releaseMarker = regexp.MustCompile(`(?i)check-release`)

// These are topics to compare, not a project policy or an assumed round limit.
var reviewTopics = []struct {
	id, description string
	skill, local    *regexp.Regexp
}{
	{"rounds", "лимит или порядок раундов",
		regexp.MustCompile(`(?i)at most\s+\w+\s+rounds?\b`),
		regexp.MustCompile(`(?i)раунд[а-яё]*|\brounds?\b|до\s+\d+\s+итераций\s+ревью|repeat\s+review\s+until`)},
	{"scope", "границы исправлений и передача ограничений",
		regexp.MustCompile(`(?i)agreed implementation scope|approved scope`),
		regexp.MustCompile(`(?i)(?:fix|resolve)\s+(?:all|every)\s+(?:review\s+)?(?:findings?|issues?)|исправ(?:ить|ьте|ляй)\s+все\s+(?:замечания|находки)|(?:omit|withhold)\s+(?:owner decisions|constraints)|не передава(?:й|ть|йте)\s+ограничения`)},
	{"approval", "согласование исправлений",
		regexp.MustCompile(`(?i)primary agent decides\s+which confirmed findings need fixes`),
		regexp.MustCompile(`(?i)до решения владельца\s+приостановите|согласуйте их решение с владельцем|` +
			`(?:согласу|согласова|одобрен|разрешени|дождитесь решения|спроси[т]?е? владельца)[^.!?]{0,65}(?:исправлен|замечани|находк)|` +
			`(?:исправлен|замечани|находк)[^.!?]{0,65}(?:согласов|одобрени|получите решение владельца|до решения владельца)|` +
			`(?:approval|permission|confirmation|ask the owner)[^.!?]{0,64}(?:fix|finding)|(?:fix|finding)[^.!?]{0,64}(?:owner approval|owner confirmation|approval from the owner)`)},
}

func firstLine(raw string, re *regexp.Regexp) int {
	if m := re.FindStringIndex(raw); m != nil {
		return 1 + strings.Count(raw[:m[0]], "\n")
	}
	return 0
}

func (a *inspector) reviewPolicy(valid bool, reg registry, paths []string) {
	const registryPath = ".agents/skills.registry.json"
	entry := reg.Skills["review"]
	source := ""
	switch {
	case len(paths) > 1:
		a.add(31, "review.source", "decision", registryPath, "несколько установок review, установить действующую")
	case !valid || entry == nil || len(paths) != 1 || (entry.CategoryID != "" && !skillName.MatchString(entry.CategoryID)) ||
		path.Dir(paths[0]) != path.Join(".agents/skills", entry.CategoryID, "review") ||
		strings.TrimSpace(a.file(paths[0])) == "":
		a.add(31, "review.source", "unknown", registryPath, "проверить реестр и доступность установленного review")
	default:
		source = paths[0]
		a.add(31, "review.source", "pass", source, "найден установленный review, сверить происхождение по A24–A25")
	}
	inputs := reviewInputs()
	for _, p := range inputs {
		raw := a.file(p)
		if a.state(p) != "pass" {
			continue
		}
		if strings.Contains(p, "/workflows/") {
			n := firstLine(raw, releaseMarker)
			msg := "нет явного маркера check-release"
			if n > 0 {
				msg = "упоминание check-release"
			}
			a.add(31, "release."+p, "unknown", p, msg, n)
		}
	}
	for _, topic := range reviewTopics {
		line := 0
		if source != "" {
			line = firstLine(a.file(source), topic.skill)
			if line == 0 {
				a.add(31, "review.manual."+topic.id, "unknown", source, "проверить вручную: "+topic.description)
			}
		}
		for _, p := range inputs {
			raw := a.file(p)
			if n := firstLine(raw, topic.local); n > 0 {
				state, msg := "unknown", "нет распознанного правила review для сравнения"
				if line > 0 {
					state = "decision"
					msg = fmt.Sprintf("проверить конфликт или пересказ (%s), сверить с %s:%d", topic.description, source, line)
				}
				a.add(31, "review."+topic.id+"."+p, state, p, msg, n)
			}
		}
	}
}

func reviewInputs() []string {
	paths := []string{"AGENTS.md", ".agents/AGENTS.md", "CLAUDE.md", "CONTRIBUTING.md"}
	for _, dir := range []string{"docs/workflows", "docs/agents/workflows", "docs/agents"} {
		for _, name := range []string{"review.md", "delivery.md", "change-delivery.md", "release.md", "autonomy.md"} {
			paths = append(paths, dir+"/"+name)
		}
	}
	return paths
}
