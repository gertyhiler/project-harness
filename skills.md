# Реестр скиллов

## Подключение через SkillsX

Сверь `skillsx --help`, доступные источники, категории и текущий реестр.
Используй каталог пакета из URL как путь без SKILL.md. ID установки —
последний сегмент каталога, он может отличаться от заголовка ссылки.
Проверь зависимости и разрешение имён, затем запусти `skillsx verify`.
Не сбрасывай уже принятые источники, локальные пакеты и закреплённые ревизии.

Пример для нового реестра с уже выбранным источником и категорией:

```sh
skillsx source personal --url https://github.com/gertyhiler/skills.git --ref main
skillsx install investigate --source personal --path skills/investigate --category processes
skillsx verify
```

Автор [удалил setup-pre-commit](https://github.com/mattpocock/skills/commit/1320975ca8826bf14b81e57e8368199f49b639f0).
Не запускай его из старой установки. Проверь потребителей и замени этот путь
по [Quality Gates](base/quality-gates.md) с сохранением частичного staging.

## Обязательные

### Matt Pocock

- [ask-matt](https://github.com/mattpocock/skills/blob/main/skills/engineering/ask-matt/SKILL.md)
- [code-review](https://github.com/mattpocock/skills/blob/main/skills/engineering/code-review/SKILL.md)
- [codebase-design](https://github.com/mattpocock/skills/blob/main/skills/engineering/codebase-design/SKILL.md)
- [diagnosing-bugs](https://github.com/mattpocock/skills/blob/main/skills/engineering/diagnosing-bugs/SKILL.md)
- [domain-modeling](https://github.com/mattpocock/skills/blob/main/skills/engineering/domain-modeling/SKILL.md)
- [git-guardrails-claude-code](https://github.com/mattpocock/skills/blob/main/skills/misc/git-guardrails-claude-code/SKILL.md)
- [grill-me](https://github.com/mattpocock/skills/blob/main/skills/productivity/grill-me/SKILL.md)
- [grill-with-docs](https://github.com/mattpocock/skills/blob/main/skills/engineering/grill-with-docs/SKILL.md)
- [grilling](https://github.com/mattpocock/skills/blob/main/skills/productivity/grilling/SKILL.md)
- [handoff](https://github.com/mattpocock/skills/blob/main/skills/productivity/handoff/SKILL.md)
- [implement](https://github.com/mattpocock/skills/blob/main/skills/engineering/implement/SKILL.md)
- [improve-codebase-architecture](https://github.com/mattpocock/skills/blob/main/skills/engineering/improve-codebase-architecture/SKILL.md)
- [migrate-to-shoehorn](https://github.com/mattpocock/skills/blob/main/skills/misc/migrate-to-shoehorn/SKILL.md)
- [prototype](https://github.com/mattpocock/skills/blob/main/skills/engineering/prototype/SKILL.md)
- [research](https://github.com/mattpocock/skills/blob/main/skills/engineering/research/SKILL.md)
- [setup-matt-pocock-skills](https://github.com/mattpocock/skills/blob/main/skills/engineering/setup-matt-pocock-skills/SKILL.md)
- [tdd](https://github.com/mattpocock/skills/blob/main/skills/engineering/tdd/SKILL.md)
- [to-spec](https://github.com/mattpocock/skills/blob/main/skills/engineering/to-spec/SKILL.md)
- [to-tickets](https://github.com/mattpocock/skills/blob/main/skills/engineering/to-tickets/SKILL.md)
- [triage](https://github.com/mattpocock/skills/blob/main/skills/engineering/triage/SKILL.md)
- [wait-what](https://github.com/mattpocock/skills/blob/main/skills/productivity/wait-what/SKILL.md)
- [wayfinder](https://github.com/mattpocock/skills/blob/main/skills/engineering/wayfinder/SKILL.md)
- [wizard](https://github.com/mattpocock/skills/blob/main/skills/engineering/wizard/SKILL.md)
- [writing-for-agents](https://github.com/mattpocock/skills/blob/main/skills/productivity/writing-for-agents/SKILL.md)

### Личные рабочие процессы

- [architecture-audit](https://github.com/gertyhiler/skills/blob/main/skills/architecture-audit/SKILL.md) — запуск только по явному запросу на архитектурную ревизию.
- [check-release](https://github.com/gertyhiler/skills/blob/main/skills/check-release/SKILL.md)
- [clean-worktrees](https://github.com/gertyhiler/skills/blob/main/skills/clean-worktrees/SKILL.md)
- [commit](https://github.com/gertyhiler/skills/blob/main/skills/commit/SKILL.md)
- [debug](https://github.com/gertyhiler/skills/blob/main/skills/debug/SKILL.md)
- [deliver-to](https://github.com/gertyhiler/skills/blob/main/skills/deliver-to/SKILL.md)
- [design-tests](https://github.com/gertyhiler/skills/blob/main/skills/design-tests/SKILL.md)
- [investigate](https://github.com/gertyhiler/skills/blob/main/skills/investigate/SKILL.md)
- [organize-code](https://github.com/gertyhiler/skills/blob/main/skills/organize-code/SKILL.md)
- [review](https://github.com/gertyhiler/skills/blob/main/skills/review/SKILL.md)
- [review-compatibility](https://github.com/gertyhiler/skills/blob/main/skills/review-compatibility/SKILL.md)
- [review-delivery](https://github.com/gertyhiler/skills/blob/main/skills/review-delivery/SKILL.md)
- [review-docs](https://github.com/gertyhiler/skills/blob/main/skills/review-docs/SKILL.md)
- [review-tests](https://github.com/gertyhiler/skills/blob/main/skills/review-tests/SKILL.md)
- [setup-workflows](https://github.com/gertyhiler/skills/blob/main/skills/setup-workflows/SKILL.md)
- [verify-changes](https://github.com/gertyhiler/skills/blob/main/skills/verify-changes/SKILL.md)

## Обязательные при условии

- [to-questionnaire](https://github.com/mattpocock/skills/blob/main/skills/productivity/to-questionnaire/SKILL.md) — Предусмотреть в рабочих проектах, где может понадобиться передача вопросов другому человеку. В личных проектах, демо, вспомогательных проектах и сервисах по умолчанию не требуется.

## Одобренные для сценария

- [lplan](https://github.com/lucasmeijer/lucas-skills/blob/main/skills/lplan/SKILL.md) — Когда цель ясна и нужно согласовать несколько решений, предложи их по порядку значимости. Покажи риски сразу, а обоснования и альтернативы оставь доступными по запросу. Для простых исправлений и уже согласованной работы этот шаг не нужен.

- [grafana-access](https://github.com/gertyhiler/skills/blob/main/skills/grafana-access/SKILL.md) — Grafana используется в рабочих процедурах проекта.
- [postgresql-access](https://github.com/gertyhiler/skills/blob/main/skills/postgresql-access/SKILL.md) — Нужно чтение PostgreSQL в согласованных процедурах.
- [review-accessibility](https://github.com/gertyhiler/skills/blob/main/skills/review-accessibility/SKILL.md) — Изменение затрагивает доступность интерфейса.
- [review-design](https://github.com/gertyhiler/skills/blob/main/skills/review-design/SKILL.md) — Результат сравнивается с согласованным дизайном.
- [review-seo](https://github.com/gertyhiler/skills/blob/main/skills/review-seo/SKILL.md) — Изменение влияет на индексацию или обнаружение публичных страниц.

## Одобренные для стека

### Frontend

- [feature-sliced-design](https://github.com/feature-sliced/skills/blob/master/feature-sliced-design/SKILL.md) — Feature-Sliced Design принят в проекте.
- [vercel-composition-patterns](https://github.com/vercel-labs/agent-skills/blob/main/skills/composition-patterns/SKILL.md) — React-компоненты и их композиция.
- [vercel-react-best-practices](https://github.com/vercel-labs/agent-skills/blob/main/skills/react-best-practices/SKILL.md) — React / Next.js.
- [vercel-react-view-transitions](https://github.com/vercel-labs/agent-skills/blob/main/skills/react-view-transitions/SKILL.md) — React-проект использует View Transition API.

### Backend

- [nestjs-best-practices](https://github.com/kadajett/agent-nestjs-skills/blob/main/skills/nestjs-best-practices/SKILL.md) — NestJS.
- [cqrs-implementation](https://github.com/wshobson/agents/blob/main/plugins/backend-development/skills/cqrs-implementation/SKILL.md) — CQRS принят в архитектуре.
- [prisma-client-api](https://github.com/prisma/skills/blob/main/prisma-client-api/SKILL.md) — Prisma Client.
- [supabase-postgres-best-practices](https://github.com/supabase/agent-skills/blob/main/skills/supabase-postgres-best-practices/SKILL.md) — PostgreSQL, включая проекты вне Supabase.
