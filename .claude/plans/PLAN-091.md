---
id: PLAN-091
title: 'Redesign Mission Control: a live overview of the missions being worked on right now'
status: completed
createdAt: 2026-12-14
tasks: [TASK-729, TASK-730, TASK-731, TASK-732, TASK-733, TASK-734]
---

## Goal

Open Mission Control and know within five seconds: what is being worked on right now, by which provider, how far it
is, whether it is healthy, what comes next and what needs me. Today the screen is a task table with side panels; the
running work is one row among many and shows nothing of what is happening inside it.

A **mission** here is a task that is being worked on: a PROCESSING task run by Nexus, a task an agent session has
claimed, or an Auto-Mode run. Everything else on the screen exists to support reading the missions.

## What is wrong today

1. Active Work is a table of every non-final task. Running, queued, waiting and draft rows look alike; the running ones
   do not stand out and carry no progress, no step, no output.
2. Nothing says what a running task is doing: no turn counter, no latest tool call, no verification state, no live
   output, although the daemon already streams `task.chunk` events and writes `agent turn N: ...` lines to the task log.
3. "Why is it not moving?" has no answer on screen: queued behind a dependency, provider cooling down until 14:05, quota
   used up, waiting for a reset, or simply stuck.
4. The submit form takes a fifth of the screen permanently.
5. Agents, usage and providers are three equal panels at the bottom; they matter as context for the missions, not as
   content of their own.
6. Failures vanish into History; nothing pulls the eye to what needs the operator.

## Users and jobs

- **Operator watching a run** (main user): glance, then decide: leave it, open it, cancel it, re-route it.
- **Operator coming back after a while**: what finished, what failed, what is still going.
- **Operator with several projects**: the same view across projects, each mission labelled with its project.
- Secondary: a person demoing Nexus; a person debugging why work is stuck.

## Design

### Layout (desktop; one scroll column, no tabs)

```
+--------------------------------------------------------------------------------------------+
| PULSE   3 running   2 queued   1 waiting (reset 14:05)   1 needs you     tokens today 1.2M   |
|         project: [All projects v]                                  daemon ok   [+ New task]|
+--------------------------------------------------------------------------------------------+
| LIVE MISSIONS                                                              density [card|row]|
| +----------------------------------+ +----------------------------------+                  |
| | * PROCESSING   nexus-orchestrator | | * PROCESSING   va-agency          |                  |
| | Add session provider select       | | Fix invoice export                |                  |
| | Claude opus 5.5  (pinned)  12m 40s| | LM Studio qwen   (auto: only one) 2m 05s|             |
| | turn 7/40  =======-----           | | turn 2/40  =-------------         |                  |
| | > edit_file frontend/.../Card.vue | | > read_file billing/export.go     |                  |
| | verify: attempt 1 running         | | verify: not yet                   |                  |
| | | npm test -- Session...  (tail)  | | | ...                             |                  |
| | [Open] [Cancel]                   | | [Open] [Cancel]                   |                  |
| +----------------------------------+ +----------------------------------+                  |
+--------------------------------------------------------------------------------------------+
| AGENTS WORKING (external)   Copilot - claimed TASK-12 - "editing Session.vue" - 41k tokens   |
+---------------------------------------------+----------------------------------------------+
| NEXT UP (in order)                          | NEEDS YOU                                    |
| 1 Add docs page        blocked: dep TASK-9  | ! Fix lint  FAILED verify x3   [Retry][Open] |
| 2 Bump deps            waits: Claude cooling| ! Refactor  NO_PROVIDER        [Open]        |
|   until 14:05 (quota 92%)                   |                                              |
+---------------------------------------------+----------------------------------------------+
| RECENTLY FINISHED   12:58 done 4m  Claude opus  +312/-40   |  providers: Claude ok 41% | ... |
+--------------------------------------------------------------------------------------------+
```

Principles: the running missions are the largest thing on the page; everything is ordered by "what could need me
soonest"; no mission is ever shown without its provider and why; colour is status only (running violet, ok green,
waiting amber, needs-you red) and never the only signal (icon + text too).

### The mission card (the hero component)

