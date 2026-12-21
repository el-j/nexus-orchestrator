---
layout: default
title: UI capability inventory
nav_order: 19
---

# UI capability inventory

Every function of the browser UI (`/app/`), the plain dashboard (`/ui`), the desktop app (Wails) and the VS Code extension, classified by who should own it after the agency-infrastructure split ([decision D1](2026-12-04-agency-infrastructure-transition.md)). It is the basis for the small operator UI (TASK-705), the headless image and the explicit surface exemptions (TASK-706).

Per [decision D2](2026-12-04-agency-infrastructure-transition.md) **nothing is removed in v0.16.0**. The "if the UI is ever retired" column names where each flow lives without it, so a later sunset starts from a checked replacement, not from a guess.

## Classes

| Class        | Meaning                                                                                                |
| ------------ | ------------------------------------------------------------------------------------------------------ |
| **VA**       | Agency workflow. Belongs in Virtual Agency's own surface; Nexus keeps the API behind it.               |
| **Operator** | Diagnosing and running Nexus itself (daemon, router, brain, runner). Belongs in the small operator UI. |
| **API**      | No UI needed: the CLI, MCP and REST cover it.                                                          |

## Browser UI (`/app/`)

| View or component                                                                                 | What it does                                                                                                                                                                                                   | Class    | If the UI is ever retired                                      |
| ------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | -------------------------------------------------------------- |
| `MissionControlView`                                                                              | Counts of agents, queued and running tasks, active providers; the work in flight                                                                                                                               | Operator | `nexus status`, `nexus queue`, `GET /api/tasks`                |
| `OtherProjectsWork`                                                                               | The active tasks of the projects the sidebar filter hides, with a button for All Projects                                                                                                                      | Operator | `nexus status`, `nexus queue`, `GET /api/tasks`                |
| `MissionCard`                                                                                     | One task being worked on now: timer, provider and why, turn, latest step, verification, output tail, stall warning                                                                                             | Operator | `nexus missions`, `GET /api/missions`                          |
| `LiveMissionsBoard`                                                                               | The running tasks as cards or compact rows, with a remembered density switch, placeholders and an empty state                                                                                                  | Operator | `nexus missions`, `GET /api/missions`                          |
| `MissionPulse`                                                                                    | The top strip: running, queued, waiting (with the time it resumes) and failed counts, read out politely, and the New task button                                                                               | Operator | `nexus status`, `nexus queue`                                  |
| `AgentsWorkingLane`                                                                               | The connected agent sessions with project, model and state                                                                                                                                                     | Operator | `nexus sessions list`, `GET /api/ai-sessions`                  |
| `NextUpLane`                                                                                      | Queued and waiting tasks in start order with the reason each is not running                                                                                                                                    | Operator | `nexus queue`, `GET /api/tasks`                                |
| `NeedsYouLane`                                                                                    | Failures of the last day with Retry and Open                                                                                                                                                                   | Operator | `nexus queue`, `GET /api/tasks/all`                            |
| `DraftsLane`                                                                                      | Drafts and backlog tasks with a Promote button                                                                                                                                                                 | Operator | `nexus backlog`, `POST /api/tasks/promote`                     |
| `ProvidersRail`                                                                                   | The providers as compact chips with cooldown and quota badges                                                                                                                                                  | Operator | `nexus routing`, `GET /api/providers`                          |
| `NewTaskDrawer`                                                                                   | The task submit form in a drawer, opened by the New task button or the n key                                                                                                                                   | Operator | `nexus-submit`, `POST /api/tasks`                              |
| `AgentsView`                                                                                      | Connected agent sessions, delegation                                                                                                                                                                           | Operator | `nexus list`, `get_ai_sessions`, `GET /api/ai-sessions`        |
| `AgentActivityTab`, `AgentDetailDrawer`, `AIActivityCard`, `SessionCard`                          | One agent's activity and details                                                                                                                                                                               | Operator | `get_ai_sessions`, `GET /api/activities`                       |
| `SessionProviderSelect`                                                                           | Choose the provider and model that do an agent session's work (on the session card and in the agent drawer)                                                                                                    | Operator | `set_ai_session_preference`, `PATCH /api/ai-sessions/{id}`     |
| `ProvidersView`                                                                                   | Providers, their models, health, limits                                                                                                                                                                        | Operator | `nexus providers`, `get_providers`                             |
| `ProviderConfigForm`                                                                              | Add or edit a provider configuration                                                                                                                                                                           | Operator | `nexus providers`, `add_provider_config`                       |
| `DiscoveredProvidersPanel`, `DiscoveredToolsSection`                                              | Discovered providers and tools; promote                                                                                                                                                                        | Operator | `discover_providers`, `promote_provider`                       |
| `ProviderLimitBadges`, `UsageCard`, `TimeframeSelector`                                           | Plan limits, token use and cost                                                                                                                                                                                | Operator | `nexus usage`, `get_usage`                                     |
| `RoutingPreviewCard`                                                                              | The order a role would be routed in                                                                                                                                                                            | Operator | `nexus routing`, `get_routing`                                 |
| `DefaultLadderCard`, `LadderEditor`, `PolicyCard`                                                 | Edit ladders, budgets and the project policy                                                                                                                                                                   | Operator | `nexus policy`, `GET/PUT /api/policy`                          |
| `SettingsView`                                                                                    | Queue cap, browser API token, runtime config                                                                                                                                                                   | Operator | `PUT /api/config`, daemon environment                          |
| `ProjectsLayout`, `ProjectSelector`                                                               | Pick the project the other pages show                                                                                                                                                                          | Operator | `--project` flags                                              |
| `ProjectActivityView`, `LiveActivityView`, `LogPanel`, `RefreshIndicator`                         | Recent events and live output of a project                                                                                                                                                                     | Operator | `GET /api/activities`, the SSE stream, `nexus status`          |
| `BrainView`, `ProjectBrainCard`, `AllProjectsBrainOverview`                                       | Brain status, search, ingest, delete, export                                                                                                                                                                   | Operator | `nexus brain`, the brain MCP tools                             |
| `BacklogView`, `BacklogList`                                                                      | Drafts and the backlog; promote a draft                                                                                                                                                                        | VA       | `nexus backlog`, `create_draft`, `promote_task`                |
| `TaskSubmitForm`                                                                                  | Compose and submit a task                                                                                                                                                                                      | VA       | `nexus-submit`, `submit_task`, `POST /api/tasks`               |
| `TaskDetailDrawer`, `TaskStatusBadge`                                                             | A task, its logs and status; cancel                                                                                                                                                                            | VA       | `nexus get`, `nexus cancel`, `get_task`                        |
| `DiscoveredPlansView`, `ProjectWorkflowPanel`                                                     | Plans and tasks found in the project; start a plan                                                                                                                                                             | VA       | `nexus orchestrate`, `get_discovered_plans`                    |
| `AutoModeCard`                                                                                    | Start and watch a plan run                                                                                                                                                                                     | VA       | `nexus auto`, `/api/auto`                                      |
| `HistoryView`                                                                                     | Finished tasks                                                                                                                                                                                                 | VA       | `nexus list`, `GET /api/tasks/all`                             |
| `OperatorView`, `OperatorDaemonTab`, `OperatorRouterTab`, `OperatorBrainTab`, `OperatorRunnerTab` | The small operator page at `/app/operator`: version and health, queue and errors; providers, routing order, cooldowns and usage; brain index state and freshness; the running or last task, its log and cancel | Operator | `nexus status`, `nexus routing`, `nexus brain`, `nexus cancel` |
| `AppSidebar`, `PageHeader`, `AppConfirmDialog`, `ErrorFallback`                                   | Navigation and shared chrome                                                                                                                                                                                   | Operator | not needed without the UI                                      |

