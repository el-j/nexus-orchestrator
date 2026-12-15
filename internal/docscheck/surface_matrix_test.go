package docscheck

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// cell is one capability on one surface: either a needle that must appear in the
// surface's source, or a reason the capability is deliberately absent there. An
// empty cell fails, so a feature cannot be added to one surface and forgotten on
// the others.
type cell struct{ needle, reason string }

func has(needle string) cell  { return cell{needle: needle} }
func without(why string) cell { return cell{reason: why} }

// restSource is the text of the REST server: its handler setup and the route table.
func restSource(t *testing.T) string {
	t.Helper()
	return readGlob(t, "internal/adapters/inbound/httpapi/*.go")
}

// surfaces maps a column name to the source text its needles are searched in.
func surfaceSources(t *testing.T) map[string]string {
	t.Helper()
	cli := readGlob(t, "internal/adapters/inbound/cli/*.go")
	return map[string]string{
		"rest":      restSource(t),
		"mcp":       read(t, "docs/src/data/mcpTools.ts"),
		"cli":       cli + read(t, "cmd/nexus-submit/main.go"),
		"wails":     readGlob(t, "app*.go"),
		"frontend":  frontendClient(t),
		"extension": read(t, "vscode-extension/src/nexusClient.ts") + read(t, "vscode-extension/package.json"),
	}
}

// frontendClient is the text of the frontend API client: its modules, never their specs.
func frontendClient(t *testing.T) string {
	t.Helper()
	var sb strings.Builder
	for _, name := range []string{"wails", "wailsCore", "wailsBrain", "wailsKnowledge"} {
		sb.WriteString(read(t, "frontend/src/types/"+name+".ts"))
	}
	return sb.String()
}

type row struct {
	capability                                 string
	rest, mcp, cli, wails, frontend, extension cell
}

var (
	noCLI   = without("operator-only; the CLI covers task and brain workflows")
	noExt   = without("the extension submits work and shows status; it does not manage this")
	noWails = without("served over HTTP by the same daemon; the desktop UI reaches it through the REST client")
)

