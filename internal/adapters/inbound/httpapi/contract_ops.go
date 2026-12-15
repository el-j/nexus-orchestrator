package httpapi

import (
	"net/http"

	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
)

// opMeta describes one REST operation for the published contract: what it does and the shapes it
// reads and writes. The route table says which operations exist; a test fails when a route has no
// entry here, or an entry has no route.
type opMeta struct {
	summary string
	tag     string
	status  int      // success status; 0 means 200
	req     any      // JSON request body type, nil for none
	resp    any      // JSON response body type, nil when it is not a plain type
	query   []string // query parameters
	stream  bool     // the response is a Server-Sent Events stream
	note    string   // anything the types cannot say
}

// operationMeta maps "METHOD /path" to its description.
var operationMeta = map[string]opMeta{
	// Tasks.
	"POST /api/tasks":                {summary: "Submit a task to the queue", tag: "tasks", status: http.StatusCreated, req: taskRequest{}, resp: taskAcceptedReply{}, note: "Send an Idempotency-Key header to make the submit safe to retry. A replay answers 200 with the same task_id; a new task answers 201."},
	"GET /api/tasks":                 {summary: "List queued and processing tasks", tag: "tasks", query: []string{"projectPath"}, resp: []domain.Task{}},
	"GET /api/tasks/all":             {summary: "List every task, newest first", tag: "tasks", query: []string{"projectPath"}, resp: []domain.Task{}},
	"GET /api/tasks/by-key/{key}":    {summary: "Find the task a submit created, by its Idempotency-Key", tag: "tasks", resp: domain.Task{}},
	"POST /api/tasks/draft":          {summary: "Store a task in the backlog without running it", tag: "tasks", status: http.StatusCreated, req: taskRequest{}, resp: draftCreatedReply{}},
	"GET /api/tasks/backlog":         {summary: "List draft and backlog tasks", tag: "tasks", query: []string{"project"}, resp: []domain.Task{}},
	"GET /api/tasks/{id}/output":     {summary: "Read the output captured for a task", tag: "tasks", resp: domain.TaskOutput{}},
	"GET /api/tasks/{id}":            {summary: "Get one task", tag: "tasks", resp: domain.Task{}},
	"DELETE /api/tasks/{id}":         {summary: "Cancel a task", tag: "tasks", status: http.StatusNoContent},
	"POST /api/tasks/{id}/promote":   {summary: "Move a draft or backlog task into the queue", tag: "tasks", resp: ports.PromoteResult{}},
	"PUT /api/tasks/{id}":            {summary: "Change fields of a draft or backlog task", tag: "tasks", req: domain.Task{}, resp: domain.Task{}},
	"POST /api/tasks/{id}/claim":     {summary: "Let a registered session take a task and work on it itself", tag: "agents", req: claimRequest{}, resp: domain.Task{}},
	"PUT /api/tasks/{id}/status":     {summary: "Report progress, a result or a failure for a claimed task", tag: "agents", req: taskStatusRequest{}, resp: domain.Task{}},
	"POST /api/tasks/{id}/heartbeat": {summary: "Keep a claimed task alive", tag: "agents", status: http.StatusNoContent, req: heartbeatRequest{}},
	// Providers.
	"GET /api/providers":                  {summary: "List the running providers with their models and health", tag: "providers", resp: []ports.ProviderInfo{}},
	"POST /api/providers":                 {summary: "Register a provider at runtime", tag: "providers", status: http.StatusCreated, req: domain.ProviderConfig{}, resp: providerRegisteredReply{}, note: "Reply: {name, kind}, not the status record that GET /api/providers lists. kind is one of lmstudio, ollama, openaicompat, anthropic, gemini, localai, vllm, textgenui, cli."},
	"GET /api/providers/discovered":       {summary: "List providers found on this machine", tag: "providers", resp: []domain.DiscoveredProvider{}},
	"POST /api/providers/discovered/scan": {summary: "Scan this machine for providers now", tag: "providers", resp: []domain.DiscoveredProvider{}},
	"POST /api/providers/promote/{id}":    {summary: "Turn a discovered provider into a running one", tag: "providers", status: http.StatusNoContent},
	"DELETE /api/providers/{name}":        {summary: "Remove a running provider", tag: "providers", status: http.StatusNoContent},
	"GET /api/providers/{name}/models":    {summary: "List the models a provider offers", tag: "providers", resp: []string{}},
	"POST /api/providers/config":          {summary: "Store a provider configuration", tag: "providers", status: http.StatusCreated, req: domain.ProviderConfig{}, resp: domain.ProviderConfig{}, note: "The API key is masked in every reply."},
	"GET /api/providers/config":           {summary: "List stored provider configurations", tag: "providers", resp: []domain.ProviderConfig{}, note: "The API key is masked in every reply."},
	"PUT /api/providers/config/{id}":      {summary: "Change a stored provider configuration", tag: "providers", req: domain.ProviderConfig{}, resp: domain.ProviderConfig{}},
	"DELETE /api/providers/config/{id}":   {summary: "Delete a stored provider configuration", tag: "providers", status: http.StatusNoContent},
	// Agent sessions.
	"GET /api/missions":                    {summary: "List the tasks being worked on now, with their live progress", tag: "tasks", resp: []domain.Mission{}},
	"POST /api/ai-sessions":                {summary: "Register an agent session", tag: "agents", status: http.StatusCreated, req: domain.AISession{}, resp: domain.AISession{}},
	"GET /api/ai-sessions":                 {summary: "List agent sessions", tag: "agents", resp: []domain.AISession{}},
	"DELETE /api/ai-sessions":              {summary: "Purge sessions that have been disconnected for a long time", tag: "agents", resp: purgedReply{}},
	"GET /api/ai-sessions/discovered":      {summary: "List agent tools found on this machine", tag: "agents", resp: []domain.DiscoveredAgent{}},
	"PATCH /api/ai-sessions/{id}":          {summary: "Choose the provider and model that do a session's work", tag: "agents", req: sessionPreferenceRequest{}, resp: domain.AISession{}},
	"DELETE /api/ai-sessions/{id}":         {summary: "Deregister a session", tag: "agents", status: http.StatusNoContent},
	"POST /api/ai-sessions/{id}/heartbeat": {summary: "Keep a session alive", tag: "agents", status: http.StatusNoContent},
	"POST /api/ai-sessions/{id}/terminate": {summary: "End a session; force kills a process that does not stop", tag: "agents", status: http.StatusNoContent, req: terminateRequest{}},
	"GET /api/ai-sessions/{id}/tasks":      {summary: "List the tasks a session has claimed", tag: "agents", resp: []domain.Task{}},
	"POST /api/ai-sessions/{id}/delegate":  {summary: "Hand a session's work to Nexus", tag: "agents", resp: delegateReply{}},
	// System.
	"GET /api/workspaces":             {summary: "List the workspaces the daemon serves", tag: "system", resp: []domain.Workspace{}},
	"POST /api/workspaces/probe":      {summary: "Check that a path is inside an allowed workspace", tag: "system", resp: probeReply{}},
	"GET /api/health":                 {summary: "Is the daemon up", tag: "system", resp: healthReply{}},
	"GET /api/logs":                   {summary: "Recent daemon log lines", tag: "system", resp: []domain.LogEntry{}},
	"GET /api/config":                 {summary: "Read the runtime configuration (tokens are reported as on or off)", tag: "system", resp: runtimeConfigResponse{}},
	"PUT /api/config":                 {summary: "Change the runtime configuration", tag: "system", req: putRuntimeConfigRequest{}, resp: runtimeConfigResponse{}},
	"GET /api/events/latest":          {summary: "The id of the newest task event, for resuming a stream", tag: "events", resp: latestEventReply{}},
	"GET /api/events":                 {summary: "Stream task and log events (Server-Sent Events)", tag: "events", stream: true, note: "Send Last-Event-ID or ?since= to replay events missed. See docs/streaming.md."},
	"GET /api/usage":                  {summary: "Token and call usage per provider and model", tag: "system", query: []string{"since", "projectPath"}, resp: usageReply{}},
	"POST /api/usage":                 {summary: "Report usage a client spent outside Nexus", tag: "system", status: http.StatusCreated, resp: okReply{}},
	"GET /api/routing":                {summary: "Preview which providers a role would use for a project", tag: "providers", query: []string{"projectPath", "role"}, resp: domain.RoutingPreview{}},
	"GET /api/policy":                 {summary: "Read a project's .nexus/policy.json", tag: "projects", query: []string{"projectPath"}, resp: policyReply{}},
	"PUT /api/policy":                 {summary: "Write a project's .nexus/policy.json", tag: "projects", query: []string{"projectPath"}, req: domain.ProjectPolicy{}, resp: policyReply{}},
	"GET /api/activities":             {summary: "Agent activity of a project", tag: "projects", query: []string{"since", "agent", "project", "type", "limit"}, resp: []domain.AIActivity{}},
	"GET /api/activities/timeline":    {summary: "Activity grouped over time", tag: "projects", query: []string{"since", "limit"}, resp: []domain.AIActivity{}},
	"GET /api/plans/discovered":       {summary: "Plan and task files found in the project", tag: "projects", query: []string{"projectPath"}, resp: []domain.DiscoveredPlanFile{}},
	"POST /api/plans/discovered/scan": {summary: "Scan for plan and task files now", tag: "projects", resp: []domain.DiscoveredPlanFile{}},
	"POST /api/auto/start":            {summary: "Start an Auto-Mode run for a project", tag: "auto-mode", status: http.StatusCreated, req: domain.AutoModeRequest{}, resp: domain.AutoModeRun{}},
	"GET /api/auto":                   {summary: "List Auto-Mode runs", tag: "auto-mode", query: []string{"projectPath"}, resp: []domain.AutoModeRun{}},
	"GET /api/auto/{id}":              {summary: "Get one Auto-Mode run", tag: "auto-mode", resp: domain.AutoModeRun{}},
	"POST /api/auto/{id}/stop":        {summary: "Stop an Auto-Mode run", tag: "auto-mode", resp: autoStoppedReply{}},
	"GET /api/howto":                  {summary: "The machine-readable integration guide", tag: "discovery", resp: howToDoc{}},
	"GET /api/capabilities": {summary: "Daemon version, API version, auth mode and supported capabilities", tag: "discovery", resp: domain.Capabilities{}, query: []string{"clientContract"},
		note: "Public. Send ?clientContract=MAJOR.MINOR.PATCH to get a compatibility verdict for the contract version the client was built against."},
	"GET /api/ops": {summary: "Operator report: readiness, backlog, failures, routing, cost, ingestion", tag: "system", resp: domain.Operations{}, query: []string{"projectPath"},
		note: "Needs the read scope. Always 200: read ready and services in the body. Carries no prompts, file contents or secrets. Every response has an X-Request-ID header; send your own to correlate."},
	"GET /.well-known/nexus.json": {summary: "Discovery document: where the REST and MCP servers are", tag: "discovery", resp: nexusDiscoveryDoc{}},
	// Brain.
	"POST /api/brain/ingest":           {summary: "Read a file into the project brain", tag: "brain", req: ingestFileRequest{}, resp: ingestedReply{}},
	"POST /api/brain/ingest-content":   {summary: "Put uploaded text into the project brain", tag: "brain", req: ingestContentRequest{}, resp: ingestedReply{}},
	"POST /api/brain/knowledge":        {summary: "Store one knowledge entry", tag: "brain", status: http.StatusCreated, req: domain.ProjectKnowledge{}, resp: domain.ProjectKnowledge{}},
	"GET /api/brain/status":            {summary: "How much the brain knows about a project", tag: "brain", query: []string{"projectPath"}, resp: domain.BrainStatus{}},
	"POST /api/brain/context":          {summary: "Assemble a token-budgeted briefing for a project", tag: "brain", req: domain.ContextQuery{}, resp: domain.ContextResponse{}},
	"POST /api/brain/focused-context":  {summary: "Assemble a briefing focused on a question", tag: "brain", req: domain.ContextQuery{}, resp: domain.ContextResponse{}},
	"GET /api/brain/search":            {summary: "Search the brain", tag: "brain", query: []string{"projectPath", "q", "limit"}, resp: searchReply{}},
	"POST /api/brain/init":             {summary: "Introduce a project: read its instruction files and write a default policy", tag: "brain", req: initProjectRequest{}, resp: domain.BrainStatus{}},
	"GET /api/brain/knowledge":         {summary: "List knowledge entries", tag: "brain", query: []string{"projectPath", "kind"}, resp: []domain.ProjectKnowledge{}},
	"DELETE /api/brain/knowledge/{id}": {summary: "Delete a knowledge entry", tag: "brain", status: http.StatusNoContent},
	"GET /api/brain/export":            {summary: "Export every knowledge entry of a project with its provenance", tag: "brain", query: []string{"projectPath"}, resp: domain.KnowledgeExport{}},
	"POST /api/brain/knowledge/purge":  {summary: "Delete the knowledge entries a filter selects", tag: "brain", req: domain.KnowledgePurge{}, resp: domain.KnowledgePurgeResult{}},
	"POST /api/brain/refresh":          {summary: "Re-read the files a project's knowledge came from (dryRun only reports)", tag: "brain", req: refreshRequest{}, resp: domain.KnowledgeRefresh{}},
	"GET /api/brain/file-map":          {summary: "The file paths the brain knows", tag: "brain", query: []string{"projectPath", "focusArea"}, resp: fileMapReply{}},
	"GET /api/brain/onboarding":        {summary: "Everything an agent needs to start on a project", tag: "brain", query: []string{"projectPath", "maxTokens"}, resp: onboardingReply{}},
}
