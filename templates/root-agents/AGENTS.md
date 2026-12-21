# Repository instructions

These instructions apply to this repository. Read any applicable nested
instructions before working in a specific module.
For the project overview and local commands, start with `README.md` and `make help`.

## Required

- Read the relevant code, tests, and project contract before changing behavior.
  Preserve changes outside the requested scope.
- If the scope or risk changes at any step, including during implementation,
  consult the project decision rules linked from the current step in
  `docs/workflows/change-delivery.md` before proceeding. Ask the decision owner
  if the rules do not cover the proposed action.
- Before reporting completion, run the checks required by the project verification
  workflow. Report the command, checked revision or diff, and result.
- Unless restricted by the user or project, implementation includes a task
  branch, commits, push and a Draft PR/MR after the first meaningful commit.
  Push each subsequent meaningful commit unless project cadence differs.
  Follow the delivery workflow for blockers. Before stopping, reconcile local
  work, remote SHA and review status. Record any remaining work and next action.
  Merge, deployment and release require their own authority.
- Push only if the project's pre-push hook passes on the outgoing change. If a
  required check fails or cannot run, stop and report the blocker.

## Where to go

- Implementation or review: read the relevant parts of `docs/CODING_STANDARDS.md`,
  `docs/ARCHITECTURE.md`, and `docs/TESTING.md`.
- Only on explicit request for an architecture audit, use `architecture-audit`
  with `docs/ARCHITECTURE.md`. Discuss findings before changing scope or filing issues.
- Verification: follow `docs/agents/workflows/verification.md`.
- Unexplained runtime failure: start with
  `docs/agents/workflows/investigation.md`. Use the installed `investigate` skill
  when it fits the request.
- Publishing or release: use the current step in `docs/workflows/change-delivery.md`.
  Follow its required checks.
- Skills, prompts, or local agent setup: read `.agents/AGENTS.md`.