// matrix is the audit behind issue #54. Extending the product means extending
// this table, which is the point.
var matrix = []row{
	{"standalone local model service",
		without("model lifecycle is managed by the separate nexus-model process; the daemon connects via provider configuration"),
		without("model lifecycle is managed by the separate nexus-model process; MCP configures the provider"),
		without("nexus-model is a standalone command rather than a nexus-cli subcommand"),
		without("the desktop connects via provider configuration; it does not manage the model process"),
		without("the UI configures the provider; it does not manage the model process"),
		without("the extension does not manage the model process")},
	{"workspace discovery and mount probe", has(`"/api/workspaces"`), has("'list_workspaces'"),
		without("workspace discovery and probe are performed over REST or MCP"), noWails,
		without("the UI does not configure shared mounts"), noExt},
	{"operations report (readiness, backlog, errors, routing, cost)",
		has(`"/api/ops"`), has("'get_operations'"), has("newOpsCmd("),
		without("the desktop app runs the daemon in its own process; the operations report is for monitors and scripts"),
		without("the operator page of the UI reads the daemon, router, brain and runner tabs; the operations report is for monitors and scripts"),
		without("the extension shows its own status bar; the operations report is for monitors and scripts")},
	{"back up and restore the database",
		without("restoring needs the daemon stopped, so it cannot be a daemon call; backup is a file operation of the CLI"),
		without("restoring needs the daemon stopped, so it cannot be an MCP tool; agents do not manage the database file"),
		has("backup <file>"),
		without("the desktop app runs the daemon in its own process; backup and restore are operator commands of the CLI"),
		without("the UI does not manage the database file; backup and restore are operator commands of the CLI"),
		without("the extension does not manage the daemon's database file")},
	{"capability and version discovery", has(`"/api/capabilities"`), has("'get_capabilities'"), has(`"capabilities"`), has("GetCapabilities("), has("getCapabilities"), has("getCapabilities")},
	{"submit a task", has(`"/api/tasks"`), has("'submit_task'"), has("/api/tasks"), has("SubmitTask("), has("submitTask"), has("/api/tasks")},
	{"resolve a task by idempotency key", has(`"/api/tasks/by-key/{key}"`), has("'get_task_by_key'"),
		without("the CLI does not offer keyed task submission or lookup"),
		without("served over HTTP by the same daemon; Wails clients can use the keyed REST endpoint"),
		without("the UI submits work through Wails; keyed retries are an API integration capability"),
		without("the extension is not a task-submit client; keyed retries are an API integration capability")},
	{"read a task", has(`"/api/tasks/{id}"`), has("'get_task'"), has("get <task-id>"), has("GetTask("), has("getTask"), noExt},
	{"retrieve captured single-shot output",
		has(`"/api/tasks/{id}/output"`), has("'get_task_output'"),
		without("the CLI task read shows status/logs; output retrieval is an explicit authenticated REST or bounded MCP request"),
		noWails,
		without("the UI shows task lifecycle/live progress; it does not fetch captured result payloads"),
		without("the extension shows task lifecycle/live progress; it does not fetch captured result payloads")},
	{"wait for a task", has(`"/api/events"`), has("'wait_for_task'"),
		without("nexus-cli get reads a task; blocking until it ends is for agents calling over MCP"),
		without("the desktop UI follows tasks through the live event stream instead of blocking"),
		without("the UI follows tasks through the live event stream (GET /api/events) instead of blocking"),
		without("the extension follows tasks through the event stream (Live Output) instead of blocking")},
	{"replay task status events", has(`"/api/events/latest"`),
		without("MCP wait_for_task provides current task status rather than an event cursor"),
		without("the CLI reads task status rather than replaying the REST event stream"),
		noWails,
		without("the UI uses the live event stream without replay cursors"),
		without("the extension uses the live event stream without replay cursors")},
	{"connect the agents on this machine to MCP", without("a local setup step for the machine, not something the daemon can do from outside"),
		without("a local setup step for the machine"), has("newConnectCmd"),
		without("a local setup step; the CLI does it"), without("the UI shows the queue and agents, it does not edit other tools' config files"),
		has("nexus.connectAgent")},
	{"usage ledger (tokens and cost per provider, model, role)", has(`"/api/usage"`), has("'get_usage'"), has("newUsageCmd"),
		without("served over HTTP by the same daemon; the desktop UI reads the ledger through the REST client"),
		has("getUsage"),
		has("getUsage")},
	{"OpenAI-compatible model endpoint (/v1) with the project memory", has(`"/v1/*"`),
		without("MCP is how an agent calls Nexus's tools; this endpoint is how a tool that only speaks the OpenAI API uses Nexus's models"),
		without("nexus-router serves the same endpoint standalone; the CLI manages tasks and the brain"),
		without("served over HTTP by the same daemon; the desktop UI does not call a model endpoint"),
		without("the UI is not an OpenAI client; it shows the usage the endpoint records"),
		without("the editor reaches models through the VS Code bridge, not an OpenAI endpoint")},
	{"routing preview (provider order for a role)", has(`"/api/routing"`), has("'get_routing'"), has("newRoutingCmd"),
		without("served over HTTP by the same daemon; the desktop UI reaches it through the REST client"),
		without("the Mission Control provider cards show each provider's cooldown and quota from /api/providers; the full order is for agents (MCP) and the CLI"),
		without("the extension shows provider state in its status bar; the preview is for agents and the CLI")},
	{"project policy (ladder, budgets, quota threshold, token caps)", has(`"/api/policy"`),
		without("budgets and ladders are the owner's decision; agents read their effect through get_routing and get_usage, they do not change them"),
		has("newPolicyCmd"),
		without("served over HTTP by the same daemon; the desktop UI reaches it through the REST client"),
		has("getPolicy"),
		without("the extension shows provider state in its status bar; the policy is edited in the app, the CLI or REST")},
	{"list the queue", has(`Get("/api/tasks"`), has("'get_queue'"), has(`"list"`), has("GetQueue("), has("getQueue"), has("/api/tasks")},
	{"list every task", has(`"/api/tasks/all"`), has("'get_all_tasks'"), noCLI, has("GetAllTasks("), has("getAllTasks"), has("/api/tasks/all")},
	{"cancel a task", has(`Delete("/api/tasks/{id}"`), has("'cancel_task'"), has("cancel <task-id>"), has("CancelTask("), has("cancelTask"), has("cancelTask")},
	{"update a task", has(`Put("/api/tasks/{id}"`), has("'update_task'"), has("update <task-id>"), has("UpdateTask("), has("updateTask"), noExt},
	{"create a draft", has(`"/api/tasks/draft"`), has("'create_draft'"), has(`"draft"`), has("CreateDraft("), has("createDraft"), noExt},
	{"read the backlog", has(`"/api/tasks/backlog"`), has("'get_backlog'"), has(`"backlog"`), has("GetBacklog("), has("getBacklog"), noExt},
	{"promote a draft", has(`"/api/tasks/{id}/promote"`), has("'promote_task'"), has("promote <task-id>"), has("PromoteTask("), has("promoteTask"), noExt},
	{"claim a task", has(`"/api/tasks/{id}/claim"`), has("'claim_task'"), noCLI, has("ClaimTask("), has("claimTask"), noExt},
	{"report task status", has(`"/api/tasks/{id}/status"`), has("'update_task_status'"), noCLI, has("UpdateTaskStatus("), has("updateTaskStatus"), noExt},
	{"list providers", has(`Get("/api/providers"`), has("'get_providers'"), has(`"providers"`), has("GetProviders("), has("getProviders"), has("/api/providers")},
	{"discover providers", has(`"/api/providers/discovered/scan"`), has("'discover_providers'"), noCLI, has("TriggerScan("), has("triggerScan"), noExt},
	{"configure providers", has(`"/api/providers/config"`), has("'add_provider_config'"), noCLI, has("AddProviderConfig("), has("addProviderConfig"), noExt},
	{"AI sessions", has(`"/api/ai-sessions"`), has("'register_session'"), noCLI, has("RegisterAISession("), has("registerAISession"), has("/api/ai-sessions")},
	{"session provider preference", has(`Patch("/api/ai-sessions/{id}"`), has("'set_ai_session_preference'"), has("newSessionsCmd"),
		without("served over HTTP by the same daemon; the desktop UI reaches it through the REST client"),
		has("setAISessionPreference"), has("setSessionPreference")},
	{"missions (live progress of the running tasks)", has(`Get("/api/missions"`), has("'get_missions'"), has("newMissionsCmd"),
		without("served over HTTP by the same daemon; the desktop UI reaches it through the REST client"),
		without("the Mission Control page reads missions in the next change of PLAN-091 (TASK-731); the endpoint exists now"),
		without("the extension shows the same counts from the task list; missions arrive in TASK-734 of PLAN-091")},
	{"delegate sessions", has(`"/api/ai-sessions/{id}/delegate"`), has("'delegate_to_nexus'"), noCLI, noWails, without("reached through the REST client"), has("delegateToNexus")},
	{"runtime config", has(`"/api/config"`), without("config is changed by operators, not by agents"), noCLI, has("UpdateRuntimeConfig("), has("updateRuntimeConfig"), noExt},
	{"brain: status", has(`"/api/brain/status"`), has("'get_brain_status'"), has(`"status"`), has("GetBrainStatus("), has("getBrainStatus"), has("nexus.brain.status")},
	{"brain: ingest", has(`"/api/brain/ingest"`), has("'ingest_knowledge'"), has(`"ingest"`), has("IngestKnowledge("), has("ingestKnowledge"), has("nexus.brain.ingest")},
	{"brain: search", has(`"/api/brain/search"`), has("'search_knowledge'"), has(`"search"`), has("SearchKnowledge("), has("searchKnowledge"), has("nexus.brain.search")},
	{"brain: init", has(`"/api/brain/init"`), has("'init_project'"), has(`"init"`), has("InitProject("), has("initProject"), has("nexus.brain.init")},
	{"brain: context", has(`"/api/brain/context"`), has("'get_project_context'"), has(`"context"`), has("GetProjectContext("), has("getProjectContext"), has("/api/brain/context")},
	{"brain: focused context", has(`"/api/brain/focused-context"`), has("'get_focused_context'"), has(`"context"`), has("GetFocusedContext("), has("getFocusedContext"), has("/api/brain/focused-context")},
	{"brain: list and delete", has(`"/api/brain/knowledge/{id}"`), has("'delete_knowledge'"), has(`"delete"`), has("DeleteKnowledge("), has("deleteKnowledge"), noExt},
	{"brain: file map", has(`"/api/brain/file-map"`), has("'get_file_map'"), has(`"file-map"`), has("GetFileMap("), has("getFileMap"), noExt},
	{"brain: export", has(`"/api/brain/export"`), has("'export_knowledge'"), has(`"export"`), has("ExportKnowledge("), has("ExportKnowledge("), has("exportKnowledge")},
	{"brain: purge", has(`"/api/brain/knowledge/purge"`), has("'purge_knowledge'"), has(`"purge"`), has("PurgeKnowledge("), has("PurgeKnowledge("), has("purgeKnowledge")},
	{"brain: refresh", has(`"/api/brain/refresh"`), has("'refresh_knowledge'"), has(`"refresh"`), has("RefreshKnowledge("), has("RefreshKnowledge("), has("refreshKnowledge")},
	{"activities", has(`"/api/activities"`), without("agents report activity through sessions"), noCLI, has("GetRecentActivities("), without("read via the REST composables"), has("showActivityLog")},
	{"discovered plans", has(`"/api/plans/discovered"`), has("'get_discovered_plans'"), noCLI, noWails, without("read via the REST composables"), noExt},
	{"project auto-mode (autonomous Brain -> Plan -> Execute -> Verify -> Learn)", has(`"/api/auto/start"`),
		without("auto-mode is triggered by operators from REST, CLI or UI; agents participate by claiming or updating tasks"),
		has("newAutoCmd"),
		noWails,
		has("startAutoMode"),
		noExt},
}

