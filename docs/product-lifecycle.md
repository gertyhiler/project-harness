# Product lifecycle

[Interactive guide](https://gertyhiler.github.io/en/writing/agent-context/) · [Русский](product-lifecycle.ru.md) · [20 principles of Project Harness](principles.md)

This example follows a table export. The first three steps establish the expected outcome. The team owns intake, analytics and priorities. PH describes practices and available skills. Each project defines applicable checks, roles and permissions.

```mermaid
flowchart TD
    S1["01 · Request"]
    S2["02 · Discovery and triage"]
    S3["03 · Specification and plan"]
    S4["04 · Context and setup"]
    S5["05 · Test design"]
    S6["06 · Implementation and first draft"]
    S7["07 · Local verification"]
    S7 -. "Test issue" .-> S5
    S7 -. "Defect" .-> S6
    S8["08 · Review preparation"]
    S9["09 · Independent review"]
    S9 -. "In-scope fixes" .-> S6
    S10["10 · Full CI checks"]
    S10 -. "CI failure" .-> S6
    S11["11 · Staging and acceptance"]
    S11 -. "New requirements" .-> S3
    S11 -. "Rejected" .-> S6
    S12["12 · Release decision"]
    S12 -. "Fix" .-> S6
    S12 -. "Recheck" .-> S10
    S12 -. "Owner decision" .-> S11
    S13["13 · Merge, deploy and verify"]
    S14["14 · Observation and feedback"]
    S14 -. "New request" .-> S1
    S1 --> S2 --> S3 --> S4 --> S5 --> S6 --> S7 --> S8
    S8 --> S9 & S10
    S9 & S10 --> S11 --> S12
    S12 -->|GO| S13 --> S14
```

<a id="step-01"></a>

### 01 · Request

“I want to download the table.” I keep the original wording and ask who opens the file and why. The team chooses how to collect requests.

Feedback channel

[Next → 02](#step-02)

<a id="step-02"></a>

### 02 · Discovery and triage

Someone copies rows from several pages by hand. We estimate how often this happens and what a mistake costs. The owner decides whether to proceed.

If the owner has already agreed to the export, we use that decision. Before posting our findings, we check the tracker rules. If the export could expose someone else’s rows, we consult the access policy and find out who can authorise the change before writing code.

We identify who accepts the result and which changes they need to see. We check the current access decision, its exceptions and any later revisions. If the team ruled out filtering on the client, approval to export leaves that restriction in force.

`triage` · `research` · `grill-me` · `investigate`

[Next → 03](#step-03)

<a id="step-03"></a>

### 03 · Specification and plan

Agree on the acceptance criterion. Export all permitted rows matching the filter across pages. Defer custom columns. Split the work into a query, file generation and a button.

`grill-with-docs` · `to-spec` · `to-tickets` · `lplan`

[Next → 04](#step-04)

<a id="step-04"></a>

### 04 · Context and setup

The agent reads the access rules and runbook, checks the base revision and prepares a separate worktree. It reproduces the table’s behaviour before editing.

`AGENTS.md` · `make worktree-setup` · `make doctor`

[Next → 05](#step-05)

<a id="step-05"></a>

### 05 · Test design

Set up 24 matching rows with a page size of 20. Add one hidden by permissions and one excluded by the filter. Assert the exported IDs and cover an empty result separately.

`design-tests` · `TESTING.md` · `tdd`

[Next → 06](#step-06)

<a id="step-06"></a>

### 06 · Implementation and first draft

Before coding, the agent finds a comparable export in another module and checks it against current architectural decisions. The export reuses the table’s permission checks and filters. Pagination stays in the UI. Tests and user instructions change with the code.

Once the export contract is agreed, run the mandatory commit checks and commit it immediately. Implementation of the export can follow. Push as soon as the required push checks pass. Open a draft PR or MR with the task, SHA and remaining work. Push each subsequent meaningful commit unless project rules specify another cadence. If a hook rejects the push, continue independent work such as writing export tests. Fix the cause within your authority and retry with hooks enabled. Ask the owner if additional permissions are needed.

`implement` · `organize-code` · `ARCHITECTURE.md`

[Next → 07](#step-07)

<a id="step-07"></a>

### 07 · Local verification

Run the query test and download the file through the UI. Compare all 24 IDs. If a check fails, repeat it on the base revision and record the difference.

`verify-changes` · `make check` · `make test`

[↶ Test issue · 05](#step-05) · [↶ Defect · 06](#step-06) · [Next → 08](#step-08)

<a id="step-08"></a>

### 08 · Review preparation

Check working files, index, remote SHA and the open PR or MR. Update scope and results. If work remains local, record the reason, branch and next action in the tracker and handoff.

`commit` · `pre-commit` · `commit-msg` · `pre-push`

[Next → 09](#step-09)

<a id="step-09"></a>

### 09 · Independent review

Reviewers inspect the same revision independently without editing it. They check the specification, standards and implementation. Can a direct request expose another user’s rows? Combine confirmed findings and risks into one verdict.

We compare each finding with the base and the agreed scope. The implementer fixes lost filters and missed requirements. An existing sorting issue goes in the review record. If it blocks delivery, we ask the owner. Across restarts and release checks we allow at most two full rounds for this task, then verify fixes directly. Missing mandatory review still blocks release.

`review` · `review-tests` · `review_direction`

[↶ In-scope fixes · 06](#step-06) · [Next → 10](#step-10)

<a id="step-10"></a>

### 10 · Full CI checks

Alongside review, CI runs formatting checks, lint, type checks, validators and required test suites, then builds the artifact. Record the run link and build revision.

`make verify` · `make build`

[↶ CI failure · 06](#step-06) · [Next → 11](#step-11)

<a id="step-11"></a>

### 11 · Staging and acceptance

On staging, a user with limited access downloads the file from page two. Show the result to the owner. A significant behaviour change, uncertain compatibility or difficult rollback requires their decision.

We revisit acceptance against the diff. For a new error message we show the full screen with representative data at the affected widths and record the decision against the revision. A demonstration can run on an authorised staging environment while technical checks continue. Screenshots alone leave acceptance open.

`deliver-to` · `review-compatibility`

[↶ New requirements · 03](#step-03) · [↶ Rejected · 06](#step-06) · [Next → 12](#step-12)

<a id="step-12"></a>

### 12 · Release decision

Compare the source and target SHAs, merge method and resulting tree ID. Check that CI, review and acceptance still apply to what will ship. On NO-GO, pause release. Resolve the blocker within scope or escalate it to the owner.

`check-release`

[↶ Fix · 06](#step-06) · [↶ Recheck · 10](#step-10) · [↶ Owner decision · 11](#step-11) · [GO → 13](#step-13)

<a id="step-13"></a>

### 13 · Merge, deploy and verify

After GO, act within the agreed permissions. Record the merged SHA and the revision actually deployed. Repeat the download with safe data in production. Close the task against its acceptance criteria.

`Git` · `CI/CD` · `docs/workflows/`

[Next → 14](#step-14)

<a id="step-14"></a>

### 14 · Observation and feedback

Watch errors and generation time for large files. If a download times out, record the conditions and open a new request. Run an architecture audit only when explicitly requested.

`investigate` · `debug` · `architecture-audit`

[↶ New request · 01](#step-01)

## Supporting practices

[Instructions](../base/root-agents.md), [skills](../skills.md), [commands](../base/makefile.md), [quality gates](../base/quality-gates.md) and [delivery](../base/change-delivery.md) underpin this cycle. Check the installed `review` skill and project rules for the repeat review procedure. When the candidate changes, repeat affected checks and renew acceptance where needed.
