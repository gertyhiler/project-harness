package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

type evidenceItem struct {
	Version string
	Exit    *int
	Result  struct {
		Findings, Warnings, Documents, Skills []any
		OK                                    *bool
		Status                                string
	}
}

func (r *report) external(file string) error {
	var env map[string]json.RawMessage
	if err := readJSON(file, &env); err != nil {
		return err
	}
	var snap string
	var reports map[string]json.RawMessage
	if len(env) != 2 || json.Unmarshal(env["snapshot"], &snap) != nil || json.Unmarshal(env["reports"], &reports) != nil || len(reports) == 0 {
		return fmt.Errorf("invalid evidence envelope")
	}
	for _, name := range sortedKeys(reports) {
		var item evidenceItem
		if json.Unmarshal(reports[name], &item) != nil {
			return fmt.Errorf("bad evidence item")
		}
		res := item.Result
		valid := snap == r.Snapshot && item.Exit != nil && res.Findings != nil && item.Version != ""
		f := fact{ID: "external." + name, Path: "--evidence", State: "unknown", Accepted: &valid, Digest: hash(reports[name]), Text: "не совпадает снимок или формат отчёта"}
		empty := len(res.Findings) == 0
		switch name {
		case "skillsx":
			f.Audit = "A24"
			valid = valid && res.OK != nil && res.Warnings != nil && *res.OK == empty && ((*item.Exit == 0 && empty) || (*item.Exit == 1 && !empty))
		case "setup-workflows":
			f.Audit = "A30"
			code, ok := map[string]int{"ready": 0, "needs-attention": 1, "invalid-inventory": 2}[res.Status]
			valid = valid && ok && *item.Exit == code && res.Documents != nil && res.Skills != nil && (code == 0) == empty
		default:
			return fmt.Errorf("unknown evidence provider")
		}
		if valid {
			f.Text = fmt.Sprintf("формат принят, находок %d, предупреждений %d, документов %d, код %d. Проверить происхождение", len(res.Findings), len(res.Warnings), len(res.Documents), *item.Exit)
		}
		r.Facts = append(r.Facts, f)
	}
	return nil
}
func printJSON(v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	_, e = fmt.Println(string(b))
	return e
}
func (r report) markdown() {
	fmt.Printf("# PH %s · %s\n\nСтатические наблюдения. Запуск проверок и готовность требуют доказательств.\n", r.Engine, r.Snapshot)
	for _, q := range r.Audit {
		fmt.Printf("\n## %s [%s] %s\n%s · %s\n", q.ID, q.State, q.Text, q.Source, q.Next)
		for _, f := range r.Facts {
			if f.Audit == q.ID {
				p := f.Path
				if f.Line != nil {
					p += fmt.Sprintf(":%d", *f.Line)
				}
				fmt.Printf("- %s [%s] %s — %s\n", f.ID, f.State, p, f.Text)
			}
		}
	}
	fmt.Printf("\nГраф: %d связей. Оценка обязательного чтения %d байт, описания навыков ~%d байт. Это не телеметрия.\n", len(r.Graph.Edges), r.Graph.RequiredBytes, r.Graph.DescriptionBytes)
}
func getReport(p string) (report, error) {
	var r report
	if e := readJSON(p, &r); e != nil {
		return r, e
	}
	if r.Schema != 1 || r.Snapshot == "" || len(r.Audit) == 0 || r.Inputs == nil {
		return r, fmt.Errorf("invalid report")
	}
	return r, nil
}
func (r report) explain(id string) error {
	qid := id
	for _, f := range r.Facts {
		if f.ID == id {
			qid = f.Audit
		}
	}
	for _, q := range r.Audit {
		if q.ID == qid {
			facts := []fact{}
			for _, f := range r.Facts {
				if f.ID == id || f.Audit == id {
					facts = append(facts, f)
				}
			}
			return printJSON(map[string]any{"snapshot": r.Snapshot, "audit": q, "facts": facts})
		}
	}
	return fmt.Errorf("unknown ID %q", id)
}

type change struct {
	ID     string `json:"id"`
	State  string `json:"state"`
	Path   string `json:"path,omitempty"`
	Line   *int   `json:"line,omitempty"`
	Text   string `json:"fact,omitempty"`
	Source string `json:"source,omitempty"`
	Next   string `json:"next,omitempty"`
}

func (r report) index() map[string]change {
	out := map[string]change{}
	for _, f := range r.Facts {
		out[f.ID] = change{ID: f.ID, State: f.State, Path: f.Path, Line: f.Line, Text: f.Text}
	}
	for _, q := range r.Audit {
		out[q.ID] = change{ID: q.ID, State: q.State, Source: q.Source, Next: q.Next}
	}
	return out
}
func (r report) brief(previous string, budget int) error {
	out := map[string]any{"snapshot": r.Snapshot, "schema": r.Schema, "policy": r.Policy, "policyDigest": r.PolicyDigest, "scope": r.Scope}
	now := r.index()
	old := map[string]change{}
	if previous != "" {
		other, e := getReport(previous)
		if e != nil {
			return e
		}
		if r.Scope != other.Scope || r.Engine != other.Engine || r.PolicyDigest != other.PolicyDigest {
			return fmt.Errorf("incompatible reports")
		}
		old = other.index()
		n := 0
		for p, v := range r.Inputs {
			if other.Inputs[p] != v {
				n++
			}
		}
		for p := range other.Inputs {
			if _, ok := r.Inputs[p]; !ok {
				n++
			}
		}
		out["changedInputs"] = n
	}
	var delta []change
	for id, v := range now {
		if previous == "" && (v.State == "pass" || v.State == "na") {
			continue
		}
		if o, ok := old[id]; !ok || hash(o) != hash(v) {
			delta = append(delta, v)
		}
	}
	for id := range old {
		if _, ok := now[id]; !ok {
			delta = append(delta, change{ID: id, State: "removed"})
		}
	}
	priority := []string{"fail", "decision", "unknown", "pass", "na", "removed"}
	slices.SortFunc(delta, func(a, b change) int {
		if a.State != b.State {
			return slices.Index(priority, a.State) - slices.Index(priority, b.State)
		}
		if (a.Source == "") != (b.Source == "") {
			if a.Source == "" {
				return -1
			}
			return 1
		}
		return strings.Compare(a.ID, b.ID)
	})
	if delta == nil {
		delta = []change{}
	}
	// Find the longest ordered prefix within the requested byte budget.
	n := sortLimit(len(delta), func(i int) bool {
		out["changes"] = delta[:i]
		out["omitted"] = len(delta) - i
		b, e := json.Marshal(out)
		return e == nil && len(b)+1 <= budget
	})
	if n < 0 {
		return fmt.Errorf("limit too small")
	}
	out["changes"] = delta[:n]
	out["omitted"] = len(delta) - n
	return printJSON(out)
}
func sortLimit(n int, fits func(int) bool) int {
	lo, hi := -1, n+1
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if fits(mid) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}
