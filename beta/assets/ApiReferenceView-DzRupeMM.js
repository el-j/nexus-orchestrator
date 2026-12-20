import{C as e,T as t,_ as n,a as r,b as i,d as a,f as o,g as s,i as c,v as l}from"./app-BOoSrbgD.js";import{t as u}from"./DocPage-tnK8qNFu.js";var d={html:`<h1 id="api-reference">API Reference</h1>
<blockquote>
<p><strong>Machine-readable contract:</strong> <code>docs/contract/openapi.json</code> (REST), <code>docs/contract/mcp-tools.json</code> (MCP) and <code>docs/contract/surfaces.json</code> (CLIs, desktop, editor) are generated from the code and checked by a test. Use them to generate a client; this page explains them. See <code>docs/contract/README.md</code>.</p>
</blockquote>
<h2 id="http-rest-api">HTTP REST API</h2>
<p>Base URL: <code>http://localhost:63987</code></p>
<h3 id="authentication-and-local-access-protection">Authentication and local-access protection</h3>
<p>By default the daemon trusts local callers. Three layers protect it:</p>
<ul>
<li><strong>Bearer token (optional).</strong> Set <code>NEXUS_API_TOKEN</code> (or rotate one via <code>PUT /api/config</code>) and every <code>/api/*</code>
request except <code>/api/health</code>, <code>/api/howto</code>, <code>/api/capabilities</code> and <code>/.well-known/nexus.json</code> must send
<code>Authorization: Bearer &lt;token&gt;</code>. The MCP server uses <code>NEXUS_MCP_TOKEN</code> the same way. <code>NEXUS_SERVICE_TOKENS</code> adds consumer tokens with <code>read</code>, <code>submit</code> or <code>admin</code> scopes (<a href="scoped-access.md">scoped access</a>).</li>
<li><strong>Browser origin check (always on).</strong> A request carrying an <code>Origin</code> header that is not a local origin
(<code>localhost</code>, <code>127.0.0.1</code>, <code>[::1]</code>, <code>wails://wails.localhost</code>) is rejected with <code>403</code>. This stops a web page
you happen to visit from driving the daemon with a cross-site request. CLI tools, the MCP stdio proxy and
<code>curl</code> send no <code>Origin</code> and are unaffected. Add trusted origins with <code>NEXUS_ALLOWED_ORIGINS</code>
(comma-separated, e.g. <code>https://dash.example.com</code>).</li>
<li><strong>Host check (loopback binds).</strong> When <code>NEXUS_LISTEN_ADDR</code> is a loopback address, the <code>Host</code> header must be
<code>localhost</code> or an IP literal, which defeats DNS-rebinding. <code>*.localhost</code> names (for example <code>nexus.localhost</code>) are also accepted. Add host names with <code>NEXUS_ALLOWED_HOSTS</code>; an entry such as <code>*.orb.local</code> matches real subdomains only. A
daemon deliberately bound to all interfaces (containers, LAN) skips the Host check - set <code>NEXUS_API_TOKEN</code> there.</li>
</ul>
<h3 id="discovery">Discovery</h3>
<pre><code>GET /.well-known/nexus.json
</code></pre>
<p>A public beacon (no token needed) that tells a tool or agent where everything is: <code>api.base_url</code>, <code>api.howto</code>,
<code>api.health</code>, <code>api.events</code>, and <code>mcp.endpoint</code>, the full URL of the MCP server on its separate port. The MCP
endpoint is built from <code>NEXUS_MCP_ADDR</code>; when that address has no host (<code>:63988</code>, <code>0.0.0.0:63988</code>) the host
you used to reach the REST API is reused. <code>mcp.endpoint</code> is omitted when the daemon does not know the address.</p>
<p>Error bodies use <code>{&quot;error&quot;: &quot;&lt;message&gt;&quot;}</code>. The captured task-output endpoint also includes a stable
<code>code</code> field to distinguish its lifecycle and storage errors. Server faults (<code>5xx</code>) never include internal details.</p>
<h3 id="submit-task">Submit Task</h3>
<pre><code>POST /api/tasks
</code></pre>
<p>Submit a new code-generation task to the queue.</p>
<p><strong>Request Body:</strong></p>
<pre><code class="language-json">{
  &quot;projectPath&quot;: &quot;/path/to/project&quot;,
  &quot;targetFile&quot;: &quot;output.go&quot;,
  &quot;instruction&quot;: &quot;Write a function that sorts strings&quot;,
  &quot;contextFiles&quot;: [&quot;main.go&quot;, &quot;utils.go&quot;],
  &quot;modelId&quot;: &quot;codellama&quot;,
  &quot;providerHint&quot;: &quot;LM Studio&quot;,
  &quot;command&quot;: &quot;execute&quot;
}
</code></pre>
<table>
<thead>
<tr>
<th>Field</th>
<th>Required</th>
<th>Description</th>
</tr>
</thead>
<tbody><tr>
<td><code>projectPath</code></td>
<td>Yes</td>
<td>Absolute path to the project directory</td>
</tr>
<tr>
<td><code>targetFile</code></td>
<td>No</td>
<td>Relative path for the generated output file; single-shot capture also works without a target file</td>
</tr>
<tr>
<td><code>instruction</code></td>
<td>Yes</td>
<td>Natural language prompt for the LLM</td>
</tr>
<tr>
<td><code>contextFiles</code></td>
<td>No</td>
<td>List of files to include as context</td>
</tr>
<tr>
<td><code>modelId</code></td>
<td>No</td>
<td>Constrain to a specific model</td>
</tr>
<tr>
<td><code>providerHint</code></td>
<td>No</td>
<td>Prefer a specific provider by name</td>
</tr>
<tr>
<td><code>command</code></td>
<td>No</td>
<td>Task type: <code>plan</code>, <code>execute</code>, or <code>auto</code> (default: <code>auto</code>)</td>
</tr>
<tr>
<td><code>providerName</code></td>
<td>No</td>
<td>Lock routing to this exact provider</td>
</tr>
<tr>
<td><code>role</code></td>
<td>No</td>
<td>Routing tier: <code>architect</code>/<code>techlead</code> prefer frontier providers, <code>coder</code>/<code>tester</code>/<code>linter</code> prefer local ones</td>
</tr>
<tr>
<td><code>priority</code></td>
<td>No</td>
<td>1 = high, 2 = medium (default), 3 = low</td>
</tr>
<tr>
<td><code>tags</code></td>
<td>No</td>
<td>Free-form labels</td>
</tr>
<tr>
<td><code>dependsOn</code></td>
<td>No</td>
<td>List of task IDs that must reach <code>COMPLETED</code> before this task can be claimed</td>
</tr>
<tr>
<td><code>agentic</code></td>
<td>No</td>
<td>Run as a multi-turn tool loop (see below)</td>
</tr>
<tr>
<td><code>maxAgentTurns</code></td>
<td>No</td>
<td>Upper bound on model turns when <code>agentic</code> (default 8, max 25)</td>
</tr>
<tr>
<td><code>captureOutput</code></td>
<td>No</td>
<td>Opt in to durable retrieval of a single-shot result (default <code>false</code>; max 1,048,576 UTF-8 bytes)</td>
</tr>
</tbody></table>
<p><strong>Optional header:</strong> <code>Idempotency-Key</code> (1-128 characters; see the idempotency contract below).</p>
<p><strong>Response:</strong> <code>201 Created</code></p>
<pre><code class="language-json">{ &quot;task_id&quot;: &quot;a1b2c3d4-e5f6-...&quot;, &quot;status&quot;: &quot;QUEUED&quot; }
</code></pre>
<table>
<thead>
<tr>
<th>Status</th>
<th>Meaning</th>
</tr>
</thead>
<tbody><tr>
<td><code>400</code></td>
<td>Body is not valid JSON</td>
</tr>
<tr>
<td><code>400</code></td>
<td><code>Idempotency-Key</code> is not 1-128 URL-safe ASCII characters</td>
</tr>
<tr>
<td><code>409</code></td>
<td>A live <code>Idempotency-Key</code> was reused for a different operation or canonical request</td>
</tr>
<tr>
<td><code>422</code></td>
<td><code>command</code> is <code>execute</code> but the project has no completed <code>plan</code> task</td>
</tr>
<tr>
<td><code>429</code></td>
<td>The queue is full (<code>queueCap</code>). Transient: honour the <code>Retry-After</code> header and retry later</td>
</tr>
</tbody></table>
<h4 id="idempotent-submission-and-promotion">Idempotent submission and promotion</h4>
<p><code>Idempotency-Key</code> is optional on <code>POST /api/tasks</code> and <code>POST /api/tasks/{id}/promote</code>. Keys must be 1-128
ASCII characters from <code>A-Z</code>, <code>a-z</code>, <code>0-9</code>, <code>.</code>, <code>_</code>, <code>~</code>, and <code>-</code>. Keys are scoped daemon-wide across both
operations; reusing a live key for a different operation or request returns <code>409 Conflict</code>.</p>
<p>The request fingerprint is SHA-256 over stable JSON for the operation and its canonical request. Submit
canonicalization uses the task input fields that affect the submitted task, resolves <code>projectPath</code> to its
clean absolute path, treats an omitted <code>command</code> as <code>auto</code>, and treats omitted and empty arrays alike.
Generated task IDs and timestamps are excluded.</p>
<ul>
<li>A first keyed submit returns <code>201 Created</code>; a same-key, same-request replay returns <code>200 OK</code> with the
original <code>task_id</code> and <code>QUEUED</code> response. A key with different content returns <code>409</code>.</li>
<li>A keyed promotion returns <code>200 OK</code>; repeating it with the same key returns the original promotion result,
even after the task has left its original status. A conflicting use of the key returns <code>409</code>.</li>
<li>Requests without a key retain the existing response and behavior.</li>
<li><code>GET /api/tasks/by-key/{key}</code> returns the corresponding task (<code>200</code>) or <code>404</code> when the key is unknown,
expired, or its task no longer exists. Invalid keys return <code>400</code>.</li>
</ul>
<p>Keys are retained for 7 days by default. Set <code>NEXUS_IDEMPOTENCY_RETENTION</code> to a positive Go duration
(for example <code>168h</code>) to change the window. Expired keys are deleted at startup and lazily during keyed
operations/lookups; after expiry the key is treated as unused and lookup returns <code>404</code>.</p>
<h4 id="agentic-tasks">Agentic tasks</h4>
<p>With <code>&quot;agentic&quot;: true</code> the model no longer answers once and has the answer written to
<code>targetFile</code>. Instead it works over several turns, replying each time with fenced
<code>\`\`\`nexus-tool</code> blocks holding one JSON call each, and the daemon answers with the results:</p>
<table>
<thead>
<tr>
<th>Tool</th>
<th>Arguments</th>
<th>Effect</th>
</tr>
</thead>
<tbody><tr>
<td><code>read_file</code></td>
<td><code>path</code></td>
<td>Returns the file (truncated to 16 KiB)</td>
</tr>
<tr>
<td><code>write_file</code></td>
<td><code>path</code>, <code>content</code></td>
<td>Creates or replaces a whole file</td>
</tr>
<tr>
<td><code>edit_file</code></td>
<td><code>path</code>, <code>old</code>, <code>new</code></td>
<td>Replaces the single exact occurrence of <code>old</code>; refused when <code>old</code> is missing or occurs more than once</td>
</tr>
<tr>
<td><code>list_dir</code></td>
<td><code>path</code></td>
<td>Lists entries in a directory under <code>projectPath</code> (empty path for project root)</td>
</tr>
<tr>
<td><code>search_files</code></td>
<td><code>query</code></td>
<td>Case-insensitive search across filenames and file contents inside <code>projectPath</code></td>
</tr>
<tr>
<td><code>verify</code></td>
<td>none</td>
<td>Runs the task&#39;s <code>verificationCommand</code></td>
</tr>
<tr>
<td><code>finish</code></td>
<td><code>summary</code></td>
<td>Ends the task; refused while the verification command still fails</td>
</tr>
</tbody></table>
<p>Safety: all file access is confined to <code>projectPath</code> (absolute paths, <code>..</code> and symlinks
that leave the project are rejected, and the model is told so). There is no tool that runs
an arbitrary command; only the <code>verificationCommand</code> the task was submitted with can run.
At most 8 calls of one reply are executed, the loop stops after <code>maxAgentTurns</code> turns
(status <code>FAILED</code>), the transcript must fit the provider&#39;s context window (otherwise
<code>TOO_LARGE</code>, or the next provider in the chain is used), and <code>DELETE /api/tasks/{id}</code>
aborts a turn that is in flight. A task re-queued by a daemon restart starts again from
the first turn; files already written remain.</p>
<hr>
<h3 id="list-tasks">List Tasks</h3>
<pre><code>GET /api/tasks
</code></pre>
<p>Returns all pending (QUEUED or PROCESSING) tasks.</p>
<p><strong>Response:</strong> <code>200 OK</code></p>
<pre><code class="language-json">[
  {
    &quot;id&quot;: &quot;...&quot;,
    &quot;status&quot;: &quot;QUEUED&quot;,
    ...
  }
]
</code></pre>
<hr>
<h3 id="get-task">Get Task</h3>
<pre><code>GET /api/tasks/{id}
</code></pre>
<p>Retrieve a single task by ID.</p>
<p><strong>Response:</strong> <code>200 OK</code> or <code>404 Not Found</code></p>
<pre><code class="language-json">{
  &quot;id&quot;: &quot;a1b2c3d4-...&quot;,
  &quot;status&quot;: &quot;COMPLETED&quot;,
  &quot;logs&quot;: &quot;completed via Ollama at ...&quot;
}
</code></pre>
<h3 id="get-task-by-idempotency-key">Get Task by Idempotency Key</h3>
<pre><code>GET /api/tasks/by-key/{key}
</code></pre>
<p>Resolve a keyed submit or promotion after a caller loses the original response. Returns the current task
with <code>200 OK</code>; returns <code>404 Not Found</code> for an unknown or expired key. MCP clients use the equivalent
<code>get_task_by_key</code> tool with an <code>idempotencyKey</code> argument.</p>
<h3 id="promote-task">Promote Task</h3>
<pre><code>POST /api/tasks/{id}/promote
</code></pre>
<p>Optionally send <code>Idempotency-Key</code> to make retries safe. Both the initial promotion and an exact replay
return <code>200 OK</code>; reusing the key for another operation, task ID, or request returns <code>409 Conflict</code>. A task that
cannot be queued (not a draft, backlog, failed or cancelled task) returns <code>409 Conflict</code>. Without a key a repeated
promotion is therefore refused: read the task. See <a href="task-lifecycle.md">task lifecycle and retry safety</a>.</p>
<hr>
<p>Task reads and lists contain task fields and operational logs, not captured result content.</p>
<hr>
<h3 id="get-captured-task-output">Get Captured Task Output</h3>
<pre><code>GET /api/tasks/{id}/output
</code></pre>
<p>Returns the immutable, versioned output snapshot only when the task was submitted with
<code>&quot;captureOutput&quot;: true</code> and reached <code>COMPLETED</code>. The endpoint accepts no body and never reads a
client-supplied path.</p>
<pre><code class="language-json">{
  &quot;taskId&quot;: &quot;a1b2c3d4-...&quot;,
  &quot;version&quot;: 1,
  &quot;byteLength&quot;: 34,
  &quot;sha256&quot;: &quot;&lt;lowercase SHA-256 hex&gt;&quot;,
  &quot;capturedAt&quot;: &quot;2026-12-04T14:30:00Z&quot;,
  &quot;content&quot;: &quot;package main\\nfunc Answer() {}\\n&quot;
}
</code></pre>
<p><code>content</code> is the exact UTF-8 string produced by Nexus&#39;s code-fence extraction for the final successful
single-shot generation, including a successful verification correction when one was needed. It is the
same value written to <code>targetFile</code>; without a target file the same extraction is used as the result.
Retrieval makes no model call. Agentic tasks (including no-target tasks automatically routed to agentic
execution for verification) cannot request capture. Captured tasks are executed by Nexus&#39;s single-shot
worker and cannot be claimed by an external AI session, because external status reports do not supply a
result payload.</p>
<p>The maximum is <strong>1,048,576 UTF-8 bytes</strong>, not characters. Content at the limit succeeds; content above
the limit or invalid UTF-8 fails the task without truncation or a successful output snapshot. Snapshot
insertion and the task&#39;s <code>COMPLETED</code> status are committed in one SQLite transaction. If a daemon stops
before that transaction, no output is exposed; a task left <code>PROCESSING</code> is re-queued by startup recovery
and may execute again. Once committed, the snapshot survives restart and later workspace edits or file
deletion. Legacy tasks and tasks submitted without capture return no output; the endpoint never falls
back to logs, SSE chunks or workspace files.</p>
<table>
<thead>
<tr>
<th>HTTP</th>
<th><code>code</code></th>
<th>Meaning</th>
</tr>
</thead>
<tbody><tr>
<td><code>404</code></td>
<td><code>task_not_found</code></td>
<td>No task has this ID</td>
</tr>
<tr>
<td><code>404</code></td>
<td><code>output_unavailable</code></td>
<td>Capture was not requested or no durable snapshot exists</td>
</tr>
<tr>
<td><code>409</code></td>
<td><code>task_not_terminal</code></td>
<td>The task has not reached a terminal state</td>
</tr>
<tr>
<td><code>409</code></td>
<td><code>task_failed</code></td>
<td>The task failed (including output-size or write/persistence failure)</td>
</tr>
<tr>
<td><code>409</code></td>
<td><code>task_cancelled</code></td>
<td>The task was cancelled</td>
</tr>
<tr>
<td><code>500</code></td>
<td><code>output_storage_failure</code></td>
<td>The snapshot could not be read or verified</td>
</tr>
</tbody></table>
<p>Captured content may contain secrets or other sensitive generated material. Treat it as protected data:
the configured <code>NEXUS_API_TOKEN</code> is a daemon-wide credential, not project-level authorization or tenant
isolation. Keep the daemon network-restricted, use the existing Origin/Host guards, and secure database
files and backups. Snapshots have no automatic TTL or task-output delete endpoint; they remain until the
task/database is administratively deleted (task deletion cascades to its snapshot).</p>
<hr>
<h3 id="cancel-task">Cancel Task</h3>
<pre><code>DELETE /api/tasks/{id}
</code></pre>
<p>Cancel a task. Which states can be cancelled:</p>
<table>
<thead>
<tr>
<th>Task status</th>
<th>What happens</th>
</tr>
</thead>
<tbody><tr>
<td><code>QUEUED</code>, <code>WAITING</code>, <code>DRAFT</code>, <code>BACKLOG</code>, <code>NO_PROVIDER</code></td>
<td>Moved to <code>CANCELLED</code> immediately.</td>
</tr>
<tr>
<td><code>PROCESSING</code> (running in this daemon)</td>
<td>The in-flight provider request is <strong>aborted</strong>; the task becomes <code>CANCELLED</code> a moment later (watch the <code>task.cancelled</code> event). It is not retried and does not fall back to another provider.</td>
</tr>
<tr>
<td><code>PROCESSING</code> (claimed by an external agent)</td>
<td>Taken off the board as <code>CANCELLED</code>; the external agent cannot be interrupted.</td>
</tr>
<tr>
<td><code>COMPLETED</code>, <code>FAILED</code>, <code>CANCELLED</code>, <code>TOO_LARGE</code></td>
<td>Not cancellable.</td>
</tr>
</tbody></table>
<p>When the daemon shuts down, a task that was running goes back to <code>QUEUED</code> (it is not marked failed).</p>
<p><strong>Response:</strong> <code>204 No Content</code> on success, <code>404 Not Found</code> if the task doesn&#39;t exist, <code>409 Conflict</code> if its status cannot be cancelled.
Cancelling a task that is already <code>CANCELLED</code> answers <code>204</code> again, so a repeat after a lost response is safe. For a
running task <code>204</code> means the cancel was <strong>accepted</strong>; read the task for the outcome (see
<a href="task-lifecycle.md">task lifecycle</a>).</p>
<hr>
<h3 id="list-providers">List Providers</h3>
<pre><code>GET /api/providers
</code></pre>
<p>Returns all registered LLM providers with their liveness status.</p>
<p><strong>Response:</strong> <code>200 OK</code></p>
<pre><code class="language-json">[
  {
    &quot;name&quot;: &quot;LM Studio&quot;,
    &quot;active&quot;: true,
    &quot;activeModel&quot;: &quot;codellama&quot;,
    &quot;models&quot;: [&quot;codellama&quot;, &quot;deepseek-coder&quot;]
  },
  {
    &quot;name&quot;: &quot;Anthropic&quot;,
    &quot;active&quot;: true,
    &quot;rateLimited&quot;: true,
    &quot;rateLimitedUntil&quot;: &quot;2026-10-16T14:00:00Z&quot;,
    &quot;cooldownReason&quot;: &quot;Anthropic: rate limited (429)&quot;
  },
  {
    &quot;name&quot;: &quot;Ollama&quot;,
    &quot;active&quot;: false
  }
]
</code></pre>
<p><code>quota</code> is the plan&#39;s own reading of its allowance where the provider&#39;s client reports it (today the
Claude command-line tool): <code>window</code> (<code>five_hour</code>, <code>seven_day</code>), <code>utilization</code> (share used, 0 to 1),
<code>resetsAt</code>, <code>status</code>. It disappears once its window has reset. Routing tries a provider at or above the
project policy&#39;s <code>quotaThreshold</code> (default 0.9) after the others.</p>
<p><code>rateLimited</code> is true while a provider cools down after a rate limit (HTTP 429), an exhausted quota (402,
or a 429 that says so) or an overload (503, 529). The engine skips it until <code>rateLimitedUntil</code>: the time the
provider gave in <code>Retry-After</code>, or a default (60 s rate limit, 30 s overload, 1 h quota). The cooldown is
per provider and model and is cleared by the next successful call.</p>
<hr>
<h3 id="usage-ledger">Usage ledger</h3>
<pre><code>GET /api/usage?since=24h
GET /api/usage?since=24h&amp;projectPath=/path/to/project
</code></pre>
<p>Tokens and cost the models consumed, added up per provider, model and role. Every successful model call
whose provider reports its usage (Anthropic, Gemini, OpenAI-compatible, Ollama, and <code>claude</code> in
<code>stream-json</code> mode) is one record. <code>since</code> is a duration back from now (<code>90m</code>, <code>24h</code>, <code>7d</code>), an RFC 3339
time, or <code>all</code>; the default is 24 hours. <code>projectPath</code> optionally filters usage to a specific project repository. Largest consumers come first. <code>503</code> when the daemon has no ledger,
<code>400</code> for a bad <code>since</code>. The same data is the MCP tool <code>get_usage</code> and <code>nexus-cli usage --since 7d</code>.</p>
<p><strong>Response:</strong> <code>200 OK</code></p>
<pre><code class="language-json">{
  &quot;since&quot;: &quot;2026-10-15T12:00:00Z&quot;,
  &quot;totals&quot;: {
    &quot;provider&quot;: &quot;&quot;,
    &quot;calls&quot;: 3,
    &quot;inputTokens&quot;: 350,
    &quot;outputTokens&quot;: 125,
    &quot;cachedTokens&quot;: 30,
    &quot;costUSD&quot;: 0.75
  },
  &quot;usage&quot;: [
    {
      &quot;provider&quot;: &quot;Anthropic&quot;,
      &quot;model&quot;: &quot;claude-opus-5-5&quot;,
      &quot;role&quot;: &quot;architect&quot;,
      &quot;calls&quot;: 2,
      &quot;inputTokens&quot;: 300,
      &quot;outputTokens&quot;: 120,
      &quot;cachedTokens&quot;: 30,
      &quot;costUSD&quot;: 0.75
    }
  ]
}
</code></pre>
<hr>
<h3 id="routing-preview">Routing preview</h3>
<pre><code>GET /api/routing?projectPath=/abs/project&amp;role=coder
</code></pre>
<p>How the daemon would order the candidate providers for a task of <code>role</code> in the project right now, without
running anything (a provider over its daily <code>budgets</code> entry is put on cooldown, as the next task would do): the project&#39;s model ladder for the role (<code>ladder</code> in <code>.nexus/policy.json</code>, cheapest
first), the order after the ladder, the cooldowns after limits and the plan quota readings
(<code>quotaThreshold</code>), each provider with its <code>rung</code> (<code>-1</code> when the ladder does not list it), <code>coolingUntil</code>
and <code>utilization</code>. <code>400</code> without <code>projectPath</code>, <code>503</code> when no provider is available. The same data is the
MCP tool <code>get_routing</code> and <code>nexus-cli routing --project P --role coder</code>.</p>
<hr>
<h3 id="project-policy">Project policy</h3>
<pre><code>GET /api/policy?projectPath=/abs/project
PUT /api/policy?projectPath=/abs/project
</code></pre>
<p>Reads and writes the project&#39;s <code>.nexus/policy.json</code>: the model <code>ladder</code> per role, the daily token <code>budgets</code>
per provider, <code>quotaThreshold</code>, <code>contextBudget</code>, <code>historyBudget</code>, and the rest of the file (<code>verify</code>, <code>rules</code>,
<code>maxFileLines</code>, <code>testsFirst</code>, <code>remember</code>, <code>planFiles</code>; see <a href="rulebased-workflow.md">rulebased-workflow.md</a>).
<code>GET</code> answers <code>{&quot;found&quot;: bool, &quot;policy&quot;: {...}}</code> (<code>found</code> is false when the project has no file yet).
<code>PUT</code> takes the whole policy as the body, validates it and replaces the file (written atomically; a symbolic
link at that place is replaced, not followed); unknown fields and invalid values give <code>400</code> and leave the
file as it was. The daemon reads the file on every task, so a change applies to the next one, and a task
waiting for a budget that was raised starts again. <code>400</code> without <code>projectPath</code> or when it is not an absolute
path of a directory, <code>503</code> when the backend has no policy management. The policy is not an MCP tool:
agents read its effect through <code>get_routing</code> and <code>get_usage</code>. The same data is <code>nexus-cli policy show --project P</code>
and <code>nexus-cli policy set --project P --budget &quot;Claude=300000&quot; --ladder coder=Ollama/*,Anthropic/claude-sonnet*</code>,
and the <strong>Project policy</strong> card of the Providers view.</p>
<hr>
<h3 id="register-provider">Register Provider</h3>
<pre><code>POST /api/providers
</code></pre>
<p>Dynamically register a new cloud LLM provider.</p>
<p><strong>Request Body:</strong></p>
<pre><code class="language-json">{
  &quot;name&quot;: &quot;My OpenAI&quot;,
  &quot;kind&quot;: &quot;openaicompat&quot;,
  &quot;baseURL&quot;: &quot;https://api.openai.com/v1&quot;,
  &quot;apiKey&quot;: &quot;sk-...&quot;,
  &quot;model&quot;: &quot;gpt-4o-mini&quot;
}
</code></pre>
<table>
<thead>
<tr>
<th>Field</th>
<th>Required</th>
<th>Description</th>
</tr>
</thead>
<tbody><tr>
<td><code>name</code></td>
<td>Yes</td>
<td>Display name for the provider</td>
</tr>
<tr>
<td><code>kind</code></td>
<td>Yes</td>
<td>Provider type: <code>lmstudio</code>, <code>ollama</code>, <code>openaicompat</code>, <code>anthropic</code>, <code>gemini</code>, <code>localai</code>, <code>vllm</code>, <code>textgenui</code>, <code>cli</code></td>
</tr>
<tr>
<td><code>baseURL</code></td>
<td>Yes</td>
<td>API endpoint URL</td>
</tr>
<tr>
<td><code>apiKey</code></td>
<td>Depends</td>
<td>Required for cloud providers</td>
</tr>
<tr>
<td><code>model</code></td>
<td>No</td>
<td>Default model to use</td>
</tr>
</tbody></table>
<p><strong>Response:</strong> <code>201 Created</code> with the name and kind that were registered:</p>
<pre><code class="language-json">{ &quot;name&quot;: &quot;My OpenAI&quot;, &quot;kind&quot;: &quot;openaicompat&quot; }
</code></pre>
<p>This is not the status record that <code>GET /api/providers</code> returns (no <code>active</code>, no <code>models</code>): decode it as <code>{name, kind}</code>. An unknown kind answers <code>422</code>.</p>
<hr>
<h3 id="remove-provider">Remove Provider</h3>
<pre><code>DELETE /api/providers/{name}
</code></pre>
<p>Deregister a provider by name.</p>
<p><strong>Response:</strong> <code>204 No Content</code> or <code>404 Not Found</code></p>
<hr>
<h3 id="get-provider-models">Get Provider Models</h3>
<pre><code>GET /api/providers/{name}/models
</code></pre>
<p>List available models from a specific provider.</p>
<p><strong>Response:</strong> <code>200 OK</code></p>
<pre><code class="language-json">[&quot;codellama&quot;, &quot;deepseek-coder&quot;, &quot;llama3&quot;]
</code></pre>
<hr>
<h3 id="sse-event-stream">SSE Event Stream</h3>
<pre><code>GET /api/events
GET /api/events/latest
</code></pre>
<p>Server-Sent Events stream for real-time updates. Frames carry a JSON object whose <code>type</code> field says what
happened. Status frames also carry a numeric SSE <code>id:</code> and JSON <code>id</code>; <code>log</code> and <code>replay-gap</code> use named
SSE events.
The first frame is <code>{&quot;type&quot;:&quot;connected&quot;}</code>.</p>
<p><code>GET /api/events/latest</code> returns <code>{&quot;id&quot;: N}</code> (zero before the first status event).
Use <code>?since=N</code> or <code>Last-Event-ID: N</code> to replay retained status notifications after N, in order,
before following live events; the header takes precedence. Invalid cursors return 400.
Successful metadata edits retain the existing status-type notification and receive a replay ID.
An <code>event: replay-gap</code> means history was discarded; reconcile via <code>GET /api/tasks/{id}</code>.
The bounded retention, delivery guarantees and configuration are described in
<a href="streaming.md#replaying-task-statuses">streaming.md</a>.</p>
<p><strong>Task events</strong> (<code>{&quot;type&quot;: &quot;...&quot;, &quot;taskId&quot;: &quot;...&quot;, &quot;status&quot;: &quot;...&quot;}</code>):</p>
<table>
<thead>
<tr>
<th><code>type</code></th>
<th>Description</th>
</tr>
</thead>
<tbody><tr>
<td><code>task.queued</code></td>
<td>Task was added to the queue</td>
</tr>
<tr>
<td><code>task.processing</code></td>
<td>Task is being processed by an LLM</td>
</tr>
<tr>
<td><code>task.completed</code></td>
<td>Task completed successfully</td>
</tr>
<tr>
<td><code>task.failed</code></td>
<td>Task processing failed</td>
</tr>
<tr>
<td><code>task.cancelled</code></td>
<td>Task was cancelled (also after aborting a running one)</td>
</tr>
<tr>
<td><code>task.too_large</code></td>
<td>Task exceeded the context window</td>
</tr>
<tr>
<td><code>task.no_provider</code></td>
<td>No provider available for the task</td>
</tr>
<tr>
<td><code>task.waiting</code></td>
<td>Every provider is cooling down: the task waits (<code>waitUntil</code>)</td>
</tr>
<tr>
<td><code>task.chunk</code></td>
<td>A piece of the reply (<code>text</code>) while the model writes it</td>
</tr>
<tr>
<td><code>task.restart</code></td>
<td>The attempt starts over (a fallback or a correction): clear the buffer</td>
</tr>
<tr>
<td><code>task.draft</code></td>
<td>A draft was created</td>
</tr>
<tr>
<td><code>task.backlog</code></td>
<td>A task was moved to the backlog</td>
</tr>
<tr>
<td><code>task.updated</code></td>
<td>Non-status update notification (when used; not replayed)</td>
</tr>
<tr>
<td><code>task.status</code></td>
<td>A foreign database writer stored an unrecognized status value</td>
</tr>
</tbody></table>
<p><strong>Other events:</strong></p>
<table>
<thead>
<tr>
<th><code>type</code></th>
<th>Payload</th>
<th>Description</th>
</tr>
</thead>
<tbody><tr>
<td><code>ai_session_changed</code></td>
<td><code>aiSessionId</code>, <code>status</code>, <code>timestamp</code></td>
<td>A session registered, heartbeated or went idle</td>
</tr>
<tr>
<td><code>ai_session_terminated</code></td>
<td><code>aiSessionId</code>, <code>status</code>, <code>timestamp</code></td>
<td>A session was terminated</td>
</tr>
<tr>
<td><code>ai_activity_new</code></td>
<td><code>activity</code> (an AI activity record)</td>
<td>A new agent activity was observed</td>
</tr>
<tr>
<td><code>provider_discovered</code></td>
<td><code>count</code></td>
<td>A provider scan finished (refresh your list)</td>
</tr>
</tbody></table>
<p><strong>Log frames</strong> use a named event so they can be told apart:</p>
<pre><code>event: log
data: {&quot;timestamp&quot;:&quot;2026-01-01T12:00:00Z&quot;,&quot;level&quot;:&quot;info&quot;,&quot;source&quot;:&quot;httpapi&quot;,&quot;message&quot;:&quot;...&quot;}
</code></pre>
<p><strong>Frame format:</strong></p>
<pre><code>id: 42
data: {&quot;id&quot;:42,&quot;type&quot;:&quot;task.completed&quot;,&quot;taskId&quot;:&quot;abc-123&quot;,&quot;status&quot;:&quot;COMPLETED&quot;}
</code></pre>
<p>Slow clients are skipped rather than blocking the daemon. Cursor subscribers catch up from retained
status history; chunks and restarts remain lossy. After a replay gap, re-read task state.</p>
<hr>
<h3 id="health-check">Health Check</h3>
<pre><code>GET /api/health
</code></pre>
<p><strong>Response:</strong> <code>200 OK</code></p>
<pre><code class="language-json">{ &quot;status&quot;: &quot;ok&quot; }
</code></pre>
<hr>
<h3 id="capabilities">Capabilities</h3>
<pre><code>GET /api/capabilities[?clientContract=MAJOR.MINOR.PATCH]
</code></pre>
<p>Public, like the health check: a client can ask before it authenticates. It answers what this daemon is and what it can and cannot do, so a client discovers capabilities instead of assuming them.</p>
<p><strong>Response:</strong> <code>200 OK</code></p>
<pre><code class="language-json">{
  &quot;service&quot;: &quot;nexusOrchestrator&quot;,
  &quot;build&quot;: { &quot;version&quot;: &quot;0.16.0&quot;, &quot;commit&quot;: &quot;abc1234&quot;, &quot;buildDate&quot;: &quot;2026-12-06T10:00:00Z&quot; },
  &quot;apiVersion&quot;: &quot;1.0.0&quot;,
  &quot;auth&quot;: { &quot;active&quot;: &quot;bearer&quot;, &quot;modes&quot;: [&quot;none&quot;, &quot;bearer&quot;] },
  &quot;capabilities&quot;: [
    {
      &quot;name&quot;: &quot;idempotent-submit&quot;,
      &quot;supported&quot;: true,
      &quot;detail&quot;: &quot;Idempotency-Key header on REST submit and promote, ...&quot;
    },
    {
      &quot;name&quot;: &quot;per-client-identity&quot;,
      &quot;supported&quot;: false,
      &quot;detail&quot;: &quot;no service tokens are configured, so all callers share one token; ...&quot;
    }
  ],
  &quot;compatibility&quot;: { &quot;clientContract&quot;: &quot;1.0.0&quot;, &quot;compatible&quot;: true }
}
</code></pre>
<ul>
<li><code>apiVersion</code> is the version of the published contract (<code>docs/contract/</code>). A client built against another <strong>major</strong> version, or against a newer <strong>minor</strong> version than the daemon serves, is reported as <code>&quot;compatible&quot;: false</code> with a <code>reason</code>; the reply is still <code>200</code>, because the report is what was asked for. An older client of the same major always works.</li>
<li><code>compatibility</code> appears only when <code>clientContract</code> is sent.</li>
<li><code>auth.active</code> is <code>bearer</code> when an API token is set (environment or settings) and <code>none</code> otherwise.</li>
<li><code>per-client-identity</code> is <code>supported</code> only while <code>NEXUS_SERVICE_TOKENS</code> is set (<a href="scoped-access.md">scoped access</a>); <code>artifact-handoff</code> is always supported (<a href="artifact-handoff.md">artifact handoff</a>).</li>
<li>Capabilities the daemon does not offer are listed with <code>&quot;supported&quot;: false</code> and the reason. Names today: <code>idempotent-submit</code>, <code>event-replay</code>, <code>captured-output</code>, <code>task-claims</code>, <code>project-brain</code>, <code>workspaces</code>, <code>per-client-identity</code>, <code>artifact-handoff</code>.</li>
<li>The same report is the MCP tool <code>get_capabilities</code>, <code>nexus capabilities</code> on the CLI, and <code>GetCapabilities</code> in the desktop app.</li>
</ul>
<h3 id="operations">Operations</h3>
<p><code>GET /api/ops[?projectPath=…]</code> (scope <code>read</code>) is the operator&#39;s view of the daemon. It always answers <code>200</code>: read <code>ready</code> and <code>services</code> in the body, because &quot;the store is down&quot; is a result, not a failure of the request. <code>nexus ops</code> exits non-zero when <code>ready</code> is false.</p>
<table>
<thead>
<tr>
<th>Field</th>
<th>Meaning</th>
</tr>
</thead>
<tbody><tr>
<td><code>ready</code>, <code>services[]</code></td>
<td><code>store</code>, <code>providers</code> (at least one can take work), <code>ledger</code>, and with <code>projectPath</code> <code>brain</code>; each <code>{name, ready, detail}</code></td>
</tr>
<tr>
<td><code>backlog</code></td>
<td>Task count per status</td>
</tr>
<tr>
<td><code>errors</code></td>
<td><code>failed</code> count and the last five failures: task ID, project, time, and the last log line with secrets removed and cut to 160 characters</td>
</tr>
<tr>
<td><code>routing</code></td>
<td>Providers, how many can take work, how many are rate limited, and the names that cannot</td>
</tr>
<tr>
<td><code>cost</code></td>
<td>Calls, tokens and cost of the last 24 hours from the usage ledger</td>
</tr>
<tr>
<td><code>ingestion</code></td>
<td>With <code>projectPath</code>: the project&#39;s brain status</td>
</tr>
</tbody></table>
<p>It carries no prompts, file contents or secrets. The same report is the MCP tool <code>get_operations</code> and <code>nexus ops</code>.</p>
<p><strong>Correlation IDs.</strong> Every response has an <code>X-Request-ID</code> header. Send your own (letters, digits, <code>.</code>, <code>_</code>, <code>-</code>, up to 64 characters) to tie the daemon&#39;s log line to yours; anything else is replaced by a generated ID. The access log writes the method, <strong>path only</strong> (never the query string), status and that ID.</p>
<h3 id="ingest-project-knowledge">Ingest Project Knowledge</h3>
<pre><code>POST /api/brain/ingest
</code></pre>
<p>Parses and ingests a markdown file into the project context brain.</p>
<p><strong>Request Body:</strong></p>
<pre><code class="language-json">{
  &quot;projectPath&quot;: &quot;/path/to/project&quot;,
  &quot;filePath&quot;: &quot;CLAUDE.md&quot;
}
</code></pre>
<p><code>filePath</code> is resolved relative to <code>projectPath</code> when it is not absolute. Because the daemon reads the file
on the caller&#39;s behalf, the request is confined (the same rules apply to the MCP <code>ingest</code> tool, the CLI, and
the desktop app):</p>
<ul>
<li>the file, <strong>after resolving symlinks</strong>, must be inside <code>projectPath</code> (a symlink that points out is refused);</li>
<li>it must be a regular file of at most <strong>1 MiB</strong>;</li>
<li>anything below <code>.ssh</code>, <code>.gnupg</code>, <code>.aws</code>, <code>.kube</code>, <code>.azure</code>, <code>.docker</code> or <code>.git</code>, and files named <code>.env*</code>,
<code>.netrc</code>, <code>.npmrc</code>, <code>id_rsa</code> or <code>id_ed25519</code> are refused even inside the project;</li>
<li><code>projectPath</code> must be an existing directory other than the filesystem root;</li>
<li>to ingest shared templates that live elsewhere, list their directories in <code>NEXUS_INGEST_ALLOWED_DIRS</code>
(separated like <code>PATH</code>).</li>
</ul>
<p><strong>Response:</strong> <code>200 OK</code></p>
<pre><code class="language-json">{
  &quot;ingestedSections&quot;: 5
}
</code></pre>
<p><strong>Errors:</strong> <code>403</code> when the path is refused (<code>{&quot;error&quot;: &quot;path not allowed: … is outside the project&quot;}</code>), <code>404</code>
when the file does not exist, <code>400</code> when <code>projectPath</code> or <code>filePath</code> is missing.</p>
<hr>
<h3 id="store-one-knowledge-entry">Store One Knowledge Entry</h3>
<pre><code>POST /api/brain/knowledge
</code></pre>
<p>Stores a single knowledge entry sent as JSON, without a file: a lesson learned, a convention, a glossary term.</p>
<p><strong>Request Body:</strong></p>
<pre><code class="language-json">{
  &quot;projectPath&quot;: &quot;/path/to/project&quot;,
  &quot;kind&quot;: &quot;learning&quot;,
  &quot;topic&quot;: &quot;Quota&quot;,
  &quot;content&quot;: &quot;A 429 puts the provider on cooldown until its reset.&quot;,
  &quot;source&quot;: &quot;agent&quot;
}
</code></pre>
<p><code>kind</code> is one of <code>architecture</code>, <code>convention</code>, <code>file_map</code>, <code>learning</code>, <code>glossary</code>, <code>task_summary</code>. <code>projectPath</code>,
<code>kind</code>, <code>topic</code> and <code>content</code> are required. The entry gets an id, a token count and timestamps.</p>
<p><strong>Response:</strong> <code>201 Created</code> with the stored entry. <strong>Errors:</strong> <code>400</code> for a missing field or an unknown kind, <code>413</code>
when <code>content</code> is larger than 1 MiB.</p>
<hr>
<h3 id="ingest-uploaded-content">Ingest Uploaded Content</h3>
<pre><code>POST /api/brain/ingest-content
</code></pre>
<p>Ingests markdown sent in the request instead of read from disk. This is what the dashboard and the desktop
app use for &quot;Ingest File…&quot;: a browser file has no path the daemon could read, so its content is uploaded.
Nothing is read from the daemon&#39;s filesystem, so no path rules apply; the size limit does.</p>
<p><strong>Request Body:</strong></p>
<pre><code class="language-json">{
  &quot;projectPath&quot;: &quot;/path/to/project&quot;,
  &quot;name&quot;: &quot;notes.md&quot;,
  &quot;content&quot;: &quot;# Notes\\n\\n## Architecture\\n...&quot;
}
</code></pre>
<p><code>name</code> is only a label (stored as the source <code>upload:notes.md</code>; any directory part is dropped). <code>content</code>
is parsed like a <code>CLAUDE.md</code>: each <code>## </code> section becomes a knowledge entry.</p>
<p><strong>Response:</strong> <code>200 OK</code> with <code>{&quot;ingestedSections&quot;: 3}</code>.</p>
<p><strong>Errors:</strong> <code>400</code> when <code>projectPath</code> or <code>content</code> is missing, <code>413</code> when <code>content</code> is larger than 1 MiB, <code>501</code>
when the running brain service cannot ingest uploads.</p>
<hr>
<h3 id="get-brain-status">Get Brain Status</h3>
<pre><code>GET /api/brain/status?projectPath=/path/to/project
</code></pre>
<p>Returns the context token size, entry count, and initialization state.</p>
<p><strong>Response:</strong> <code>200 OK</code></p>
<pre><code class="language-json">{
  &quot;projectPath&quot;: &quot;/path/to/project&quot;,
  &quot;initialized&quot;: true,
  &quot;entryCount&quot;: 12,
  &quot;kindCounts&quot;: { &quot;feature&quot;: 8, &quot;architecture&quot;: 4 },
  &quot;totalTokens&quot;: 850
}
</code></pre>
<hr>
<h3 id="get-project-context">Get Project Context</h3>
<pre><code>POST /api/brain/context
</code></pre>
<p>Aggregates the top-level macro context for LLM system prompts.</p>
<p><strong>Request Body:</strong></p>
<pre><code class="language-json">{
  &quot;projectPath&quot;: &quot;/path/to/project&quot;,
  &quot;maxTokens&quot;: 400
}
</code></pre>
<p><strong>Response:</strong> <code>200 OK</code></p>
<pre><code class="language-json">{
  &quot;projectPath&quot;: &quot;/path/to/project&quot;,
  &quot;sections&quot;: [{ &quot;kind&quot;: &quot;architecture&quot;, &quot;topic&quot;: &quot;Layers&quot;, &quot;content&quot;: &quot;...&quot;, &quot;tokens&quot;: 120 }],
  &quot;suggestedFiles&quot;: [&quot;internal/core/services/orchestrator.go&quot;],
  &quot;tokensUsed&quot;: 380,
  &quot;tokenBudget&quot;: 400,
  &quot;truncated&quot;: false
}
</code></pre>
<hr>
<h3 id="search-knowledge">Search Knowledge</h3>
<pre><code>GET /api/brain/search?projectPath=/path/to/project&amp;q=auth&amp;limit=5
</code></pre>
<p>Performs natural-language tokenized BM25 search against the SQLite FTS5 index, combined with optional vector cosine similarity via Reciprocal Rank Fusion (RRF) when embeddings are enabled (<code>NEXUS_EMBEDDING_URL</code>). Set <code>projectPath=&quot;*&quot;</code> to search across all registered projects in the brain.</p>
<p><strong>Response:</strong> <code>200 OK</code></p>
<pre><code class="language-json">{
  &quot;results&quot;: [
    {
      &quot;kind&quot;: &quot;architecture&quot;,
      &quot;topic&quot;: &quot;Authentication Provider&quot;,
      &quot;content&quot;: &quot;...&quot;,
      &quot;tokens&quot;: 85,
      &quot;projectPath&quot;: &quot;/path/to/project&quot;
    }
  ]
}
</code></pre>
<p><code>limit</code> is the maximum number of results (default 5). If <code>projectPath</code> is <code>*</code>, results span all indexed projects and each section includes its originating <code>projectPath</code>.</p>
<hr>
<h3 id="get-focused-context">Get Focused Context</h3>
<pre><code>POST /api/brain/focused-context
</code></pre>
<p>Get focused context for a project (or across all projects when <code>projectPath</code> is <code>&quot;*&quot;</code>) based on a specific question. Returns context sections most relevant to the question, bounded by a token budget.</p>
<p><strong>Request Body:</strong></p>
<pre><code class="language-json">{
  &quot;projectPath&quot;: &quot;/path/to/project&quot;,
  &quot;question&quot;: &quot;How does authentication work?&quot;,
  &quot;maxTokens&quot;: 400
}
</code></pre>
<table>
<thead>
<tr>
<th>Field</th>
<th>Required</th>
<th>Description</th>
</tr>
</thead>
<tbody><tr>
<td><code>projectPath</code></td>
<td>Yes</td>
<td>Absolute path to the project directory</td>
</tr>
<tr>
<td><code>question</code></td>
<td>Yes</td>
<td>Question to focus the context retrieval around</td>
</tr>
<tr>
<td><code>maxTokens</code></td>
<td>No</td>
<td>Token budget for returned context (default 400)</td>
</tr>
</tbody></table>
<p><strong>Response:</strong> <code>200 OK</code></p>
<pre><code class="language-json">{
  &quot;projectPath&quot;: &quot;/path/to/project&quot;,
  &quot;sections&quot;: [...],
  &quot;tokensUsed&quot;: 390,
  &quot;tokenBudget&quot;: 400,
  &quot;truncated&quot;: false
}
</code></pre>
<hr>
<h3 id="initialize-knowledge-base">Initialize Knowledge Base</h3>
<pre><code>POST /api/brain/init
</code></pre>
<p>Auto-ingest CLAUDE.md and initialize a project&#39;s knowledge base. Discovers and ingests the project&#39;s CLAUDE.md automatically.</p>
<p><strong>Request Body:</strong></p>
<pre><code class="language-json">{
  &quot;projectPath&quot;: &quot;/path/to/project&quot;,
  &quot;claudeMDPath&quot;: &quot;/path/to/project/CLAUDE.md&quot;
}
</code></pre>
<table>
<thead>
<tr>
<th>Field</th>
<th>Required</th>
<th>Description</th>
</tr>
</thead>
<tbody><tr>
<td><code>projectPath</code></td>
<td>Yes</td>
<td>Absolute path to the project directory</td>
</tr>
<tr>
<td><code>claudeMDPath</code></td>
<td>No</td>
<td>Explicit path to CLAUDE.md (auto-discovered if omitted)</td>
</tr>
</tbody></table>
<p><strong>Response:</strong> <code>200 OK</code></p>
<pre><code class="language-json">{
  &quot;ingestedSections&quot;: 8
}
</code></pre>
<hr>
<h3 id="list-knowledge-entries">List Knowledge Entries</h3>
<pre><code>GET /api/brain/knowledge?projectPath=/path/to/project&amp;kind=architecture
</code></pre>
<p>List all knowledge entries for a project, with optional filtering by kind.</p>
<p><strong>Query Parameters:</strong></p>
<table>
<thead>
<tr>
<th>Parameter</th>
<th>Required</th>
<th>Description</th>
</tr>
</thead>
<tbody><tr>
<td><code>projectPath</code></td>
<td>Yes</td>
<td>Absolute path to the project directory</td>
</tr>
<tr>
<td><code>kind</code></td>
<td>No</td>
<td>Filter by knowledge kind (e.g. <code>feature</code>, <code>architecture</code>)</td>
</tr>
</tbody></table>
<p><strong>Response:</strong> <code>200 OK</code></p>
<pre><code class="language-json">[
  {
    &quot;id&quot;: &quot;1&quot;,
    &quot;title&quot;: &quot;Hexagonal Architecture&quot;,
    &quot;kind&quot;: &quot;architecture&quot;,
    &quot;source&quot;: &quot;CLAUDE.md&quot;,
    &quot;tokens&quot;: 120
  }
]
</code></pre>
<hr>
<h3 id="delete-knowledge-entry">Delete Knowledge Entry</h3>
<pre><code>DELETE /api/brain/knowledge/{id}
</code></pre>
<p>Delete a single knowledge entry by its ID.</p>
<p><strong>Response:</strong> <code>204 No Content</code> on success, <code>404 Not Found</code> if the entry does not exist.</p>
<hr>
<h3 id="get-file-map">Get File Map</h3>
<pre><code>GET /api/brain/file-map?projectPath=/path/to/project&amp;focusArea=authentication
</code></pre>
<p>Get file path map for a project, optionally filtered to a focus area.</p>
<p><strong>Query Parameters:</strong></p>
<table>
<thead>
<tr>
<th>Parameter</th>
<th>Required</th>
<th>Description</th>
</tr>
</thead>
<tbody><tr>
<td><code>projectPath</code></td>
<td>Yes</td>
<td>Absolute path to the project directory</td>
</tr>
<tr>
<td><code>focusArea</code></td>
<td>No</td>
<td>Narrow the map to files relevant to a focus area</td>
</tr>
</tbody></table>
<p><strong>Response:</strong> <code>200 OK</code></p>
<pre><code class="language-json">{
  &quot;projectPath&quot;: &quot;/path/to/project&quot;,
  &quot;files&quot;: [&quot;internal/auth/handler.go&quot;, &quot;internal/auth/service.go&quot;]
}
</code></pre>
<hr>
<h3 id="export-purge-and-refresh-knowledge">Export, Purge and Refresh Knowledge</h3>
<p>How long knowledge lives and where it came from: see <a href="knowledge-lifecycle.md">knowledge lifecycle</a>.</p>
<pre><code>GET /api/brain/export?projectPath=/path/to/project
</code></pre>
<p>Every entry of the project with its <code>source</code> (<code>file:&lt;path in the project&gt;</code>, <code>upload:&lt;name&gt;</code>, or none for a hand-written entry) and the sha256 <code>contentHash</code> of its content. Embeddings are not exported. <strong>Response:</strong> <code>200 OK</code> with <code>{version, projectPath, exportedAt, count, entries[]}</code>.</p>
<pre><code>POST /api/brain/knowledge/purge
{&quot;projectPath&quot;: &quot;/path/to/project&quot;, &quot;kind&quot;: &quot;learning&quot;, &quot;source&quot;: &quot;file:*&quot;, &quot;olderThanDays&quot;: 90}
</code></pre>
<p>Deletes the entries the filters select; every filter that is set must match. <code>source</code> matches exactly, or as a prefix when it ends in <code>*</code>. <code>{&quot;projectPath&quot;: &quot;...&quot;, &quot;all&quot;: true}</code> deletes the whole project&#39;s knowledge; <code>all</code> cannot be combined with a filter, and a purge with no filter and no <code>all</code> is refused with <code>400</code>. <strong>Response:</strong> <code>200 OK</code> with <code>{&quot;deleted&quot;: N}</code>.</p>
<pre><code>POST /api/brain/refresh
{&quot;projectPath&quot;: &quot;/path/to/project&quot;, &quot;dryRun&quot;: true}
</code></pre>
<p>Re-reads the files the project&#39;s knowledge came from. Each source is reported as <code>unchanged</code>, <code>changed</code>, <code>missing</code>, <code>failed</code> (with <code>error</code>) or <code>not-refreshable</code> (uploads and hand-written entries). Unless <code>dryRun</code>, changed files are applied: new sections are added, edited ones replaced, sections that left the file removed; a missing file keeps its entries. The report also says <code>hybridSearch</code> (an embedding provider is configured; without one search is BM25 only), <code>totalEntries</code>, <code>embeddedEntries</code> and <code>problems</code> (sources missing or failed). <strong>Response:</strong> <code>200 OK</code>; <code>400</code> for a request without a project.</p>
<hr>
<h3 id="backlog-and-planning">Backlog and planning</h3>
<table>
<thead>
<tr>
<th>Route</th>
<th>Purpose</th>
</tr>
</thead>
<tbody><tr>
<td><code>GET /api/tasks/all</code></td>
<td>Tasks newest first, drafts and cancelled ones included. Optional <code>projectPath</code>, <code>limit</code> (default 1000, at most 5000) and <code>offset</code>; the total is in the <code>X-Total-Count</code> header.</td>
</tr>
<tr>
<td><code>POST /api/tasks/draft</code></td>
<td>Create a backlog draft that does not enter the execution queue.</td>
</tr>
<tr>
<td><code>GET /api/tasks/backlog?projectPath=</code></td>
<td>Drafts and backlog items for a project, by priority.</td>
</tr>
<tr>
<td><code>POST /api/tasks/{id}/promote</code></td>
<td>Move a draft, backlog, failed or cancelled task into the active queue.</td>
</tr>
<tr>
<td><code>PUT /api/tasks/{id}</code></td>
<td>Update a task&#39;s instruction, priority, provider, tags or status.</td>
</tr>
</tbody></table>
<h3 id="provider-discovery-and-configuration">Provider discovery and configuration</h3>
<table>
<thead>
<tr>
<th>Route</th>
<th>Purpose</th>
</tr>
</thead>
<tbody><tr>
<td><code>GET /api/providers/discovered</code></td>
<td>Local and cloud backends found by the last scan.</td>
</tr>
<tr>
<td><code>POST /api/providers/discovered/scan</code></td>
<td>Run a fresh scan.</td>
</tr>
<tr>
<td><code>POST /api/providers/promote/{id}</code></td>
<td>Turn a discovered provider into an active backend.</td>
</tr>
<tr>
<td><code>GET /api/providers/config</code></td>
<td>Stored provider configurations.</td>
</tr>
<tr>
<td><code>POST /api/providers/config</code></td>
<td>Add a provider configuration (kind <code>lmstudio</code>, <code>ollama</code>, <code>openaicompat</code>, <code>anthropic</code>, <code>gemini</code>, <code>localai</code>, <code>vllm</code> or <code>cli</code>, see <a href="delegating-subscriptions.md">delegating-subscriptions.md</a>).</td>
</tr>
<tr>
<td><code>PUT /api/providers/config/{id}</code></td>
<td>Update a configuration.</td>
</tr>
<tr>
<td><code>DELETE /api/providers/config/{id}</code></td>
<td>Remove a configuration.</td>
</tr>
</tbody></table>
<h3 id="task-coordination-for-ai-agents">Task coordination (for AI agents)</h3>
<p>Agents that pull work from the queue instead of submitting it use these routes.
Each takes the agent&#39;s <code>sessionId</code> (see <em>AI sessions</em> below).</p>
<table>
<thead>
<tr>
<th>Route</th>
<th>Purpose</th>
</tr>
</thead>
<tbody><tr>
<td><code>POST /api/tasks/{id}/claim</code></td>
<td>Claim a queued task. Body <code>{&quot;sessionId&quot;}</code>. <code>404</code> when the task or session is unknown.</td>
</tr>
<tr>
<td><code>PUT /api/tasks/{id}/status</code></td>
<td>Report the outcome. Body <code>{&quot;sessionId&quot;,&quot;status&quot;,&quot;logs&quot;}</code> where <code>status</code> is <code>COMPLETED</code> or <code>FAILED</code>.</td>
</tr>
<tr>
<td><code>POST /api/tasks/{id}/heartbeat</code></td>
<td>Keep a claimed task alive. Body <code>{&quot;sessionId&quot;}</code> (<code>session_id</code> is accepted for older clients).</td>
</tr>
</tbody></table>
<h3 id="ai-sessions">AI sessions</h3>
<table>
<thead>
<tr>
<th>Route</th>
<th>Purpose</th>
</tr>
</thead>
<tbody><tr>
<td><code>POST /api/ai-sessions</code></td>
<td>Register an agent session (name, role, model, project). With <code>NEXUS_WORKSPACE_ROOTS</code> set, <code>projectPath</code> must be inside a root (<code>403</code> otherwise).</td>
</tr>
<tr>
<td><code>GET /api/ai-sessions</code></td>
<td>List registered sessions.</td>
</tr>
<tr>
<td><code>DELETE /api/ai-sessions</code></td>
<td>Purge sessions that are disconnected; returns <code>{&quot;deleted&quot;: n}</code>.</td>
</tr>
<tr>
<td><code>GET /api/ai-sessions/discovered</code></td>
<td>Agents found on this machine (Claude, Cursor, Copilot, ...) that are not registered yet.</td>
</tr>
<tr>
<td><code>PATCH /api/ai-sessions/{id}</code></td>
<td>Choose the provider and model that do a session&#39;s work. Body <code>{&quot;preferredProvider&quot;: &quot;...&quot;, &quot;preferredModel&quot;: &quot;...&quot;}</code>; both empty clears it. A task that carries the session&#39;s <code>aiSessionId</code> and names no provider runs on the choice; an explicit <code>providerName</code> on the task wins. <code>400</code> when the provider is not registered, <code>404</code> for an unknown session.</td>
</tr>
<tr>
<td><code>DELETE /api/ai-sessions/{id}</code></td>
<td>Deregister a session.</td>
</tr>
<tr>
<td><code>POST /api/ai-sessions/{id}/heartbeat</code></td>
<td>Keep a session alive; sessions silent for five minutes are marked disconnected.</td>
</tr>
<tr>
<td><code>POST /api/ai-sessions/{id}/terminate</code></td>
<td>Disconnect a session and stop its agent process when Nexus discovered it. Body <code>{&quot;force&quot;: true}</code> sends SIGKILL instead of SIGTERM.</td>
</tr>
<tr>
<td><code>GET /api/ai-sessions/{id}/tasks</code></td>
<td>Tasks assigned to a session.</td>
</tr>
<tr>
<td><code>POST /api/ai-sessions/{id}/delegate</code></td>
<td>Hand a session&#39;s work over to Nexus.</td>
</tr>
</tbody></table>
<h3 id="missions">Missions</h3>
<table>
<thead>
<tr>
<th>Route</th>
<th>Purpose</th>
</tr>
</thead>
<tbody><tr>
<td><code>GET /api/missions</code></td>
<td>The tasks being worked on now, the oldest first: <code>taskId</code>, <code>title</code>, <code>projectPath</code>, <code>provider</code>, <code>model</code>, <code>reason</code> (why that provider), <code>phase</code>, <code>turn</code>, <code>maxTurns</code>, <code>verify</code>, <code>verifyAttempt</code>, <code>step</code>, <code>lastActivityAt</code>, <code>tail</code> (last 20 output lines). Derived while a task runs, never stored. The SSE event <code>mission.progress</code> (<code>taskId</code>) says one changed.</td>
</tr>
</tbody></table>
<h3 id="logs-activity-and-plans">Logs, activity and plans</h3>
<table>
<thead>
<tr>
<th>Route</th>
<th>Purpose</th>
</tr>
</thead>
<tbody><tr>
<td><code>GET /api/logs</code></td>
<td>Recent daemon log lines (the same stream the SSE endpoint carries).</td>
</tr>
<tr>
<td><code>GET /api/activities</code></td>
<td>Agent activity records. Query <code>agent</code>, <code>since</code> (RFC 3339) and <code>limit</code>.</td>
</tr>
<tr>
<td><code>GET /api/activities/timeline</code></td>
<td>Activity grouped over time; <code>since</code> defaults to the last 24 hours.</td>
</tr>
<tr>
<td><code>GET /api/plans/discovered?projectPath=</code></td>
<td>Plan files (<code>PLAN-*.md</code>, <code>TASKS.md</code>, ...) discovered in a project.</td>
</tr>
<tr>
<td><code>POST /api/plans/discovered/scan?projectPath=</code></td>
<td>Rescan and return the discovered plan files.</td>
</tr>
<tr>
<td><code>GET /api/brain/onboarding?projectPath=</code></td>
<td>A compact orientation for an agent joining the project; <code>maxTokens</code> limits its size.</td>
</tr>
</tbody></table>
<h3 id="project-auto-mode">Project Auto-Mode</h3>
<p>Autonomous project loop (<code>syncing → planning → executing → verifying → repairing → learning → completed | failed | stopped</code>).</p>
<table>
<thead>
<tr>
<th>Route</th>
<th>Purpose</th>
</tr>
</thead>
<tbody><tr>
<td><code>POST /api/auto/start</code></td>
<td>Start an Auto-Mode run for <code>projectPath</code>. Optional <code>goal</code>, <code>maxTasks</code>, <code>maxRepairLoops</code>, <code>verificationCommand</code>, <code>providerName</code>, <code>modelId</code>.</td>
</tr>
<tr>
<td><code>GET /api/auto</code></td>
<td>List Auto-Mode runs (newest first). Optional <code>projectPath</code> query filter.</td>
</tr>
<tr>
<td><code>GET /api/auto/{id}</code></td>
<td>Fetch live status and progress for a single Auto-Mode run by ID.</td>
</tr>
<tr>
<td><code>POST /api/auto/{id}/stop</code></td>
<td>Request cooperative cancellation of an active Auto-Mode run.</td>
</tr>
</tbody></table>
<h3 id="dashboard">Dashboard</h3>
<pre><code>GET /ui
</code></pre>
<p>Serves the embedded web dashboard with real-time task monitoring, task submission form, and provider management.</p>
<hr>
<h3 id="openai-compatible-endpoint-v1">OpenAI-compatible endpoint (<code>/v1</code>)</h3>
<p>The daemon answers the OpenAI API on its REST port, so any tool that lets you set a base URL (Cursor, Cline,
Continue, Aider, scripts using an OpenAI SDK) can use Nexus as its model endpoint and, through it, your
subscriptions and local models.</p>
<pre><code>GET  /v1/models
POST /v1/chat/completions      (stream: true for server-sent events)
</code></pre>
<ul>
<li><code>model</code> is a role (<code>coder</code>, <code>architect</code>, <code>reviewer</code>, <code>planner</code>, <code>linter</code>), a provider name or a model id; the
daemon routes it through the project&#39;s model ladder, cooldowns and quota readings, with failover.</li>
<li><strong>Project memory.</strong> Send <code>X-Nexus-Project: /path/to/project</code> and the model is shown that project&#39;s onboarding
summary (stack, active plan, rules) and the knowledge entries that answer your last message, as a system
message in front of the conversation. Without the header nothing is added.</li>
<li><strong>Token.</strong> When <code>NEXUS_API_TOKEN</code> is set it guards <code>/v1</code> like <code>/api</code>: use it as the API key
(<code>Authorization: Bearer &lt;token&gt;</code>).</li>
<li>Each answered call that reports tokens lands in the usage ledger (<code>GET /api/usage</code>) under its project.</li>
</ul>
<pre><code class="language-sh">export OPENAI_BASE_URL=http://localhost:63987/v1 OPENAI_API_KEY=$NEXUS_API_TOKEN
curl -s $OPENAI_BASE_URL/chat/completions -H &quot;X-Nexus-Project: $PWD&quot; -H &#39;Content-Type: application/json&#39; \\
  -d &#39;{&quot;model&quot;:&quot;coder&quot;,&quot;messages&quot;:[{&quot;role&quot;:&quot;user&quot;,&quot;content&quot;:&quot;where are the routes registered?&quot;}]}&#39;
</code></pre>
<h2 id="workspaces">Workspaces</h2>
<p><code>NEXUS_WORKSPACE_ROOTS</code> is an optional OS path-list of absolute daemon-side roots.
Without it, existing project-path behavior is unchanged.</p>
<ul>
<li><code>GET /api/workspaces</code> returns an array of <code>{workspaceId, path, exists, writable}</code>.
The opaque ID is stable for the configured path; it is not an authorization token.</li>
<li><code>POST /api/workspaces/probe</code> accepts <code>{&quot;workspaceId&quot;:&quot;…&quot;,&quot;nonceFile&quot;:&quot;…&quot;,&quot;nonce&quot;:&quot;…&quot;}</code>.
The caller creates a file at <code>nonceFile</code>, relative to its own corresponding mount,
containing an unpredictable 32–256 byte nonce, then sends the file name and exact
contents. The daemon checks the file and independently writes, reads and deletes
its own probe file. A mismatch or read-only daemon mount fails. The caller must
delete its own nonce file in a finally/cleanup step.</li>
<li>Wherever a call takes a project, supply <code>workspaceId</code> with a relative <code>projectPath</code>
(use <code>.</code> for the root), or omit it and use an absolute daemon-side project path. This holds for task
submit and draft, every other JSON body with a <code>projectPath</code>, the <code>projectPath</code> and <code>project</code> query
of every read, and every MCP tool. A <code>workspaceId</code> without configured roots is <code>400</code>. See
<a href="project-identity.md">project identity</a>.</li>
</ul>
<p>The probe proves that this nonce was visible to both sides at that instant; it is
not a continuous mount guarantee. Workspace roots are not process or tenant isolation:
verification commands and tools execute with the daemon user&#39;s operating-system
permissions. Use containers and OS-level isolation for untrusted workloads.</p>
<h2 id="mcp-server">MCP Server</h2>
<p>Base URL: <code>http://localhost:63988</code></p>
<h3 id="protocol">Protocol</h3>
<ul>
<li><strong>Standard</strong>: JSON-RPC 2.0</li>
<li><strong>Version</strong>: <code>2024-11-05</code></li>
<li><strong>Endpoint</strong>: <code>POST /mcp</code></li>
<li><strong>Health</strong>: <code>GET /health</code></li>
<li><strong>Default Port</strong>: 63988 (configurable via <code>NEXUS_MCP_ADDR</code>)</li>
<li><strong>Tool profiles</strong>: <code>tools/list</code> returns the <code>core</code> profile (the daily-workflow tools plus <code>search_tools</code> and <code>call_tool</code>) unless the URL says <code>?tools=all</code> or the daemon runs with <code>NEXUS_MCP_TOOLS=all</code>. <code>tools/call</code> accepts every tool in either profile. This keeps the definitions an agent pays for on every request small; see <code>docs/mcp-token-budget.md</code>.</li>
</ul>
<h3 id="available-tools">Available Tools</h3>
<h4 id="tasks-17">Tasks (17)</h4>
<table>
<thead>
<tr>
<th>Tool</th>
<th>Description</th>
<th>Parameters</th>
</tr>
</thead>
<tbody><tr>
<td><code>submit_task</code></td>
<td>Submit a task; optional <code>idempotencyKey</code> makes retries safe; <code>captureOutput</code> opts in to a durable single-shot result</td>
<td><code>projectPath</code>, <code>targetFile?</code>, <code>instruction</code>, <code>contextFiles?</code>, <code>command?</code>, <code>verificationCommand?</code>, <code>maxCorrectionTurns?</code>, <code>captureOutput?</code>, <code>idempotencyKey?</code></td>
</tr>
<tr>
<td><code>get_task_by_key</code></td>
<td>Resolve a submit or promotion result while its daemon-wide key is retained</td>
<td><code>idempotencyKey</code></td>
</tr>
<tr>
<td><code>get_task</code></td>
<td>Get task status and execution logs by ID; result content is not embedded</td>
<td><code>id</code>, <code>compact?</code>, <code>truncateLogs?</code></td>
</tr>
<tr>
<td><code>get_task_output</code></td>
<td>Return result metadata by default; exact content only with <code>includeContent=true</code> and a bounded <code>maxBytes</code> (no truncation)</td>
<td><code>id</code>, <code>includeContent?</code>, <code>maxBytes?</code></td>
</tr>
<tr>
<td><code>wait_for_task</code></td>
<td>Block until a task has finished and return it; streams the reply as <code>notifications/progress</code> when asked (see below)</td>
<td><code>id</code>, <code>timeoutSeconds</code></td>
</tr>
<tr>
<td><code>get_missions</code></td>
<td>Live progress of the tasks being worked on now: provider and why, agent turn, latest step, verification state, output tail</td>
<td>none</td>
</tr>
<tr>
<td><code>get_queue</code></td>
<td>List all pending (QUEUED or PROCESSING) tasks (supports <code>compact</code> summary and <code>limit</code>)</td>
<td><code>projectPath?</code>, <code>compact?</code>, <code>limit?</code></td>
</tr>
<tr>
<td><code>get_all_tasks</code></td>
<td>Return every task regardless of status (supports <code>compact</code> summary and <code>limit</code>)</td>
<td><code>projectPath?</code>, <code>compact?</code>, <code>limit?</code></td>
</tr>
<tr>
<td><code>cancel_task</code></td>
<td>Cancel a pending task by ID</td>
<td><code>id</code></td>
</tr>
<tr>
<td><code>update_task</code></td>
<td>Update mutable fields on an existing task</td>
<td><code>id</code>, <code>instruction?</code>, <code>priority?</code>, <code>providerName?</code>, <code>modelId?</code>, <code>tags?</code>, <code>status?</code></td>
</tr>
<tr>
<td><code>create_draft</code></td>
<td>Create a draft idea without entering the execution queue</td>
<td><code>projectPath</code>, <code>instruction</code>, <code>targetFile?</code>, <code>providerName?</code>, <code>modelId?</code>, <code>priority?</code>, <code>tags?</code></td>
</tr>
<tr>
<td><code>get_backlog</code></td>
<td>List draft and backlog items for a project, ordered by priority (supports <code>compact</code> summary and <code>limit</code>)</td>
<td><code>projectPath</code>, <code>compact?</code>, <code>limit?</code></td>
</tr>
<tr>
<td><code>promote_task</code></td>
<td>Promote a task; optional <code>idempotencyKey</code> makes retries safe</td>
<td><code>id</code>, <code>idempotencyKey?</code></td>
</tr>
<tr>
<td><code>claim_task</code></td>
<td>Claim a QUEUED task for execution by the specified AI session</td>
<td><code>task_id</code>, <code>session_id</code></td>
</tr>
<tr>
<td><code>update_task_status</code></td>
<td>Report task completion or failure from executing AI session</td>
<td><code>task_id</code>, <code>session_id</code>, <code>status</code>, <code>logs?</code></td>
</tr>
<tr>
<td><code>heartbeat_task</code></td>
<td>Keep a PROCESSING task alive (prevents watchdog failure)</td>
<td><code>task_id</code>, <code>session_id</code></td>
</tr>
<tr>
<td><code>terminate_ai_session</code></td>
<td>Disconnect a session and stop its agent process (SIGTERM or SIGKILL) — the process is only signalled when Nexus itself discovered it running (never PID ≤ 1, the daemon or its parent); otherwise the session is just marked disconnected</td>
<td><code>session_id</code>, <code>force?</code></td>
</tr>
</tbody></table>
<h4 id="workspaces-1">Workspaces (1)</h4>
<table>
<thead>
<tr>
<th>Tool</th>
<th>Description</th>
<th>Parameters</th>
</tr>
</thead>
<tbody><tr>
<td><code>list_workspaces</code></td>
<td>List configured daemon roots and stable workspace IDs</td>
<td>none</td>
</tr>
</tbody></table>
<p><strong>MCP result retrieval.</strong> <code>get_task_output</code> defaults to metadata only. To explicitly fetch content,
pass <code>includeContent: true</code> and <code>maxBytes</code> from 1 through 1,048,576; a bound smaller than the stored
byte length returns an error and never truncates. <code>get_task</code> and <code>wait_for_task</code> never include captured
content. Live <code>wait_for_task</code> progress is lossy and is not the durable output.</p>
<p><strong>Live progress from <code>wait_for_task</code>.</strong> Send <code>_meta.progressToken</code> in the <code>tools/call</code> request and
<code>Accept: text/event-stream</code>: the response then is an event stream. Each piece of the model&#39;s reply
is a <code>notifications/progress</code> event (<code>progress</code> counts up, <code>message</code> holds the text; a retry or the
next provider sends <code>↻ new attempt</code>), and the last event is the normal JSON-RPC result. Without the
token or the header the reply is plain JSON after the task ended. The stdio proxy and the legacy
<code>/sse</code> transport return the final result only. <code>timeoutSeconds</code> defaults to 300 (max 3600); on a
timeout the task comes back as it is with <code>&quot;timedOut&quot;: true</code>.</p>
<h4 id="ai-sessions-6">AI Sessions (6)</h4>
<table>
<thead>
<tr>
<th>Tool</th>
<th>Description</th>
<th>Parameters</th>
</tr>
</thead>
<tbody><tr>
<td><code>register_session</code></td>
<td>Announce external AI agent session for visualization &amp; orchestration</td>
<td><code>agent_name</code>, <code>project_path?</code>, <code>external_id?</code></td>
</tr>
<tr>
<td><code>get_ai_sessions</code></td>
<td>Return all external AI agent sessions registered with this daemon (supports <code>compact</code>)</td>
<td><code>compact?</code></td>
</tr>
<tr>
<td><code>deregister_ai_session</code></td>
<td>Soft-disconnect an AI agent session without killing process</td>
<td><code>session_id</code></td>
</tr>
<tr>
<td><code>heartbeat_ai_session</code></td>
<td>Refresh last-activity timestamp of an AI session to keep it alive</td>
<td><code>session_id</code></td>
</tr>
<tr>
<td><code>set_ai_session_preference</code></td>
<td>Choose the provider and model that do an AI session&#39;s work (empty provider clears it)</td>
<td><code>session_id</code>, <code>provider?</code>, <code>model?</code></td>
</tr>
<tr>
<td><code>purge_disconnected_sessions</code></td>
<td>Delete all disconnected AI sessions inactive for &gt; 2 hours</td>
<td>—</td>
</tr>
</tbody></table>
<h4 id="providers-7">Providers (7)</h4>
<table>
<thead>
<tr>
<th>Tool</th>
<th>Description</th>
<th>Parameters</th>
</tr>
</thead>
<tbody><tr>
<td><code>get_providers</code></td>
<td>List available LLM providers and models (supports <code>compact</code>)</td>
<td><code>compact?</code></td>
</tr>
<tr>
<td><code>discover_providers</code></td>
<td>Scan local system for installed AI providers/agents</td>
<td>—</td>
</tr>
<tr>
<td><code>promote_provider</code></td>
<td>Promote a discovered provider to an active LLM backend</td>
<td><code>id</code></td>
</tr>
<tr>
<td><code>list_provider_configs</code></td>
<td>List all persisted LLM provider configuration records</td>
<td>—</td>
</tr>
<tr>
<td><code>add_provider_config</code></td>
<td>Add a new LLM provider configuration and register when enabled</td>
<td><code>kind</code>, <code>name</code>, <code>base_url?</code>, <code>api_key?</code>, <code>enabled?</code></td>
</tr>
<tr>
<td><code>update_provider_config</code></td>
<td>Update an existing LLM provider configuration by ID</td>
<td><code>id</code>, <code>kind?</code>, <code>name?</code>, <code>base_url?</code>, <code>api_key?</code>, <code>enabled?</code></td>
</tr>
<tr>
<td><code>remove_provider_config</code></td>
<td>Delete a persisted provider configuration and deregister adapter</td>
<td><code>id</code></td>
</tr>
</tbody></table>
<h4 id="brain-knowledge-13">Brain / Knowledge (13)</h4>
<table>
<thead>
<tr>
<th>Tool</th>
<th>Description</th>
<th>Parameters</th>
</tr>
</thead>
<tbody><tr>
<td><code>get_brain_status</code></td>
<td>Retrieve indexing status and entry count of project knowledge brain</td>
<td><code>projectPath</code></td>
</tr>
<tr>
<td><code>ingest_knowledge</code></td>
<td>Parse and ingest a markdown file (e.g. CLAUDE.md) into project knowledge base</td>
<td><code>projectPath</code>, <code>filePath</code></td>
</tr>
<tr>
<td><code>get_project_context</code></td>
<td>Obtain base macro context representation of the project bounded by token budget</td>
<td><code>projectPath</code>, <code>maxTokens?</code></td>
</tr>
<tr>
<td><code>get_focused_context</code></td>
<td>Query bounded context sections specific to a reasoning question</td>
<td><code>projectPath</code>, <code>question</code>, <code>maxTokens?</code></td>
</tr>
<tr>
<td><code>search_knowledge</code></td>
<td>Search project intelligence via BM25 matching</td>
<td><code>projectPath</code>, <code>query</code>, <code>limit?</code></td>
</tr>
<tr>
<td><code>init_project</code></td>
<td>Auto-ingest CLAUDE.md and initialize a project&#39;s knowledge base in one step</td>
<td><code>projectPath</code></td>
</tr>
<tr>
<td><code>list_knowledge</code></td>
<td>List all knowledge documents stored for a project, optionally filtered by kind</td>
<td><code>projectPath</code>, <code>kind?</code></td>
</tr>
<tr>
<td><code>delete_knowledge</code></td>
<td>Delete a knowledge document by ID from the project repository</td>
<td><code>projectPath</code>, <code>id</code></td>
</tr>
<tr>
<td><code>get_file_map</code></td>
<td>Retrieve cached file path map knowledge document for a project</td>
<td><code>projectPath</code></td>
</tr>
<tr>
<td><code>export_knowledge</code></td>
<td>Export every knowledge entry of a project with its source and a content hash</td>
<td><code>projectPath</code></td>
</tr>
<tr>
<td><code>purge_knowledge</code></td>
<td>Delete the knowledge entries a filter selects (<code>kind</code>, <code>source</code>, <code>olderThanDays</code>) or all of a project</td>
<td><code>projectPath</code>, <code>kind</code>, <code>source</code>, <code>olderThanDays</code>, <code>all</code></td>
</tr>
<tr>
<td><code>refresh_knowledge</code></td>
<td>Re-read the files a project&#39;s knowledge came from and report unchanged, changed, missing or failed sources; <code>dryRun</code> only reports</td>
<td><code>projectPath</code>, <code>dryRun</code></td>
</tr>
<tr>
<td><code>get_onboarding_context</code></td>
<td>Token-budgeted (&lt; 800 tokens) onboarding summary for agent bootstrap: stack, invariants, test commands, active plan and tasks</td>
<td><code>projectPath</code>, <code>maxTokens?</code></td>
</tr>
</tbody></table>
<h4 id="discovery-system-12">Discovery &amp; System (12)</h4>
<table>
<thead>
<tr>
<th>Tool</th>
<th>Description</th>
<th>Parameters</th>
</tr>
</thead>
<tbody><tr>
<td><code>get_discovered_agents</code></td>
<td>Return AI agent tools detected on the local system (Claude CLI, Copilot, etc.)</td>
<td>—</td>
</tr>
<tr>
<td><code>delegate_to_nexus</code></td>
<td>Delegate an AI agent session to the nexus task queue</td>
<td><code>session_id</code></td>
</tr>
<tr>
<td><code>get_discovered_plans</code></td>
<td>Scan for plan/task/orchestration files in a project directory</td>
<td><code>projectPath?</code></td>
</tr>
<tr>
<td><code>howto</code></td>
<td>Return a complete integration guide — all tools, workflow patterns, and endpoints</td>
<td>—</td>
</tr>
<tr>
<td><code>howto_brief</code></td>
<td>Ultra-compact integration guide (~200 tokens) for small-context models</td>
<td>—</td>
</tr>
<tr>
<td><code>health</code></td>
<td>Check daemon reachable and operational</td>
<td>—</td>
</tr>
<tr>
<td><code>get_capabilities</code></td>
<td>Daemon build, API version, auth mode and supported capabilities; checks a client version</td>
<td><code>clientContract?</code></td>
</tr>
<tr>
<td><code>get_operations</code></td>
<td>Readiness, backlog, failures, routing, 24h cost; ingestion with <code>projectPath</code></td>
<td><code>projectPath?</code></td>
</tr>
<tr>
<td><code>get_routing</code></td>
<td>How providers would be ordered for a role in a project: ladder, cooldowns, quota</td>
<td><code>projectPath</code>, <code>role?</code></td>
</tr>
<tr>
<td><code>get_usage</code></td>
<td>Tokens and cost per provider, model and role from the usage ledger</td>
<td><code>since?</code></td>
</tr>
<tr>
<td><code>search_tools</code></td>
<td>Find tools by keyword; up to 5 matches with their input schemas (the core profile lists few tools, this reaches the rest)</td>
<td></td>
</tr>
<tr>
<td><code>call_tool</code></td>
<td>Run any tool by name, listed or not, as <code>tools/call</code> would</td>
<td></td>
</tr>
</tbody></table>
<h3 id="example-submit-task-via-mcp">Example: Submit Task via MCP</h3>
<p><strong>Request:</strong></p>
<pre><code class="language-json">{
  &quot;jsonrpc&quot;: &quot;2.0&quot;,
  &quot;id&quot;: 1,
  &quot;method&quot;: &quot;tools/call&quot;,
  &quot;params&quot;: {
    &quot;name&quot;: &quot;submit_task&quot;,
    &quot;arguments&quot;: {
      &quot;projectPath&quot;: &quot;/path/to/project&quot;,
      &quot;targetFile&quot;: &quot;handler.go&quot;,
      &quot;instruction&quot;: &quot;Add error handling to the HTTP handler&quot;,
      &quot;command&quot;: &quot;execute&quot;
    }
  }
}
</code></pre>
<p><strong>Response:</strong></p>
<pre><code class="language-json">{
  &quot;jsonrpc&quot;: &quot;2.0&quot;,
  &quot;id&quot;: 1,
  &quot;result&quot;: {
    &quot;content&quot;: [
      {
        &quot;type&quot;: &quot;text&quot;,
        &quot;text&quot;: &quot;{\\&quot;id\\&quot;:\\&quot;abc-123\\&quot;,\\&quot;status\\&quot;:\\&quot;QUEUED\\&quot;}&quot;
      }
    ]
  }
}
</code></pre>
<h3 id="example-get-task-status-via-mcp">Example: Get Task Status via MCP</h3>
<p><strong>Request:</strong></p>
<pre><code class="language-json">{
  &quot;jsonrpc&quot;: &quot;2.0&quot;,
  &quot;id&quot;: 2,
  &quot;method&quot;: &quot;tools/call&quot;,
  &quot;params&quot;: {
    &quot;name&quot;: &quot;get_task&quot;,
    &quot;arguments&quot;: {
      &quot;id&quot;: &quot;abc-123&quot;
    }
  }
}
</code></pre>
<hr>
<h2 id="task-lifecycle">Task Lifecycle</h2>
<pre><code>QUEUED → PROCESSING → COMPLETED
                    → FAILED
                    → TOO_LARGE (pre-flight)
                    → NO_PROVIDER (no backend)
                    → WAITING (every provider is cooling down) → QUEUED (at the reset time)
QUEUED, WAITING → CANCELLED (user cancellation)
</code></pre>
<p>A task moves through these states:</p>
<ol>
<li><strong>QUEUED</strong>: Submitted and waiting in the queue</li>
<li><strong>PROCESSING</strong>: Picked up by the worker, LLM call in progress</li>
<li><strong>WAITING</strong>: Every candidate provider reported a rate limit or an exhausted quota. The task is held until
the earliest reset (<code>waitUntil</code>, a second after the time the provider gave) and then queued again by the
daemon, also after a restart. It is not a failure and uses up no retry. A <code>task.waiting</code> event is published.</li>
<li><strong>Terminal state</strong>: One of COMPLETED, FAILED, TOO_LARGE, NO_PROVIDER, or CANCELLED</li>
</ol>
<hr>
<h2 id="environment-variables">Environment Variables</h2>
<table>
<thead>
<tr>
<th>Variable</th>
<th>Default</th>
<th>Description</th>
</tr>
</thead>
<tbody><tr>
<td><code>NEXUS_DB_PATH</code></td>
<td><code>~/.nexus/nexus.db</code></td>
<td>SQLite database file path</td>
</tr>
<tr>
<td><code>NEXUS_LISTEN_ADDR</code></td>
<td><code>127.0.0.1:63987</code></td>
<td>HTTP API listen address</td>
</tr>
<tr>
<td><code>NEXUS_MCP_ADDR</code></td>
<td><code>127.0.0.1:63988</code></td>
<td>MCP server listen address</td>
</tr>
<tr>
<td><code>NEXUS_API_TOKEN</code></td>
<td>—</td>
<td>Require <code>Authorization: Bearer</code> on <code>/api/*</code></td>
</tr>
<tr>
<td><code>NEXUS_VERIFY_ALLOW</code></td>
<td>— (no restriction)</td>
<td>Programs a verification command may start with, comma-separated; see <a href="execution-policy.md">execution policy</a></td>
</tr>
<tr>
<td><code>NEXUS_MCP_TOKEN</code></td>
<td>—</td>
<td>Require <code>Authorization: Bearer</code> on the MCP API</td>
</tr>
<tr>
<td><code>NEXUS_ALLOWED_ORIGINS</code></td>
<td>—</td>
<td>Extra browser origins allowed (comma-separated)</td>
</tr>
<tr>
<td><code>NEXUS_ALLOWED_HOSTS</code></td>
<td>—</td>
<td>Extra <code>Host</code> names allowed on loopback binds; <code>*.suffix</code> matches subdomains</td>
</tr>
<tr>
<td><code>NEXUS_PROXY</code></td>
<td>—</td>
<td>Optional reverse proxy: <code>auto</code> (port 80, then 8080 to 8099, then any free port) or one port number; see <a href="reach-by-name.md">Reach Nexus by name</a></td>
</tr>
<tr>
<td><code>NEXUS_INGEST_ALLOWED_DIRS</code></td>
<td>—</td>
<td>Extra directories brain ingestion may read from</td>
</tr>
<tr>
<td><code>NEXUS_SCAN_INTERVAL</code></td>
<td><code>30s</code></td>
<td>Provider re-scan interval (must be &gt; 0)</td>
</tr>
<tr>
<td><code>NEXUS_ADDR</code></td>
<td><code>http://127.0.0.1:63987</code></td>
<td>Daemon URL used by <code>nexus</code> and <code>nexus-submit</code></td>
</tr>
<tr>
<td><code>NEXUS_MCP_URL</code></td>
<td><code>http://127.0.0.1:63988/mcp</code></td>
<td>MCP endpoint used by <code>nexus-mcp-stdio</code></td>
</tr>
<tr>
<td><code>NEXUS_OPENAI_API_KEY</code></td>
<td>—</td>
<td>OpenAI API key (enables OpenAI provider)</td>
</tr>
<tr>
<td><code>NEXUS_OPENAI_MODEL</code></td>
<td><code>gpt-4o-mini</code></td>
<td>Default OpenAI model</td>
</tr>
<tr>
<td><code>NEXUS_ANTHROPIC_API_KEY</code></td>
<td>—</td>
<td>Anthropic API key (enables Anthropic provider)</td>
</tr>
<tr>
<td><code>NEXUS_ANTHROPIC_MODEL</code></td>
<td><code>claude-3-5-sonnet-20241022</code></td>
<td>Default Anthropic model</td>
</tr>
<tr>
<td><code>NEXUS_GITHUBCOPILOT_TOKEN</code></td>
<td>—</td>
<td>GitHub Copilot token</td>
</tr>
<tr>
<td><code>NEXUS_GITHUBCOPILOT_MODEL</code></td>
<td><code>gpt-4o</code></td>
<td>Default GitHub Copilot model</td>
</tr>
</tbody></table>
`,toc:[{id:`http-rest-api`,label:`HTTP REST API`,depth:2},{id:`authentication-and-local-access-protection`,label:`Authentication and local-access protection`,depth:3},{id:`discovery`,label:`Discovery`,depth:3},{id:`submit-task`,label:`Submit Task`,depth:3},{id:`list-tasks`,label:`List Tasks`,depth:3},{id:`get-task`,label:`Get Task`,depth:3},{id:`get-task-by-idempotency-key`,label:`Get Task by Idempotency Key`,depth:3},{id:`promote-task`,label:`Promote Task`,depth:3},{id:`get-captured-task-output`,label:`Get Captured Task Output`,depth:3},{id:`cancel-task`,label:`Cancel Task`,depth:3},{id:`list-providers`,label:`List Providers`,depth:3},{id:`usage-ledger`,label:`Usage ledger`,depth:3},{id:`routing-preview`,label:`Routing preview`,depth:3},{id:`project-policy`,label:`Project policy`,depth:3},{id:`register-provider`,label:`Register Provider`,depth:3},{id:`remove-provider`,label:`Remove Provider`,depth:3},{id:`get-provider-models`,label:`Get Provider Models`,depth:3},{id:`sse-event-stream`,label:`SSE Event Stream`,depth:3},{id:`health-check`,label:`Health Check`,depth:3},{id:`capabilities`,label:`Capabilities`,depth:3},{id:`operations`,label:`Operations`,depth:3},{id:`ingest-project-knowledge`,label:`Ingest Project Knowledge`,depth:3},{id:`store-one-knowledge-entry`,label:`Store One Knowledge Entry`,depth:3},{id:`ingest-uploaded-content`,label:`Ingest Uploaded Content`,depth:3},{id:`get-brain-status`,label:`Get Brain Status`,depth:3},{id:`get-project-context`,label:`Get Project Context`,depth:3},{id:`search-knowledge`,label:`Search Knowledge`,depth:3},{id:`get-focused-context`,label:`Get Focused Context`,depth:3},{id:`initialize-knowledge-base`,label:`Initialize Knowledge Base`,depth:3},{id:`list-knowledge-entries`,label:`List Knowledge Entries`,depth:3},{id:`delete-knowledge-entry`,label:`Delete Knowledge Entry`,depth:3},{id:`get-file-map`,label:`Get File Map`,depth:3},{id:`export-purge-and-refresh-knowledge`,label:`Export, Purge and Refresh Knowledge`,depth:3},{id:`backlog-and-planning`,label:`Backlog and planning`,depth:3},{id:`provider-discovery-and-configuration`,label:`Provider discovery and configuration`,depth:3},{id:`task-coordination-for-ai-agents`,label:`Task coordination (for AI agents)`,depth:3},{id:`ai-sessions`,label:`AI sessions`,depth:3},{id:`missions`,label:`Missions`,depth:3},{id:`logs-activity-and-plans`,label:`Logs, activity and plans`,depth:3},{id:`project-auto-mode`,label:`Project Auto-Mode`,depth:3},{id:`dashboard`,label:`Dashboard`,depth:3},{id:`openai-compatible-endpoint-v1`,label:`OpenAI-compatible endpoint (/v1)`,depth:3},{id:`workspaces`,label:`Workspaces`,depth:2},{id:`mcp-server`,label:`MCP Server`,depth:2},{id:`protocol`,label:`Protocol`,depth:3},{id:`available-tools`,label:`Available Tools`,depth:3},{id:`example-submit-task-via-mcp`,label:`Example: Submit Task via MCP`,depth:3},{id:`example-get-task-status-via-mcp`,label:`Example: Get Task Status via MCP`,depth:3},{id:`task-lifecycle`,label:`Task Lifecycle`,depth:2},{id:`environment-variables`,label:`Environment Variables`,depth:2}]},f={class:`mb-10`},p={class:`inline-flex items-center gap-2 px-3 py-1.5 rounded-full border border-violet-500/30 bg-violet-500/5 text-sm text-violet-300 mb-4`},m=[`innerHTML`],h=c(l({__name:`ApiReferenceView`,setup(c){let{html:l,toc:h}=d;return(c,d)=>(i(),o(u,{toc:t(h),scrollable:``},{default:e(()=>[a(`div`,f,[a(`div`,p,[n(r,{name:`server`,class:`text-xs`}),d[0]||=s(` HTTP REST + MCP `,-1)]),d[1]||=a(`h1`,{class:`text-4xl font-black mb-4`},[a(`span`,{class:`gradient-text`},`API Reference`)],-1),d[2]||=a(`p`,{class:`text-lg text-slate-400`},` Complete reference for all HTTP REST API endpoints and MCP tools. `,-1),d[3]||=a(`div`,{class:`mt-4 flex flex-wrap gap-3`},[a(`span`,{class:`px-3 py-1 rounded-lg bg-[#0d0d14] border border-white/8 text-xs text-slate-400 font-mono`},`Base URL: http://localhost:63987`),a(`span`,{class:`px-3 py-1 rounded-lg bg-[#0d0d14] border border-white/8 text-xs text-slate-400 font-mono`},`MCP: http://localhost:63988/mcp`)],-1),d[4]||=a(`p`,{class:`mt-4 text-sm text-slate-500`},[s(` Generated from `),a(`a`,{class:`text-violet-400 hover:underline`,href:`https://github.com/el-j/nexus-orchestrator/blob/main/docs/api-reference.md`,target:`_blank`,rel:`noopener`},`docs/api-reference.md`),s(` in the repository, so it cannot drift from it. `)],-1)]),a(`article`,{class:`api-doc`,"data-testid":`api-doc`,innerHTML:t(l)},null,8,m)]),_:1},8,[`toc`]))}}),[[`__scopeId`,`data-v-e62e46fb`]]);export{h as default};