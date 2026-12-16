---
id: PLAN-088
title: 'Reach Nexus by a name: nexus.localhost and <vm>.orb.local'
status: active
createdAt: 2026-12-14
tasks: [TASK-720, TASK-721, TASK-722, TASK-723]
---

## Goal

A standalone daemon answers at http://nexus.localhost:63987. A daemon inside an OrbStack VM answers at http://<vm>.orb.local:63987 once the owner opts in with a token and an allowed name. The Host and Origin checks stay; nothing is opened by default beyond `*.localhost`, which always resolves to this machine.
