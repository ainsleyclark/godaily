# Autopilot: nightly self-healing, one problem at a time

Every weeknight, a Claude Code scheduled task runs the `autopilot` skill
(`.claude/skills/autopilot/SKILL.md`) against this repository. It:

1. **Watches production**: Vercel logs, the health check and tonight's draft
   before the 08:00 send. If something is broken, it opens a `bug` issue and
   messages Ainsley straight away.
2. **Fixes one problem at a time**: it takes the top issue from an ordered
   backlog, fixes it (as a draft PR) or asks one question, and waits for
   Ainsley to merge or answer.
3. **Checks the fix in production** on the next run, then moves straight on to
   the next backlog item. Longer checks ("no failures for a week") carry on
   quietly in the background.
4. **Reports** on Slack only when Ainsley has to act or something broke, plus
   a short Friday summary.

GitHub is the source of truth, in two places:

| Where | What |
|---|---|
| [`autopilot/state`](https://github.com/ainsleyclark/godaily/tree/autopilot/state) branch | `state.json` (focus, backlog, checks and flags) and `log.md` (one entry per run). Never merged; Vercel deploys are off for it. |
| **Autopilot journal** issue ([#333](https://github.com/ainsleyclark/godaily/issues/333)) | Readable dashboard, regenerated from `state.json` every run: Your move, Working on, Background checks, Backlog, Done. Comment there to steer ("focus #347", "drop #351", "pause"). |

Ainsley always merges.

## The one-at-a-time rule (Dec 2026)

The first week of the autopilot (26 Nov to 2 Dec) opened 7 PRs, 3 issues, 5
questions and 13 checks, and posted about 27 comments. Two umbrella issues
(#317, #319) each held 4 to 6 unrelated problems, and messages used internal
check ids (L3, L7). It was hard to follow. So, from 3 Dec:

- **One focus issue.** At most one open autopilot PR and one open question,
  never both. Everything else waits in the backlog (label `backlog`), and the
  autopilot doesn't comment there.
- **One issue = one problem.** #317 and #319 were split into one issue each.
- **The focus is done after its first production check**, usually the next
  morning. Longer windows become quiet background checks, so the pace is about
  one issue every one or two days, limited by merges.
- **No internal ids** in anything Ainsley reads. Every autopilot comment starts
  with `**Autopilot:**`, because runs post as Ainsley's GitHub account.
- **Slack only when he has to act or something broke**, plus Fridays. At most
  6 lines.
- The Project board and most labels were dropped. Labels in use: `autopilot`,
  `backlog`, `bug`.
- The weekly improvement review only runs when the backlog is empty.

## Why it's built this way

Each choice comes from published experience of running agents unattended:

| Choice | Why |
|---|---|
| State in a JSON checklist the agent may only tick (`open_loops`), plus a run log | Anthropic, [*Effective harnesses for long-running agents*](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents): a progress log and a JSON feature list let a fresh session pick up the work. The model is less likely to rewrite JSON than Markdown. |
| A fix is never verified in the run that wrote it | Anthropic, [*Harness design for long-running apps*](https://www.anthropic.com/engineering/harness-design-long-running-apps): agents "confidently praise" their own work, and separating generator from evaluator helps. A fresh session is the cheapest separation. |
| Every PR states how it will be verified **before** merge | The same post's "sprint contracts": agree what "done" looks like before writing code. |
| A fixed checklist and priority list, not an AI "manager" | Anthropic, [*Project Vend phase 2*](https://www.anthropic.com/research/project-vend-2): "bureaucracy matters". A same-model supervisor shared the worker's blind spots. |
| Deterministic checks first, and never weaken tests | Spotify Honk ([part 3](https://engineering.atspotify.com/2025/12/feedback-loops-background-coding-agents-part-3)) saw agents delete failing tests to pass CI. Anthropic's [reward-hacking research](https://www.anthropic.com/research/emergent-misalignment-reward-hacking). |
| Pause by asking one question on the focus issue, and wait | Runs can't wait for a reply, and one open question at a time keeps the answer easy. Agent-initiated stops are a real form of oversight ([*Measuring agent autonomy*](https://www.anthropic.com/research/measuring-agent-autonomy)). |
| Human merges, CI gates | Stripe [Minions](https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents-part-2): agent-written, human-reviewed PRs. |
| Offline evals before live A/B tests | About 300 subscribers and about 23 LinkedIn impressions a post can only detect huge effects. Offline evals of the AI copy have as much data as we want. |

## Decisions (Nov 2026)

- **One scheduled task, one run per weeknight.** Each run checks production,
  runs due checks, then moves the single focus issue forward.
- **Ainsley always merges.** No auto-merge.
  - **Revisit around late Dec 2026**: consider auto-merging tiny bug fixes
    once there's a month of track record (PRs merged unchanged, verification
    pass rate, steers that were worth asking). It would need branch protection
    with required checks on `main` first.
- **Always ask first** for changes to voice or tone (any prompt change),
  adding or removing sources, and anything that adds cost. Also schema changes,
  ambiguous fixes, and second failed verifications.
- **Fix the numbers first.** #317 (bot clicks, wrong summary rates,
  `posted_at`, 0 impressions) is the top bug. Until it's verified, the
  autopilot must not judge ideas on engagement numbers (`metrics_trusted:
  false` in `state.json`).
- **Goal is a scorecard of four**: confirmed subscribers, real reader clicks,
  social reach and content quality. Each experiment picks one primary metric.
  The other three are guardrails it must not hurt.
- **Slack**: a message in #ainsley-automations (plus a phone push) only when
  Ainsley has to act or something broke, plus a Friday summary.

## Guardrails

- **Prompt**: the hard rules in the skill (never merge, deploy, send, post,
  touch secrets, weaken tests, or self-verify).
- **Structural**: `.claude/settings.json` puts GitHub merge and direct file
  writes, pushes to `main`, force pushes, and Vercel and Buffer write tools
  behind `ask` rules. In an unattended run, that stalls the action instead of
  doing it. In your own sessions, you just get a prompt. `GODAILY_API_KEY`
  is empty in cloud sessions, so the state-changing API can't be called.
- **Not yet structural**: `main` has no branch protection
  (`.github/settings.yml`), and runs act as Ainsley's GitHub identity. Turning
  on required checks plus `enforce_admins: true` would make "never push to
  `main`" a hard rule.
- **WIP limit**: one focus issue, with at most one open PR or one open question.

## Phase 2: experiments infrastructure (after #317 is verified)

When the metrics can be trusted, the autopilot adds an issue to the backlog
proposing this. It's a schema change, so it asks first.

- **Definitions** in `pkg/data/experiments.yaml`, embedded like
  `conferences.yaml` and validated in `pkg/data/data_test.go`: `slug`,
  `hypothesis`, `surface` (featured | recap | subject | intro | …),
  `variants`, `assignment: alternate-days`, `primary_metric`,
  `guardrail_metrics`, `start`, `min_days`, `decision_rule`, `issue`. Claude
  proposes experiments by PR, and **merging the PR is the approval**.
- **Assignment** is deterministic by date (alternating days), so every reader
  sees both variants. This gives more signal than splitting about 300
  subscribers.
- **Stamps**: a goose migration adds nullable `experiment_slug` and `variant`
  to `social_posts` and `issues`. The build and draft code writes them.
- **Results**: a read-only MCP tool `experiment_results(slug)`
  (`pkg/mcpserver`) plus an API route and a dashboard view: per-variant
  primary and guardrail metrics, n, and days.
- The autopilot never needs a write key: it defines experiments by PR and
  reads results through the MCP.

This supersedes Phases 3–5 of
[`engagement-growth-loop.md`](engagement-growth-loop.md). Its data model
(`experiments`, `insights`, `prompt_versions`) is replaced by the YAML, the
stamps, GitHub issues and git history.

## Setup

1. Merge the PR that adds the skill.
2. Create the scheduled task (Mon–Fri, about 04:17 UTC, fresh session each run,
   prompt "Run the autopilot skill."). Connectors: GoDaily, Slack and Vercel.
3. Optional: add a GitHub **Issue comment** trigger to the same task in the web
   UI, so an answer on the focus issue starts a run straight away instead of
   waiting for the night.
4. Run it once with **Run now** and check the journal issue: it should show
   one focus, the backlog in order, and no internal ids.

## Files

| Path | What |
|---|---|
| `.claude/skills/autopilot/SKILL.md` | The procedure |
| `.claude/skills/autopilot/verify.md` | Proving fixes in production: cron table, tools, IDs |
| `.claude/skills/autopilot/evals/social_copy.py` | Deterministic copy checks (stdlib Python) |
| `.claude/skills/autopilot/evals/rubric.md` | LLM-judge rubric for grounding and repeated stories |
| `.github/pull_request_template.md` | Includes the required `## Verification` block |
| `.github/ISSUE_TEMPLATE/experiment.yml` | Pre-registered experiments |
| `state.json`, `log.md` on `autopilot/state` | Autopilot state and run log |
