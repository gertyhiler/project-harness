# Project Harness

PH используют для внедрения, обновления и проверки инженерных практик.
[Подготовленный проект самодостаточен](base/practice.md#самодостаточность-проекта).
После удаления `ph` разработчики и агенты продолжают работать по инструкциям репозитория.
CLI читает локальный checkout и содержит руководство, шаблоны и реестр навыков.
Для аудита не нужны сеть, ключи API или копия репозитория PH.

## Принципы и жизненный цикл

[20 принципов Project Harness](docs/principles.ru.md) · [20 principles of Project Harness](docs/principles.md)

[Заметка о принципах](https://gertyhiler.github.io/ru/writing/project-harness-principles/) · [Principles article](https://gertyhiler.github.io/en/writing/project-harness-principles/)

[Жизненный цикл продукта](docs/product-lifecycle.ru.md) · [Product lifecycle](docs/product-lifecycle.md)

[Интерактивная схема](https://gertyhiler.github.io/ru/writing/agent-context/) · [Interactive guide](https://gertyhiler.github.io/en/writing/agent-context/)

## Установка

[Early Access v0.2.3](https://github.com/gertyhiler/project-harness/releases/tag/v0.2.3)
для macOS и Linux на ARM64 и x86-64.

```sh
brew tap gertyhiler/tap
brew trust --formula gertyhiler/tap/ph
brew install gertyhiler/tap/ph
ph --version
```

Команда `brew trust` нужна в версиях Homebrew с явным доверием к формуле.
Для обновления выполните `brew update` и `brew upgrade gertyhiler/tap/ph`.

Без Homebrew скачайте архив своей платформы и `SHA256SUMS` из релиза.
Для Mac с Apple Silicon выполните в каталоге загрузки:

```sh
archive=ph_0.2.3_darwin_arm64.tar.gz
grep -F "  $archive" SHA256SUMS | shasum -a 256 -c - &&
  tar -xzf "$archive" ph && ./ph --version
```

Для Linux используйте `linux` вместо `darwin`, для x86-64 — `amd64` вместо `arm64`.
Поместите проверенный файл `ph` в каталог из `PATH` или вызывайте его по полному пути.

## Первый аудит

Из корня проекта выполните команды чтения:

```sh
ph start
ph inspect .
ph context .
ph guide list
```

Пример поручения агенту для аудита проекта

> Запусти `ph start`. Проверь текущий проект по встроенному руководству PH.
> Покажи расхождения и предложи план. Сохрани действующие решения команды
> и остановись перед несогласованными изменениями.

Установка не меняет проекты и настройки агентов. Для миграции нужны Git и
отдельный worktree. Сохранение плана, применение и запись результатов — отдельные
действия. PH не вызывает модель, не устанавливает навыки и не публикует изменения.

[Порядок работы агента](prompts/project-harness.md) · [CLI и ограничения](inspector.md)
· [Единая практика](base/practice.md) · [Аудит](audit.md) · [Применение](checklist.md)

## Сборка из исходников

Нужны Go 1.25+ и Git. Для первой загрузки зависимостей может потребоваться сеть.

```sh
go test -race ./...
go vet ./...
go build -trimpath -o /tmp/ph .
sh build.sh /path/to/output
```

Скрипт создаёт бинарники, архивы для четырёх платформ и файл `SHA256SUMS`.
Для публикации используйте пустой каталог вне checkout и сборку из ревизии тега.

## База

Первые три раздела идут в порядке подключения.

1. [Структура `.agents/`](base/agent-layer.md) — единое дерево и готовый шаблон.
   [Корневой `AGENTS.md`](base/root-agents.md) — обязательные правила на входе и маршруты по проекту.
2. [Контракт Makefile](base/makefile.md) — двенадцать команд и их общий смысл.
3. [Quality Gates](base/quality-gates.md) — коммит, push и механический допуск к выпуску.
4. [Подготовка worktree](base/worktrees.md) — воспроизводимые локальные файлы и зависимости.
5. [Роли агентов](base/agents.md) — пять ролей и их подключение в поддерживаемых рантаймах.
6. [Документация и рабочие процессы](base/project-docs.md) — стандарты, маршруты и setup-скиллы.
7. [От задачи до production](base/change-delivery.md) — независимое ревью, допуск по риску и проверка релиза.
8. [Реестр скиллов](skills.md) — обязательные и одобренные скиллы. Установкой управляет SkillsX.

## Возможности

- [Скиллы под стек](skills.md#одобренные-для-стека) — выбери по фактическому стеку проекта.
- [DESIGN.md](capabilities/design.md) — подключи для frontend-репозитория.

## Граница руководства

Общие файлы и примеры используют нейтральные имена. Трекер, команды стека, настройки
доступа, дизайн, данные и внутренние инструкции добавляются из целевого проекта.
Передавай агенту руководство и материалы только целевого checkout. Контекст
рабочего пространства и его стартовый хук находятся за границей этого руководства.

## Благодарности и источники

- Спасибо Мэтту Пококу за открытый набор инженерных скиллов. Часть из них вошла
  в базу этого руководства. [Matt Pocock’s Skills](https://github.com/mattpocock/skills)
- Спасибо Кириллу Мокевнину, сооснователю Хекслета, за практическое описание
  Quality Gates и принципа закреплять проверяемые правила в инструментах.
  [Шлюзы качества](https://mokevnin.github.io/agentic-coding-design-patterns/ru/quality-gates.html) ·
  [Dev Quality Gates](https://github.com/mokevnin/dev-quality-gates)

### Материалы по агентскому код-ревью

- Anthropic описывает, как несколько агентов параллельно ищут проблемы в diff,
  после чего отдельный этап проверяет их замечания по коду.
  [Claude Code Review](https://code.claude.com/docs/en/code-review#how-reviews-work)
- OpenAI показывает, как оценивать агентское ревью по существенности замечаний
  и числу ложных срабатываний.
  [A Practical Approach to Verifying Code at Scale](https://openai.com/safety-alignment/scaling-code-verification/)
