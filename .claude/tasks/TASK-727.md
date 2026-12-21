---
id: TASK-727
title: 'Mission Control shows running work from other projects'
role: frontend
planId: PLAN-089
phase: 1
status: done
dependencies: []
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-089. Mission Control scopes the header counters (Queued, Processing), Active Work and Agents to the project chosen in the sidebar. A task that runs under another project path (a git worktree, another checkout) is invisible, so the page says "0 Processing" and "No active tasks" while the daemon is busy.

## Scope

- The header counters show the daemon-wide totals. When the selected project has fewer than the total, show `N running in other projects` (a link that switches the sidebar to All Projects).
- Active Work lists a one-line row for each task running elsewhere, with its project name, provider and model, below the selected project's tasks.
- Component specs and a Playwright e2e first (two projects, one task each, project A selected: the header shows 1 Processing and the other-project row appears). 100% coverage, the TS duplicate gate and `npm run check:docs` stay green.

## Acceptance criteria

- [ ] With the sidebar on one project, a task running in another project is visible in the header counters and in Active Work.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
