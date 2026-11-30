# Repository agent layer

Read the root agent instructions first. Follow the repository's own workflow
and documentation routes.

- `local/`: ignored machine configuration and durable local helpers.
- `tmp/`: ignored disposable logs, exports, and tool results.
- `work/`: ignored drafts and session handoffs.
- `prompts/`: tracked prompts for repeatable agent tasks.
- `scripts/`: tracked agent-layer utilities. Project quality checks live
  in the root `scripts/checks/`.
- `skills/`: installed skills in the shared category layout.
- `skills.registry.json`: installed skill inventory managed by SkillsX.

Keep only `README.md` tracked in `local/`, `tmp/`, and `work/`. Use the
shortest-lived suitable directory. Keep secret values in local configuration.
Derive decisions, commands, and integrations from the owning checkout.