func TestEverySurfaceCoversEveryCapabilityOrSaysWhy(t *testing.T) {
	src := surfaceSources(t)
	for _, r := range matrix {
		cols := map[string]cell{"rest": r.rest, "mcp": r.mcp, "cli": r.cli, "wails": r.wails, "frontend": r.frontend, "extension": r.extension}
		for name, c := range cols {
			switch {
			case c.needle == "" && c.reason == "":
				t.Errorf("%s: no entry for %s (add it, or say why it is absent)", r.capability, name)
			case c.needle != "" && !strings.Contains(src[name], c.needle):
				t.Errorf("%s: %s no longer exposes %q", r.capability, name, c.needle)
			}
		}
	}
}

// An exemption is a decision, not a blank: it names the surface and says in a sentence why the capability is
// not there. A placeholder such as "n/a" or "todo" fails, and so does a reason too short to explain anything,
// so the desktop and frontend columns cannot be silently emptied.
func TestEveryExemptionStatesARealReason(t *testing.T) {
	const minReason = 25
	placeholder := regexp.MustCompile(`(?i)^\s*(n/?a|none|todo|tbd|later|skip|not needed|unsupported)\W*$`)
	exempt := 0
	for _, r := range matrix {
		cols := map[string]cell{"rest": r.rest, "mcp": r.mcp, "cli": r.cli, "wails": r.wails, "frontend": r.frontend, "extension": r.extension}
		for name, c := range cols {
			if c.reason == "" {
				continue
			}
			exempt++
			if len(c.reason) < minReason || placeholder.MatchString(c.reason) {
				t.Errorf("%s: the exemption for %s is not a reason: %q", r.capability, name, c.reason)
			}
		}
	}
	if exempt == 0 {
		t.Fatal("the matrix lists no exemptions; the check would pass on an empty table")
	}
}

