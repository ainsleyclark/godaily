# Autopilot log

One entry per run, newest at the bottom. Written by the nightly autopilot
(`.claude/skills/autopilot/SKILL.md` on `main`). Append only: never edit or
delete an earlier entry.

### Run 2026-11-26
Chose: This was the first run, so I created the journal. Production was healthy, no loops were due (L1 is due 27 Nov) and there were no steers, so I went to bugs. #317 ranks first, and part 2 (summary rates) was the one piece that was small and had a single correct answer.
Did:
- Production checks: Vercel had 0 runtime errors in the last 24h and 1201 info-level logs. `/api/healthz` returned ok. Issue 144 (26 Nov) sent at 08:00:35. There's no draft because this run started at 13:37 UTC, after the send.
- Created the journal issue (#333).
- Opened draft PR #334, `fix: Compute headline open and click rates per delivery (#317 part 2)`. A failing test came first. `go test ./...` passes and golangci-lint v2.15.0 reports 0 issues. Added loop L4.
- Added evidence to #319: 3 of the 4 Mastodon titles in issue 144 are cut mid-word, and a job-seeking post (item 29210) was tagged `discussion`. https://github.com/ainsleyclark/godaily/issues/319#issuecomment-7193757380
- CI on `main` (#332) is all green. There are no open Dependabot PRs.
Deferred:
- #319 truncation and job filtering: both need a product call, so no PR yet.
- #317 parts 1, 3 and 4: bot clicks need a judgement on how to filter them; `posted_at` and impressions are larger changes. I'll pick one up on a later night.
- Improvement review: skipped because metrics are still untrusted and the run budget was spent on the bug. `last_improve_review` stays null, so it can run on a later night.
- Skill nit for later: the preinstalled golangci-lint (v2.5.0, built with go1.25) can't load the config. I installed v2.15.0 with `go install`. sqlc also isn't preinstalled (I installed v1.31.1).
Next due: L1 2026-11-27, L2 2026-11-30, L4 2026-11-30 (if #334 is merged), L3 2026-12-02

### Migration 2026-11-26
State moved from the JSON block in issue #333 to `state.json` on this branch, at Ainsley's request. #333 stays as the readable view and is rewritten from `state.json` each run. Loops L1–L4 were copied unchanged.

### Run 2026-11-27
Chose: Production was broken: today's collect failed, so no issue was drafted. That came first: I alerted Ainsley, opened a bug and drafted a small fix. Then the due loops: L1 was due, and L4 could be checked because #334 merged and deployed on 26 Nov. The improvement review was skipped to keep the run short on an incident night.
Did:
- Urgent: the 01:00 `/api/digest/collect/` returned 500 (`checking existing items: ... turso.io/v2/pipeline: EOF`). The 02:00 build logged "No items found for build window, skipping". No draft and no social drafts for 27 Nov. Ainsley got a push notification at ~04:25 UTC. Bug: https://github.com/ainsleyclark/godaily/issues/336
- Vercel labels that 500 as `info`: `get_runtime_errors` showed 0 and `group_by: level` showed 1238 info. So "0 errors" doesn't mean healthy, even after webkit v0.14.3.
- Opened draft PR https://github.com/ainsleyclark/godaily/pull/337, which retries the existing-items read once on `io.EOF`. The tests failed first. `go test ./...` passes and golangci-lint v2.15.0 reports 0 issues. Added loop L5.
- L4 failed as written: open rate 0.4756 vs 0.4548 (diff 0.021), click rate 0.1414 vs 0.1404. The main fix worked (the open rate was 0.040 before). The gap comes from the summary windowing by event time. https://github.com/ainsleyclark/godaily/pull/334#issuecomment-7209785184. Asked a steer on #317 (L6): https://github.com/ainsleyclark/godaily/issues/317#issuecomment-7209785924
- L1: can't tell, because no posts were drafted on 27 Nov. Moved to 30 Nov (attempt 1). https://github.com/ainsleyclark/godaily/pull/330#issuecomment-7209789819
- CI on `main` is green (PR and Migrate workflows for fcbb83b). No Dependabot PRs. healthz ok.
Deferred:
- Improvement review: incident night. `last_improve_review` stays null.
- #319 and #317 parts 1, 3 and 4: no time left after the incident. The #317 numbers wait on the L6 steer.
- Alerting when a cron returns 500: needs a product call (Slack alert? a CI-style check?). I'll raise it after L5 passes.
- Skill nit: verify.md says ERROR records are labelled as errors from webkit v0.14.3 on. Tonight shows that's still wrong at the Vercel level. Grep for `"level":"ERROR"` or `Collect failed` instead.
Next due: L1 2026-11-30, L2 2026-11-30, L5 2026-11-30 (if #337 is merged), L6 steer (waiting), L3 2026-12-02

### Run 2026-11-30
Chose: Production was healthy, so I worked on the due loops (L1, L2, L5) first. There were no steer replies. #317 is blocked on the L6 steer, so I fixed the one part of #319 with a single obvious answer (Medium tracking URLs), and asked for steers on the rest. I skipped the improvement review again (see Deferred).
Did:
- Production: 0 runtime errors in 24h (98 info lines). healthz ok. The 01:00 collect and 02:00 build both ran. Draft 146 (30 Nov) has a subject, an intro and 24 items, with no duplicates and no job ads. All 3 Mastodon titles are cut at 80 characters, and 2 Mastodon items are off-topic (game and emulator posts): #319, not urgent. Issue 145 (27 Nov) was sent at 08:00 after a manual re-run.
- L1 passed: posts 632–634 (drafted 27 Nov 07:17, after the deploy) all end with the featured Subscribe line. The eval shows 0 truncated and 0 over the limit. My 27 Nov "can't tell" was wrong: posts were drafted that day. https://github.com/ainsleyclark/godaily/pull/330#issuecomment-7268741268
- L2: can't tell yet. The recap publishes at 14:00, and `social_post_metrics` only lists published posts. Moved to 1 Dec.
- #341 (Ainsley's idle-timeout fix for #336) is merged. There have been 0 `EOF` log lines since its deploy, against 129 in the 4 days before. Added loop L7 (final check 4 Dec). Asked a steer on the fate of #337 (L9): https://github.com/ainsleyclark/godaily/issues/336#issuecomment-7268741560
- Opened draft PR https://github.com/ainsleyclark/godaily/pull/342: strip Medium's `?source=rss------golang-5` from item URLs (#319, tracking-URL part). The test failed first. `go test ./...` passes and golangci-lint v2.15.0 reports 0 issues. Added loop L8.
- Asked a steer on #319 Mastodon title truncation (L10): https://github.com/ainsleyclark/godaily/issues/319#issuecomment-7268741854
- CI on `main` is green (PR and Migrate for 9800b3d; nightly backups succeed). No Dependabot PRs. There are 2 open autopilot PRs (#337, #342).
Deferred:
- Improvement review: metrics are still untrusted, and Ainsley already has 3 open steers (L6, L9, L10). Adding up to 3 idea issues now would bury them. I'll run it on the first night with spare budget after the L6 reply, or by Fri 4 Dec at the latest.
- #319 off-topic Mastodon posts: a source-filtering call, which I'll raise after L10. #317 parts 1, 3 and 4 wait on L6.
- Skill nit: `social_post_metrics` doesn't return unpublished drafts. So social copy drafted at 02:00 can only be checked after its publish cron (featured 10:00, rotation 14:00), not in the 04:17 run. verify.md implies otherwise.
Next due: L2, L6, L9, L10 2026-12-01; L3, L8 2026-12-02 (L8 if #342 is merged); L5, L7 2026-12-04

### Run 2026-12-01
Chose: Production was healthy, so I went to the due loops (L2, L8), then Ainsley's reply on #336, which answered L9. There's no bug PR tonight: #317 waits on L6 and #319's truncation on L10, and the other #319 parts (golang-nuts mailjet links, same story twice in one issue) need a judgement call. I deferred the improvement review again so the steers stay on top.
Did:
- Production: 0 runtime errors in 24h (1096 info lines), and no `"level":"ERROR"` lines in 24h. healthz ok. The 01:00 collect and 02:00 build both ran. Draft 147 (1 Dec) has a subject, an intro and 26 items, with no duplicates or job ads. Two titles are cut (items 30003 and 29858, see #319): not urgent.
- L2 passed: recap posts 641–643 are whole, end with the recap Subscribe line, are within limits, and have no jobs items. https://github.com/ainsleyclark/godaily/pull/330#issuecomment-7300629731 (#330 is labelled `verified`.)
- L8 passed: all 10 Medium items from the 1 Dec collect (29977–29986) have clean URLs, and all 10 before the deploy have `?source=`. https://github.com/ainsleyclark/godaily/pull/342#issuecomment-7300630448 (#342 is now `verified`, no longer `verify-pending`.)
- L9 answered: Ainsley wants a retry mechanism for build, collect and the key workflows (30 Nov 16:09). Opened #344 with a follow-up steer on the approach (L11): https://github.com/ainsleyclark/godaily/issues/344. Removed `needs-steer` from #336. https://github.com/ainsleyclark/godaily/issues/336#issuecomment-7300638928
- #319 evidence: item 30003's title is cut at the first `.` of "v0.51.1", which matters for L10's option 2. https://github.com/ainsleyclark/godaily/issues/319#issuecomment-7300639448
- L7 early check: still 0 `EOF` log lines since #341 deployed.
- CI on `main`: `lint` failed on 8c9f6fe (#342's merge). It's a flake: `proxy.golang.org` returned a stream INTERNAL_ERROR while downloading fogleman/gg, and every other job passed. I didn't re-run it. Dependabot PR #343 (go-minor-patch group, 3 updates) is open and its checks are green. I haven't merged it.
Deferred:
- Improvement review: 3 steers are open (L6, L10, L11). I'll run it on Fri 4 Dec, as committed last run.
- #319 golang-nuts mailjet `msgid` links and same-story-twice dedupe: whether mailjet msgid permalinks are actually broken, and which copy to keep, are judgement calls. I'll raise them after L10 is answered.
Next due: L3 2026-12-02; L5, L6, L7, L10, L11 2026-12-04

### Run 2026-12-02
Chose: Production was healthy, so I went to the due loop (L3), then the two steers Ainsley answered on 1 Dec (L10 on #319, L11 on #344). Answered steers rank above open bugs, so both PRs tonight went to them. The draft check turned up a new bug (the intro cites articles that aren't in the issue), which I logged with a fix plan for the next run.
Did:
- Production: 0 runtime errors in 24h (1113 info lines), and no `"level":"ERROR"` lines. healthz ok. The 01:00 collect and 02:00 build both ran. Draft 148 (2 Dec) has a subject, an intro and 31 items, with no duplicates.
- New bug #347: the intro describes items that aren't in the issue. Draft 148's intro cites item 30100 (macOS plist parser, `in_digest: false`), and sent issue 147 cited item 29945 (Pomerium outage, `in_digest: false`). The cause is that `build.go` calls the AI with all 75 window items before `SelectForDigest` caps them to 31. Not urgent: the send can't be stopped from here, and the issue is otherwise fine. https://github.com/ainsleyclark/godaily/issues/347
- L10 answered (option 1, truncate in the email only): draft PR https://github.com/ainsleyclark/godaily/pull/345. Mastodon titles store the full toot; the email cuts them at a word boundary with an ellipsis. Tests failed first. Added loop L12.
- L11 answered (option 2, in-process retry): draft PR https://github.com/ainsleyclark/godaily/pull/346. Collect and build retry up to 3 times within a 180s budget; send isn't retried. Tests failed first. Added loop L13. #337 is probably superseded (Ainsley's call).
- Both PRs: `go test ./...` passes and golangci-lint v2.15.0 reports 0 issues.
- L3: can't tell yet, because the community post publishes at 14:00. Moved to 3 Dec (attempt 1). https://github.com/ainsleyclark/godaily/pull/331#issuecomment-7334898470
- #319 evidence: 2 job posts in draft 148's `discussion` section (30095 "Who's Hiring", 30094 "Looking for study buddy"). https://github.com/ainsleyclark/godaily/issues/319#issuecomment-7334898235
- L7 early check: still 0 `EOF` log lines since #341 deployed.
- CI on `main` (8c9f6fe): unchanged since last run, `lint` failed on a proxy.golang.org flake and every other job passed. Dependabot #343 is still open and green. I haven't merged it.
Deferred:
- #347 fix: the PR budget is spent. I'll open it on 3 Dec.
- Improvement review: two PRs and a new bug tonight. It stays committed for Fri 4 Dec.
- #319 job posts in editorial sections: a steer after #345 is verified, so only one #319 question is open at a time.
Next due: L3 2026-12-03; L5, L6, L7, L12, L13 2026-12-04 (L12 and L13 if merged)

### Simplification 2026-12-02 (manual session with Ainsley)
Ainsley found the autopilot too hard to follow (about 11 open threads, internal ids like L3 in messages, two umbrella issues mixing problems). Agreed changes, which take effect once the skill PR is merged:
- One focus issue at a time, at most one open PR or one open question. Everything else waits in `backlog` (ordered in `state.json`, label `backlog`).
- The focus finishes after its first production check; longer windows become quiet background checks.
- No internal ids in anything Ainsley reads; every comment starts with `**Autopilot:**`.
- Slack only when Ainsley has to act or something broke, plus Fridays, at most 6 lines.
- No Project board, no nightly journal comments, labels reduced to `autopilot`, `backlog`, `bug`.
Clean-up done today:
- #319 split into #348 (Mastodon titles, fixed by #345, background check L12), #349, #354, #355, #356, #357, #358. Closed.
- #317 split into #350 (the open rate question, was L6), #351, #352, #353. Closed.
- #336 closed (fixed by #341; retry continues on #344; info-level logging is #359). #337 closed as superseded by #346 (L5 dropped).
- Focus: #344, stage `merge` (PR #346). Background checks: L3 (#331), L7 (#341), L12 (#345). Backlog starts with #347.

### Run 2026-12-03
Focus: #344 Retry collect and build after failures, stage merge (no change: PR #346 still a draft waiting for Ainsley's merge)
Did:
- Production: 0 runtime errors in 24h (928 info lines). healthz ok. 01:00 collect and 02:00 build both ran on dpl_BTmCRyg1 (6f94e79). Draft 149 (3 Dec) has a subject, an intro and 29 items. The intro only names stories that are in the issue (Laravel Go/Rust, Arkoren, Go 1.27.5 pre-announcement, TinyGo 0.45, exportdata proposal). Issue 148 sent 2 Dec 08:00.
- #331 community post check passed on the skip branch: no community post on Wed 2 Dec ("No drafts to publish"), because the only meetups were 1 day out. https://github.com/ainsleyclark/godaily/pull/331#issuecomment-7367508036
- #341 background check: still 0 `EOF` log lines since deploy. Final check Fri 4 Dec.
- No Slack message: nothing broke, nothing failed, and Ainsley was already told about #346 on 2 Dec.
Noticed:
- #357 (same story twice): TinyGo 0.45 appears twice in draft 149, as Mastodon item 30286 and Bluesky item 30191 (plus Reddit 30096 in issue 148 the day before).
- #358 (mailjet links): draft 149 item 30290 (Go 1.27.5 security pre-announcement) links to a `msgid/...%40mailjet.com` URL.
- #348/#345: Mastodon item 30286's stored title is the full toot including split URL text ("https:// tinygo.org/...") and "# tinygo" hashtag fragments. Expected under #345 (whole toot stored), but the email's 80-char cut will show "https:// tinygo.org/blog/..." mid-title. Check on 4 Dec; possibly a new problem (toot text not cleaned of links and hashtags).
- Draft 149 has a golangbridge question about migrating a SQL Server database (30257), off-topic for Go. Similar to #356 but a different source; not filed.
- A second production deployment of 6f94e79 (dpl_CJRV1GTk) was created at 02:00:57 UTC 3 Dec, during the build. Same commit, so harmless.
- CI on `main` (6f94e79): all jobs green. Dependabot #343 still open, not merged.
Prep (#347, intro names a missing article):
- In `pkg/services/digest/build.go`, `synthesiseDigestMeta` (line ~51) receives `sections` from all window items (46 on 3 Dec), while `news.SelectForDigest` (line ~86) runs after and caps to 29. Fix: compute `selected` first and pass `groupIntoSections(selected)` to `synthesiseDigestMeta`. This also cuts input tokens. Test: a build with more items than the cap, asserting the AI request only contains selected items. #346 wraps Build in a retry, so branch after #346 merges to avoid conflicts.
Skill notes:
- verify.md doesn't say how to tell whether a Wednesday community skip was legitimate. The answer is in `community.go` (meetups 3-21 days out from curated `meetups.yaml`, conferences 7-42 days out); worth a line in the #331 worked example.

### Run 2026-12-04
Focus: #344 Retry collect and build after failures, stage merge (no change: PR #346 still a draft waiting for Ainsley's merge since 2 Dec)
Did:
- Production: 0 runtime errors in 24h (1061 info lines). healthz ok. 01:00 collect and 02:00 build both ran on dpl_BPjLu4fn (6f94e79). Draft 150 (4 Dec) has a subject, an intro and 32 items; the intro only names stories in the issue (Go 1.27.5 pre-announcement 30385, net/http proposal 30370, Laravel Go OpenAPI generator 30389). Issue 149 sent 3 Dec 08:00.
- #345 Mastodon titles check passed: item 30286 stores the whole 179-char toot; the email cut lands on a word boundary. #345 labelled verified, #348 closed. https://github.com/ainsleyclark/godaily/pull/345#issuecomment-7401081182
- New bug #361: Mastodon titles keep broken link and hashtag fragments (`https:// tinygo.org/...`, `# tinygo`), so 30286's email title ends on a dangling `https://…`. Added to the backlog. https://github.com/ainsleyclark/godaily/issues/361
- #341 background check: still 0 `EOF` log lines (3 Dec 04:00 to 4 Dec 04:20). Can't close it yet, because the window includes today's 08:00 send. Re-check Mon 7 Dec.
- Friday summary posted to Slack.
Noticed:
- #355 (HN job titles): draft 150 items 30347 and 30350 run the first line into the company line ("Full timeAt Tandem Health...", "Full-time/ContractWe build AgentBus...").
- #357-adjacent: the Go 1.27.5 pre-announcement leads draft 150 (Reddit 30385) after being in issue 149 the day before (golang-nuts 30290). That's a repeat across days, not within one issue, so it's not #357. Not filed.
- Draft 150 has off-topic items: 30427 (MongoDB for SQL developers), 30434 (generic debugging video), 30372 (pentest framework). Not filed.
- Production gets a redeploy of the same commit 6f94e79 almost daily (3 Dec 02:00, 3 Dec ~08:00, 4 Dec 02:01). Harmless so far; possibly a deploy hook. Not filed.
- CI on `main` (6f94e79): all green. #346 head a2f49a2: all green. Dependabot #343 still open, not merged.
Prep: #347 prep from 3 Dec still stands (pass `groupIntoSections(selected)` to `synthesiseDigestMeta`; branch after #346 merges).
Skill notes:
- verify.md's "When code is actually running" could say that production is redeployed with the same commit almost daily, so "the newest deployment" isn't the merge's deployment; match by commit SHA.

### Run 2026-12-07
Focus: #344 Retry collect and build after failures, stage merge (no change: PR #346 still a draft waiting for Ainsley since 2 Dec)
Did:
- Production: 0 runtime errors in 72h; 58 info lines in 24h. healthz ok. 7 Dec 01:00 collect and 02:00 build ran on dpl_GSxVsbMr (5ebf8bf). Draft 151 (7 Dec) has a subject, an intro and 38 items; the intro names only stories in the issue (cmd/go deprecations proposal 30550, ssh-mldsa87-p384 proposal 30686, age post-quantum post 30569, Mastodon authorized_keys note 30632, Argo advisories 30547/30548). Issue 150 sent 4 Dec 08:00:35.
- #341 background check passed: 0 `EOF` log lines from deploy to 7 Dec, every weekday 27 Nov-4 Dec sent. Labelled verified. https://github.com/ainsleyclark/godaily/pull/341#issuecomment-7471638388
- Answered Ainsley's "I thought this is being fixed in 346?" on #344 and pointed him at his open review thread on #346 (send-retry comment: keep, trim or drop). https://github.com/ainsleyclark/godaily/issues/344#issuecomment-7471639862
- New bug #363: LinkedIn self-engagement check (reactions and reshares) returns 404 for every LinkedIn post on 5-7 Dec, so his own likes/reposts aren't subtracted. Added to the backlog. https://github.com/ainsleyclark/godaily/issues/363
- No Slack: nothing broke, no check failed, not Friday, and the #346 wait was already announced.
Noticed:
- #349 (jobs in discussion): draft 151 discussion has three near-identical golangbridge "Paid task" posts by the same author (30852, 30853, 30854: "Paid task: independent Go or Rust implementation ... (€100)"). They are paid gigs in an editorial section, and also a near-duplicate case for #357.
- #355 (HN job titles): draft 151 item 30521 title ends "...Full-time | VISA..." (cut). Same source.
- #361: draft 151 Mastodon titles keep `# golang`, `# json`, `# NixOS` fragments (30754, 30632).
- Off-topic in draft 151: 30693/30699 (two identical WorkBuddy-to-OpenAI gateway repos in trending), 30740 (leetcode short), 30636 (Advent of Code in Python). Not filed.
- Main is 5ebf8bf (#343 Dependabot merged 4 Dec, #362 MCP subscriptions fix merged 4 Dec). Main checks: 12 success, 6 skipped. Production redeployed 5ebf8bf again at 03:01 7 Dec (dpl_PUp1T3qU).
- A tool call to Vercel logs returned a Cloudflare 502 once; the retry worked.
Prep: #347 prep from 3 Dec still stands (pass `groupIntoSections(selected)` to `synthesiseDigestMeta` in `pkg/services/digest/build.go`; branch after #346 merges).
Skill notes:
- The skill doesn't say what to do when a non-autopilot Claude session (footer, no `**Autopilot:**` prefix) asks Ainsley a question on the focus PR. I treated it as part of the existing "merge" wait rather than a new question, so no Slack.
