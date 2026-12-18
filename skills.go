package main

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

type registry struct {
	Version int
	Sources map[string]struct{ URL, Ref string }
	Skills  map[string]*struct {
		CategoryID string
		Source     struct{ ID, Path string }
	}
	Agents, Categories map[string]any
}

var skillName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)
var description = regexp.MustCompile(`(?m)^description:\s*([^\n]+)`)

func (a *inspector) registry() {
	const p = ".agents/skills.registry.json"
	raw := a.presence(4, "LAYER.17", p, false)
	a.file("skills-lock.json")
	if a.state("skills-lock.json") == "pass" {
		a.add(24, "skills.manager", "decision", "skills-lock.json", "уточнить владельца установки")
	}
	var reg registry
	valid := decode([]byte(raw), &reg) == nil && reg.Version == 1 && reg.Sources != nil && reg.Agents != nil && reg.Skills != nil && reg.Categories != nil
	for k, v := range reg.Skills {
		if v == nil || !skillName.MatchString(k) {
			valid = false
		}
	}
	if !valid && a.state(p) == "pass" {
		a.add(24, "registry", "unknown", p, "не удалось прочесть реестр v1")
	}
	installed := map[string][]string{}
	const base = ".agents/skills"
	var scan func(string, int)
	scan = func(dir string, depth int) {
		for _, name := range a.list(dir) {
			if !skillName.MatchString(name) {
				continue
			}
			folder := dir + "/" + name
			f := folder + "/SKILL.md"
			raw := a.file(f)
			if a.state(f) == "pass" {
				installed[name] = append(installed[name], f)
				if m := description.FindStringSubmatch(raw); m != nil {
					a.Graph.DescriptionBytes += len(m[1])
				}
				var deps struct{ Dependencies []struct{ Path string } }
				meta := folder + "/agents/skillsx.json"
				data := a.file(meta)
				if a.state(meta) == "pass" {
					if decode([]byte(data), &deps) != nil {
						a.add(24, "metadata."+folder, "unknown", meta, "проверить зависимости")
						continue
					}
					for i, d := range deps.Dependencies {
						if i >= 128 {
							a.Graph.Partial = true
							break
						}
						id := path.Base(d.Path)
						if !skillName.MatchString(id) {
							continue
						}
						a.Graph.Edges = append(a.Graph.Edges, edge{From: meta, To: "skill:" + id, Kind: "depends-on", Evidence: "manifest"})
						if reg.Skills[id] == nil {
							a.add(24, fmt.Sprintf("dep.%s.%d", folder, i), "unknown", meta, "проверить зависимость "+id)
						}
					}
				}
			} else if depth > 0 {
				scan(folder, depth-1)
			}
		}
	}
	scan(base, 1)
	a.reviewPolicy(valid, reg, installed["review"])
	if a.Scope.Handoff == "auto" {
		a.add(25, "handoff", "decision", p, "передача вопросов другим людям возможна? Уточнить --handoff yes|no")
	}
	for _, s := range a.book.skills {
		id := path.Base(s.dir)
		required := s.group == "required" || s.group == "handoff" && a.Scope.Handoff == "yes"
		state := "decision"
		msg := "проверить применимость"
		if required {
			state = "fail"
			msg = "нет обязательного ID"
		}
		if s.group == "handoff" && a.Scope.Handoff == "no" {
			state = "na"
			msg = "передача вопросов не требуется"
		}
		if !valid && a.state(p) != "fail" {
			state = "unknown"
			msg = "проверить реестр"
		} else if ent := reg.Skills[id]; ent != nil {
			origin := reg.Sources[ent.Source.ID]
			url := strings.TrimSuffix(origin.URL, ".git")
			state = "decision"
			msg = "сверить источник или pin"
			if (url == "https://github.com/"+s.repo || url == "git@github.com:"+s.repo) && ent.Source.Path == s.dir && strings.TrimPrefix(origin.Ref, "refs/heads/") == s.ref {
				state = "pass"
				msg = "ID, источник и путь совпадают"
			}
		}
		a.add(25, "SK."+s.name, state, p, fmt.Sprintf("%s · skills.md:%d · %s", s.group, s.line, msg))
	}
	keys := []string{}
	for k := range installed {
		keys = append(keys, k)
	}
	for k := range reg.Skills {
		if skillName.MatchString(k) {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	for _, k := range slices.Compact(keys) {
		paths := installed[k]
		state, msg := "pass", "есть файл и запись, подтвердить видимость в клиенте"
		if len(paths) == 0 {
			state, msg = "unknown", "PD-10: проверить размещение SKILL.md"
		} else if len(paths) > 1 {
			state, msg = "decision", "проверить коллизию имён"
		} else if reg.Skills[k] == nil {
			state, msg = "decision", "файл вне реестра"
		}
		a.add(24, "inventory."+k, state, base, msg)
		a.Graph.Skills = append(a.Graph.Skills, paths...)
	}
}
