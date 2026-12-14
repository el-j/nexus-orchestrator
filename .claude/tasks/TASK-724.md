---
id: TASK-724
title: 'An unpinned coder task must follow the routing preview'
role: backend
planId: PLAN-089
phase: 1
status: todo
dependencies: []
createdAt: 2026-12-14T00:00:00Z
---

## Context

Part of PLAN-089: the operator must be able to choose which provider does the work, per agent session, and unpinned routing must be predictable.

## Scope

- Reproduce: `nexus-cli routing --project <p> --role coder` lists vscode-copilot-claude-sonnet-5.5 first and the project policy has ladder coder=vscode-copilot-claude-sonnet-5.5/\*, yet a task submitted with `nexus-submit --agentic --role coder` and no --provider ran on LM Studio (qwen/qwen3.8-27b). Lead from the first attempt: `resolveProviderWithFallback` (internal/core/services/provider_selection.go) drops every provider that fails `aliveFor` (a live Ping), while `PreviewRouting` may report cached `ready` state; a vscode-copilot bridge provider that does not answer a Ping in time would then leave LM Studio as the only live provider. A unit test with fakes that always answer Ping cannot show this: make the fake fail Ping or answer slowly. Find why the run and the preview disagree (provider chain in resolveProviderWithFallback, agentic path, liveness check of the vscode-copilot bridge providers), write a failing test, fix it so the preview and the run use the same order, and show the chosen provider and the reason in the task log.

## Acceptance criteria

- [ ] A test shows that the first provider of the preview is the first provider tried; the task log names the provider and why it was chosen.

## Rules

- Write the failing test first; one small change per commit; files at most 400 lines (tests 600).
- Do not widen an interface without the surface matrix, API reference and changelog.
- Never lower a gate; ask the owner instead.
