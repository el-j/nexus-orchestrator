---
id: PLAN-082
title: '4-Tier Adaptive Orchestration (Micro-Forks, Haiku Scout/Audit, Sonnet Builder, 3-Moment Opus Advisor)'
status: completed
createdAt: 2026-12-04
tasks: [TASK-666, TASK-667, TASK-668, TASK-669]
---

# PLAN-082 — 4-Tier Adaptive Orchestration

Upgrade `nexus-orchestrator` so every project automatically runs with a 4-tier cost- and quality-optimal model hierarchy:

1. **Deterministic Micro-Forks (0-LLM, ms)**: error fingerprinting, repeated-error detection, and early loop stopping.
2. **Haiku / Flash / Local Swarm**: read-only pre-flight repo scout and git diff auditor (with throwaway worktree isolation).
3. **Sonnet / Codex Workhorse**: executes implementation and applies fixes without burning frontier advisor context.
4. **3-Moment Opus Advisor**: steps in only (a) before plan lock, (b) when the same error repeats twice, and (c) for final diff sign-off before marking Auto-Mode completed.

| Task     | Title                                                              | Role         | Status |
| -------- | ------------------------------------------------------------------ | ------------ | ------ |
| TASK-666 | Deterministic micro-fork engine & advisor/scout/auditor role tiers | architecture | done   |
| TASK-667 | Haiku pre-flight scout, worktree diff audit, and 3-moment advisor  | architecture | done   |
| TASK-668 | Auto-Mode reviewing phase, UI/CLI activeRole badge, .claude/agents | coder        | done   |
| TASK-669 | 100% Go & Frontend coverage, lint, PR merge, and live rebuild      | tester       | done   |
