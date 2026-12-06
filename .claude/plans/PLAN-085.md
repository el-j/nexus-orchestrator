---
id: PLAN-085
title: 'Green CI and a full code-quality audit'
status: completed
createdAt: 2026-12-06
tasks: [TASK-674, TASK-675, TASK-676, TASK-677, TASK-678, TASK-679, TASK-680, TASK-681, TASK-682]
---

# PLAN-085 — Green CI and a full code-quality audit

develop has been red since e059baf: Go lint, the 100% Go coverage gate and two bundle budgets fail. This plan restores green CI without lowering a gate, then audits the project for unused, unsafe or over-complex code.

| Task     | Title                                                            | Role         | Status |
| -------- | ---------------------------------------------------------------- | ------------ | ------ |
| TASK-674 | Fix Go lint findings blocking Publish                            | backend      | done   |
| TASK-675 | Correct the task system state                                    | tooling      | done   |
| TASK-676 | Go coverage to 100 percent: core services                        | tester       | done   |
| TASK-677 | Go coverage to 100 percent: inbound adapters                     | tester       | done   |
| TASK-678 | Go coverage to 100 percent: outbound adapters, bootstrap and cmd | tester       | done   |
| TASK-679 | Shrink the frontend and docs bundles under their budgets         | frontend     | done   |
| TASK-680 | Quality audit report and correctness findings                    | architecture | done   |
| TASK-681 | Reduce complexity and duplication found by the audit             | coder        | done   |
| TASK-682 | Verify the full CI matrix before pushing                         | tester       | done   |