Title (instruction, two lines, tooltip full) - project badge - status dot - elapsed timer (ticks every second, tabular
figures) - provider/model with the routing reason ("pinned", "session preference", "auto: cheapest rung", "stepped up
after failed verification") - progress (agentic turn n of max, or indeterminate bar for single-shot) - current step
(latest tool call, one line) - verification state (not yet / running attempt k of n / passed / failed) - live output
tail (last 6 lines, monospace, follows the stream, pause on hover) - actions Open (drawer), Cancel, Copy id.
**Stall hint**: no chunk, log line or heartbeat for N minutes (default 3) turns the dot amber and says "no activity for 4m".
Density toggle: card (default, up to 6) and row (compact, for 10+ missions, no tail).

### The other lanes

- **Agents working**: sessions with a claimed task or recent activity: agent, task, `currentActivity`, tokens, last
  message; link to the Agents page. Hidden when none.
- **Next up**: queued/waiting tasks in execution order with the reason each is not running (dependency, provider
  cooling until T, quota, waiting for reset at T with a countdown, queue position).
- **Needs you**: FAILED, NO_PROVIDER, TOO_LARGE and cancelled-by-limit tasks of the last 24 h, newest first, with
  Retry/Open; clears when handled. The pulse counter links here.
- **Recently finished**: one line each (time, outcome, duration, provider, tokens/lines changed); "all history" opens
  the existing history list unchanged.
- **Providers/usage rail**: compact chips (ready / cooling until / quota %), today's tokens and cost. Detail stays on
  the Providers page.
- **Other projects**: keep the "Running in other projects" behaviour: the board is daemon-wide by default; the project
  filter narrows it and counts what it hides.
- **New task**: a button (and `n`) opening the existing submit form in a drawer; the form no longer owns the bottom.

### States

Loading skeletons (cards, not a spinner); daemon down (banner with retry, last data greyed); nothing running (calm
empty state: last finished mission, next queued, [+ New task]); many missions (row density, virtualised past 30);
reduced motion (no animated bars, no tail auto-scroll animation); narrow window (single column, lanes stack).

### Accessibility

Missions are a list of articles with headings; status is text + icon; the pulse is an ARIA live region (polite) that
announces started/finished/failed missions; all actions are keyboard reachable; focus returns to the card after the
drawer closes; contrast meets WCAG AA on the dark and light themes; timers are not announced every second.

## Data needed

Already there: SSE status events and `task.chunk` (with `seq`), `GET /api/tasks`, task logs with `agent turn N:` lines
and the chosen provider and reason, `ranBy`, verification output, `waitUntil`, provider cooldown/quota in
`/api/providers`, usage ledger, AI session `currentActivity`/`lastMessage`/`tokensUsed`, Auto-Mode runs.

Missing, so built in TASK-730: one **mission snapshot** per running task, derived by the daemon and never stored:
phase, turn and max turns, verification state and attempt, route (provider, model, reason), `lastActivityAt`, the
latest step, and a bounded tail of the output (last 20 lines, in memory, dropped when the task ends). Exposed as
`GET /api/missions` (running missions) with SSE `mission.progress` so the page does not poll logs; plus MCP
`get_missions` and `nexus-cli missions`. Needs-you and next-up are computed in the frontend from `/api/tasks/all`
and `/api/providers` (no new endpoint).

## Decisions (defaults; say if you want otherwise)

1. The page is daemon-wide by default with the project filter narrowing it (as today).
2. Cards by default, row density as a toggle; no table view of running work any more (history keeps its list).
3. Cancel stays one click with the existing confirmation; Re-route/Interrupt remain in the drawer.
4. Stall threshold 3 minutes, configurable later.
5. No sound or desktop notifications in this plan (a follow-up if wanted).
6. The VS Code extension status bar shows the same count as the pulse (running / queued / needs you).

## Out of scope

Editing the model ladder, policy or provider configuration; a historical analytics page; notifications; mobile layout.

## Order and verification

TASK-729 (design prototype and review) -> TASK-730 (backend) -> TASK-731 (data layer) -> TASK-732 (cards) -> TASK-733
(page) -> TASK-734 (polish, a11y, extension parity). Each task: failing test first, 100% coverage, files <= 400 lines,
the surface matrix, API reference, UI inventory and changelog updated, Playwright coverage for the user-visible flow,
screenshots of every state attached to the PR.

## Success

With three missions running, one queued behind a cooling provider and one failure, a person who has never seen the app
names what runs, by whom, how far, what is blocked and why, and what needs them, in under ten seconds, from one screen.
