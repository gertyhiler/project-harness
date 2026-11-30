# Audit, install, or update a project harness

Inputs: target checkout, handbook link, scope, requested mode
(`inspect`, `install`, or `update`), and any already agreed changes.

1. Start with the handbook's audit checklist in every mode. Resolve the target
   checkout, read its instructions and existing project decisions, and check
   every applicable checklist item. Use read-only inspection and report the
   evidence or the missing conditions. When Git hooks are in scope, trace the
   active hook chain and its setup entry point.
2. Return the filled Markdown checklist and a roadmap. For each gap, cite the
   reference rule, the observed behavior, the proposed repair, and how to
   verify it. Keep owner decisions separate and give options for genuinely open
   choices. Derive existing choices from their canonical project sources.
3. In `inspect` mode, finish after reporting the audit and roadmap. In
   `install` or `update` mode, apply only the changes already agreed or
   approved from that roadmap. Keep established project choices and unrelated
   changes. Worktree inputs, hook manager, release and acceptance steps, and
   Matt setup choices belong to the project owner when no decision exists.
4. When applying the approved SkillsX changes, use the latest version from each
   selected link in the handbook list. Remove entries deleted from that list
   only within the approved update and after checking installed dependencies.
5. Recheck the same audit items against the actual entry points. Update results
   with the checked revision or diff, command, observation, and any limitation.
   Keep project information inside its owning context.

Write the filled checklist, roadmap, decisions, and actual diff in Russian.