## Dashboard (`/ui`)

One static page with queue counters, a task submit form, the provider list with add and remove, and the queue table. It is the recovery surface when the browser app is not built.

| Function                  | Class    | If the UI is ever retired     |
| ------------------------- | -------- | ----------------------------- |
| Counters and queue table  | Operator | `nexus queue`, `nexus status` |
| Submit a task             | VA       | `nexus-submit`                |
| Add and remove a provider | Operator | `nexus providers`             |

Keep `/ui`: it needs no build and serves as the CLI-adjacent recovery page.

## Desktop app (Wails)

The desktop app serves the same views through the bound methods below; it adds only a window and the workspace watcher.

| Group     | Methods                                                                                                                                                                                                                                     | Class    |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- |
| Tasks     | `SubmitTask`, `GetTask`, `GetQueue`, `GetAllTasks`, `CancelTask`, `CreateDraft`, `GetBacklog`, `PromoteTask`, `UpdateTask`, `ClaimTask`, `UpdateTaskStatus`                                                                                 | VA       |
| Providers | `GetProviders`, `RegisterCloudProvider`, `RemoveProvider`, `GetProviderModels`, `AddProviderConfig`, `ListProviderConfigs`, `UpdateProviderConfig`, `RemoveProviderConfig`, `GetDiscoveredProviders`, `TriggerScan`                         | Operator |
| Sessions  | `ListAISessions`, `RegisterAISession`, `DeregisterAISession`, `HeartbeatAISession`, `PurgeDisconnectedSessions`                                                                                                                             | Operator |
| Brain     | `IngestKnowledge`, `IngestContent`, `GetBrainStatus`, `GetProjectContext`, `GetFocusedContext`, `SearchKnowledge`, `InitProject`, `ListKnowledge`, `DeleteKnowledge`, `GetFileMap`, `ExportKnowledge`, `PurgeKnowledge`, `RefreshKnowledge` | Operator |
| Activity  | `GetRecentActivities`, `GetActivityTimeline`                                                                                                                                                                                                | Operator |
| Runtime   | `GetCapabilities`, `GetServerAddr`, `GetRuntimeConfig`, `UpdateRuntimeConfig`, `WatchWorkspace`, `UnwatchWorkspace`                                                                                                                         | Operator |

