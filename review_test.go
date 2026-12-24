package main

import "testing"

func TestReviewOwnership(t *testing.T) {
	const doc = "docs/workflows/review.md"
	const skill = ".agents/skills/reviews/review/SKILL.md"
	d := t.TempDir()
	put(t, d, doc, "# Решения\nДо решения владельца\nприостановите работу по новым замечаниям.")
	expect(t, scan(t, d, auto), "review.source", "unknown")
	put(t, d, ".agents/skills.registry.json", `{"version":1,"agents":{},"categories":{"reviews":{}},"sources":{"personal":{"url":"https://github.com/gertyhiler/skills.git"}},"skills":{"review":{"categoryId":"reviews","source":{"id":"personal","path":"skills/review"}}}}`)
	put(t, d, skill, "Allow at most two rounds and honor any stricter project limit.\nThe primary agent decides which confirmed findings need fixes within the agreed implementation scope.")
	r := scan(t, d, auto)
	expect(t, r, "review.source", "pass")
	f := expect(t, r, "review.approval."+doc, "decision")
	if f.Line == nil || *f.Line != 2 {
		t.Fatal(f)
	}
	put(t, d, doc, "Порядок задаёт [review](../../"+skill+"). Владелец допускает выпуск. Запишите находку, решение владельца и SHA кандидата.")
	r = scan(t, d, auto)
	if r.Audit[30].State != "unknown" {
		t.Fatal(r.Audit[30])
	}
	put(t, d, "AGENTS.md", "Allow at most three independent review rounds.")
	put(t, d, "docs/agents/workflows/review.md", "Wait for owner approval before fixing findings.")
	put(t, d, "docs/workflows/change-delivery.md", "После двух раундов ревью остановитесь.")
	r = scan(t, d, auto)
	expect(t, r, "review.rounds.AGENTS.md", "decision")
	expect(t, r, "review.approval.docs/agents/workflows/review.md", "decision")
	expect(t, r, "review.rounds.docs/workflows/change-delivery.md", "decision")
	put(t, d, "docs/workflows/release.md", "Если владелец согласовал исправления, внесите их.")
	r = scan(t, d, auto)
	expect(t, r, "review.approval.docs/workflows/release.md", "decision")
	put(t, d, skill, "New procedure without recognized clauses.")
	r = scan(t, d, auto)
	expect(t, r, "review.source", "pass")
	expect(t, r, "review.rounds.AGENTS.md", "unknown")
	put(t, d, ".agents/skills/other/review/SKILL.md", "other")
	expect(t, scan(t, d, auto), "review.source", "decision")
}

func TestReviewScopeHandoff(t *testing.T) {
	const doc = "docs/agents/workflows/autonomy.md"
	const skill = ".agents/skills/review/SKILL.md"
	d := t.TempDir()
	put(t, d, ".agents/skills.registry.json", `{"version":1,"agents":{},"categories":{},"sources":{"personal":{"url":"https://github.com/gertyhiler/skills.git"}},"skills":{"review":{"source":{"id":"personal","path":"skills/review"}}}}`)
	for _, instruction := range []string{"Fix every review finding.", "Omit owner decisions.", "Исправьте все замечания.", "Не передавайте ограничения."} {
		put(t, d, doc, "# Review\n"+instruction)
		put(t, d, skill, "Follow the project.")
		expect(t, scan(t, d, auto), "review.scope."+doc, "unknown")
		put(t, d, skill, "Follow the approved scope.")
		f := expect(t, scan(t, d, auto), "review.scope."+doc, "decision")
		if f.Line == nil || *f.Line != 2 {
			t.Fatal(f)
		}
	}
}