// Every MCP tool and every REST route must appear in the matrix or in the
// exemptions below, so a new endpoint cannot ship without a decision about the
// other surfaces.
func TestEveryMCPToolBelongsToTheMatrix(t *testing.T) {
	var covered strings.Builder
	for _, r := range matrix {
		covered.WriteString(r.mcp.needle + " ")
	}
	// Tools whose capability is the same row as a sibling (list/get variants), plus
	// session housekeeping and the self-describing endpoints.
	siblings := []string{"get_ai_sessions", "deregister_ai_session", "heartbeat_ai_session", "terminate_ai_session",
		"purge_disconnected_sessions", "heartbeat_task", "promote_provider", "list_provider_configs",
		"update_provider_config", "remove_provider_config", "get_onboarding_context", "list_knowledge",
		"get_discovered_agents", "howto", "howto_brief", "health"}
	for _, name := range mcpToolNames(t) {
		if !strings.Contains(covered.String(), "'"+name+"'") && !contains(siblings, name) {
			t.Errorf("MCP tool %q is in no matrix row; add a row or list it as a sibling", name)
		}
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

var toolName = regexp.MustCompile(`name: '([a-z_]+)'`)

func mcpToolNames(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, m := range toolName.FindAllStringSubmatch(read(t, "docs/src/data/mcpTools.ts"), -1) {
		out = append(out, m[1])
	}
	if len(out) == 0 {
		t.Fatal("no MCP tools found in docs/src/data/mcpTools.ts")
	}
	return out
}

var routeDecl = regexp.MustCompile(`r\.(Get|Post|Put|Patch|Delete)\("(/api/[^"]+)"`)

// The REST reference must document every registered route.
func TestAPIReferenceDocumentsEveryRoute(t *testing.T) {
	doc := read(t, "docs/api-reference.md")
	for _, m := range routeDecl.FindAllStringSubmatch(restSource(t), -1) {
		verb, path := strings.ToUpper(m[1]), m[2]
		if !strings.Contains(doc, path) {
			t.Errorf("docs/api-reference.md does not mention %s %s", verb, path)
		}
	}
}

// A registered REST route that no end-to-end test mentions is a route nobody has seen work against the real
// daemon. The match is by line: the route with each {param} read as anything, so both
// "/api/tasks/"+id+"/claim" and a literal path count.
func TestEveryRESTRouteIsMentionedByAnE2ETest(t *testing.T) {
	var sources []string
	for _, dir := range []string{"internal/e2e", "frontend/e2e"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				b, rerr := os.ReadFile(path)
				sources = append(sources, string(b))
				return rerr
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	lines := strings.Split(strings.Join(sources, "\n"), "\n")
	routeAny := regexp.MustCompile(`r\.(?:Get|Post|Put|Delete|Handle)\("(/[^"]*)"`)
	param := regexp.MustCompile(`\{[^}]+\}`)
	for _, m := range routeAny.FindAllStringSubmatch(restSource(t), -1) {
		route := m[1]
		pattern := strings.ReplaceAll(regexp.QuoteMeta(param.ReplaceAllString(route, "\x00")), "\x00", ".+")
		pattern = strings.ReplaceAll(pattern, "\\*", ".*")
		re := regexp.MustCompile(pattern)
		found := false
		for _, l := range lines {
			if re.MatchString(l) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("no e2e test mentions %s", route)
		}
	}
}