## VS Code extension

| Command                                                                                                                                              | Class    | If the extension is ever retired        |
| ---------------------------------------------------------------------------------------------------------------------------------------------------- | -------- | --------------------------------------- |
| `nexus.sendCurrentContext`, `nexus.submitTask`, `nexus.delegateToNexus`, `nexus.delegateAllSessions`, `nexus.setSessionProvider`, `nexus.cancelTask` | VA       | `nexus-submit`, `nexus cancel`          |
| `nexus.viewQueue`, `nexus.showActivityLog`, `nexus.showLiveOutput`, `nexus.statusBarAction`, `nexus.reconnect`                                       | Operator | `nexus queue`, `nexus status`           |
| `nexus.selectProvider`, `nexus.showProviders`, `nexus.showCapabilities`                                                                              | Operator | `nexus providers`, `nexus capabilities` |
| `nexus.connectAgent`, `nexus.refreshWorkspaceAgents`, `nexus.refreshAISessions`, `nexus.toggleWorkspaceScope`, `nexus.configurePlanFolders`          | Operator | `nexus connect`, `nexus list`           |
| `nexus.brain.ingest`, `nexus.brain.status`, `nexus.brain.init`, `nexus.brain.search`                                                                 | Operator | `nexus brain`                           |

## What this means for the operator UI

The small operator UI (`/app/operator`, shipped with TASK-705) covers the daemon, router, brain and runner diagnosis from the daemon's own API, so it works with Virtual Agency offline. The full UI keeps every **Operator** row. The **VA** rows (submit, backlog, plans, history, auto mode) stay in the full UI and the extension in v0.16.0 and are the part Virtual Agency replaces with its own surface.

## Not validated

This inventory is from reading the code. It has not been checked against real users of each surface. Before any sunset, ask the people who use `/app/`, the desktop app and the extension which flows they rely on; a flow nobody names here is still a flow.
