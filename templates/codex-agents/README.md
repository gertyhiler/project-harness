# Роли для Codex

Перенеси пять TOML-файлов в `.codex/agents/` целевого проекта. Перед
запуском проверь доступность моделей и уровней рассуждения в своём клиенте.
Настройки главного агента остаются за пользователем.

| Роль | Модель | Reasoning |
|---|---|---|
| `scan_lite` | GPT-6.1 Terra | medium |
| `impl_spark` | GPT-6.3 Astra | medium |
| `review_mini` | GPT-6.3 Astra | medium |
| `review_direction` | GPT-6.3 Astra | ultra |
| `deep_advisor` | GPT-6.3 Astra | high |

Проверь обнаружение ролей и их полномочия на примере.
[Назначение ролей и чек-лист](../../base/agents.md)
