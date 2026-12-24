# Repository instructions

These instructions apply to this repository. Read any applicable nested
instructions before working in a specific module.
For the project overview and local commands, start with `README.md` and `make help`.

## Required

- Read the relevant code, tests, and project contract before changing behavior.
  Preserve changes outside the requested scope. Check the current owner,
  invariants, exceptions and later decisions before following a nearby example.
  Carry approved constraints through manual and automated handoffs.
- Reassess acceptance and scope against the actual diff. Preserve existing
  behavior outside the requested change. During implementation, fix regressions
  and unmet requirements. Record inherited issues separately, escalating
  blockers. Review alone grants no repair authority.
- If the scope or risk changes at any step, including during implementation,
  consult the project decision rules linked from the current step in
  `docs/workflows/change-delivery.md` before proceeding. Ask the decision owner
  if the rules do not cover the proposed action.
- Before reporting completion, run the checks required by the project verification
  workflow. Report the command, checked revision or diff, and result.
- Unless restricted by the user or project, implementation includes a task
  branch, commits, push and a Draft PR/MR. Commit the first self-contained
  result as soon as it passes mandatory commit checks. Push and open the Draft
  as soon as push checks pass, without waiting for unrelated work or review.
  Push each subsequent meaningful commit unless project cadence differs.
  Follow the delivery workflow for blockers. Before stopping, reconcile local
  work, remote SHA and review status. Record any remaining work and next action.
  Merge, deployment and release require their own authority.
- Push only if the project's pre-push hook passes on the outgoing change. If a
  required check fails or cannot run, block only the affected action and its
  dependents. Diagnose and fix the cause within your authority, keep hooks
  enabled and retry. Continue independent work. Escalate only what requires
  additional authority or an owner decision.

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
