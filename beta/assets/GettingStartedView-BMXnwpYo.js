import{C as e,D as t,T as n,_ as r,a as i,b as a,d as o,g as s,h as c,l,m as u,n as d,o as f,v as p,x as m}from"./app-UZvbtYdH.js";import{t as h}from"./DocToc-DbGPftOJ.js";var g={class:`max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16`},_={class:`grid grid-cols-1 lg:grid-cols-4 gap-12`},v={class:`lg:col-span-3 space-y-16`},y={class:`reveal`},b={class:`inline-flex items-center gap-2 px-3 py-1.5 rounded-full border border-violet-500/30 bg-violet-500/5 text-sm text-violet-300 mb-4`},x={id:`installation`,class:`reveal`},S={id:`starting-daemon`,class:`reveal`},C={id:`connect-agents`,class:`reveal`},w={id:`first-task`,class:`reveal`},T={id:`task-management`,class:`reveal`},E={id:`providers`,class:`reveal`},D={id:`dashboard`,class:`reveal`},O={class:`rounded-xl border border-white/8 bg-[#0d0d14] p-6`},k={class:`space-y-2 list-none p-0`},A={id:`testing`,class:`reveal`},j={id:`next-steps`,class:`reveal`},M={class:`grid grid-cols-1 sm:grid-cols-3 gap-4`},N={class:`text-xl mb-2`},P={class:`font-bold text-white text-sm mb-1 group-hover:text-violet-300 transition-colors`},F={class:`text-xs text-slate-500`},I=`# macOS desktop app (no Gatekeeper dialog), or the CLI + daemon on any system
curl -sSfL https://raw.githubusercontent.com/el-j/nexus-orchestrator/main/scripts/install.sh | sh -s -- --desktop
curl -sSfL https://raw.githubusercontent.com/el-j/nexus-orchestrator/main/scripts/install.sh | sh

# Or from source: one command builds and starts everything
git clone https://github.com/el-j/nexus-orchestrator.git
cd nexus-orchestrator
nvm use          # Node >= 22 builds the full UI
make start`,L=`# Which agents on this machine can call Nexus? (changes nothing)
nexus-cli connect

# Connect them: Antigravity, Cursor, Claude Code
nexus-cli connect --write`,R=`# Start with default settings
./nexus-daemon
# HTTP API:   http://127.0.0.1:63987
# MCP server: http://127.0.0.1:63988/mcp
# Full UI:    http://127.0.0.1:63987/app/   (light dashboard: /ui)`,z=`# Use environment variables for custom settings (default database: ~/.nexus/nexus.db)
NEXUS_DB_PATH=/path/to/nexus.db \\
NEXUS_LISTEN_ADDR=:8080 \\
NEXUS_MCP_ADDR=:8081 \\
./nexus-daemon`,B=`# OpenAI
NEXUS_OPENAI_API_KEY=sk-... NEXUS_OPENAI_MODEL=gpt-4o-mini ./nexus-daemon

# Anthropic
NEXUS_ANTHROPIC_API_KEY=sk-ant-... NEXUS_ANTHROPIC_MODEL=claude-3-5-sonnet-20241022 ./nexus-daemon

# GitHub Copilot
NEXUS_GITHUBCOPILOT_TOKEN=ghu_... NEXUS_GITHUBCOPILOT_MODEL=gpt-4o ./nexus-daemon`,V=`# Submit a code-generation task
curl -s -X POST http://localhost:63987/api/tasks \\
  -H "Content-Type: application/json" \\
  -d '{
    "projectPath": "'$PWD'",
    "targetFile": "hello.go",
    "instruction": "Write a Go function that returns Hello World"
  }' | jq .`,H=`{
  "task_id": "a1b2c3d4-...",
  "status": "QUEUED"
}`,U=`# Get task by ID
curl -s http://localhost:63987/api/tasks/TASK_ID | jq .

# List all pending tasks
curl -s http://localhost:63987/api/tasks | jq .`,W=`curl -X DELETE http://localhost:63987/api/tasks/TASK_ID
# Returns 204 No Content on success`,G=`# List all providers
curl -s http://localhost:63987/api/providers | jq .

# Register a new cloud provider
curl -s -X POST http://localhost:63987/api/providers \\
  -H "Content-Type: application/json" \\
  -d '{
    "name": "My OpenAI",
    "kind": "openai-compat",
    "baseURL": "https://api.openai.com/v1",
    "apiKey": "sk-...",
    "model": "gpt-4o-mini"
  }' | jq .

# Remove a provider
curl -X DELETE http://localhost:63987/api/providers/My%20OpenAI`,K=`# Full test suite with race detection
CGO_ENABLED=1 go test -race ./...

# Service tests only
CGO_ENABLED=1 go test ./internal/core/services/...

# Lint
go vet ./...`,q=p({__name:`GettingStartedView`,setup(p){let q=[{id:`prerequisites`,label:`Prerequisites`},{id:`installation`,label:`Installation`},{id:`starting-daemon`,label:`Starting the Daemon`},{id:`connect-agents`,label:`Connect Your Agents`},{id:`first-task`,label:`Your First Task`},{id:`task-management`,label:`Task Management`},{id:`providers`,label:`Managing Providers`},{id:`dashboard`,label:`Using the Dashboard`},{id:`testing`,label:`Running Tests`},{id:`next-steps`,label:`Next Steps`}],J=[`Mission Control: active work, recent completions, agents and providers, task submission`,`Live output of a running task while the model writes it`,`Projects: activity, plans, history, backlog and the project brain as tabs`,`Each task says who ran it: Nexus on a provider, or an agent that only reported a status`],Y=[{icon:`⚡`,title:`Standalone CLIs & Microservices`,desc:`Run RAG (nexus-brain), LLM Gateway (nexus-router), and Runner Gates (nexus-runner) independently`,to:`/guides/standalone-clis`},{icon:`📡`,title:`API Reference`,desc:`Full HTTP and MCP endpoint docs`,to:`/api-reference`},{icon:`🔌`,title:`MCP Integration`,desc:`Connect Claude Code, Cursor, Antigravity and Claude Desktop`,to:`/mcp-integration`},{icon:`🏗️`,title:`Architecture`,desc:`Understand the hexagonal design`,to:`/architecture`}];return(p,X)=>(a(),u(`div`,g,[o(`div`,_,[r(h,{items:q}),o(`main`,v,[o(`div`,y,[o(`div`,b,[r(i,{name:`book`,class:`text-xs`}),X[0]||=s(` Step-by-step guide `,-1)]),X[1]||=o(`h1`,{class:`text-4xl font-black mb-4`},[s(` Getting `),o(`span`,{class:`gradient-text`},`Started`)],-1),X[2]||=o(`p`,{class:`text-lg text-slate-400`},` Be up and running with nexus-orchestrator in under 5 minutes. `,-1)]),X[20]||=c(`<section id="prerequisites" class="reveal"><h2 class="text-2xl font-black mb-6 flex items-center gap-2"><span class="text-violet-400">#</span> Prerequisites </h2><div class="grid grid-cols-1 sm:grid-cols-3 gap-4 mb-6"><div class="rounded-xl border border-white/8 bg-[#0d0d14] p-4"><div class="text-lg mb-2">🔷</div><div class="font-bold text-white text-sm mb-1">Go 1.27+</div><div class="text-xs text-slate-500"> With CGO_ENABLED=1 and a C compiler (gcc/clang) </div></div><div class="rounded-xl border border-white/8 bg-[#0d0d14] p-4"><div class="text-lg mb-2">🗄️</div><div class="font-bold text-white text-sm mb-1">C Compiler</div><div class="text-xs text-slate-500">Required by go-sqlite3 (gcc or clang)</div></div><div class="rounded-xl border border-white/8 bg-[#0d0d14] p-4"><div class="text-lg mb-2">🤖</div><div class="font-bold text-white text-sm mb-1">LLM Provider</div><div class="text-xs text-slate-500">LM Studio, Ollama, or cloud API keys</div></div></div><div class="rounded-xl border border-amber-500/20 bg-amber-500/5 p-4 text-sm text-amber-300"><strong>Provider options:</strong><ul class="mt-2 space-y-1 list-disc list-inside text-amber-400/80"><li><a href="https://lmstudio.ai/" target="_blank" rel="noopener" class="underline">LM Studio</a> running on 127.0.0.1:1234 </li><li><a href="https://ollama.ai/" target="_blank" rel="noopener" class="underline">Ollama</a> running on 127.0.0.1:11434 </li><li>Cloud API keys for OpenAI, Anthropic, or GitHub Copilot</li></ul></div></section>`,1),o(`section`,x,[X[3]||=o(`h2`,{class:`text-2xl font-black mb-6 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),s(` Installation `)],-1),r(d,{language:`bash`,code:I})]),o(`section`,S,[X[4]||=o(`h2`,{class:`text-2xl font-black mb-4 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),s(` Starting the Daemon `)],-1),r(d,{language:`bash`,code:R}),X[5]||=o(`h3`,{class:`text-lg font-bold mt-8 mb-3 text-slate-200`},`Custom Configuration`,-1),r(d,{language:`bash`,code:z}),X[6]||=o(`h3`,{class:`text-lg font-bold mt-8 mb-3 text-slate-200`},`Cloud Provider Configuration`,-1),r(d,{language:`bash`,code:B})]),o(`section`,C,[X[7]||=o(`h2`,{class:`text-2xl font-black mb-4 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),s(` Connect Your Agents `)],-1),X[8]||=o(`p`,{class:`text-slate-400 text-sm mb-4`},` An agent that cannot call Nexus tools can only work around them, for example by editing the database by hand, and then Nexus shows state it never ran. Connect the agents on your machine once: `,-1),r(d,{language:`bash`,code:L}),X[9]||=o(`p`,{class:`text-slate-500 text-sm mt-3`},[s(` With the VS Code extension installed, the editor's own agent is connected for you (VS Code 1.101+ through its MCP support, Antigravity after one prompt). Then `),o(`code`,{class:`text-violet-300`},`make init-project PROJECT=/path/to/repo`),s(` teaches Nexus the project, and every session starts with its briefing. `)],-1)]),o(`section`,w,[X[10]||=o(`h2`,{class:`text-2xl font-black mb-4 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),s(` Submitting Your First Task `)],-1),r(d,{language:`bash`,code:V}),X[11]||=o(`p`,{class:`text-slate-500 text-sm mt-3 mb-2`},`Response:`,-1),r(d,{language:`json`,code:H})]),o(`section`,T,[X[12]||=o(`h2`,{class:`text-2xl font-black mb-4 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),s(` Task Management `)],-1),X[13]||=o(`h3`,{class:`text-lg font-bold mb-3 text-slate-200`},`Checking Task Status`,-1),r(d,{language:`bash`,code:U}),X[14]||=o(`h3`,{class:`text-lg font-bold mt-6 mb-3 text-slate-200`},`Cancelling a Task`,-1),r(d,{language:`bash`,code:W})]),o(`section`,E,[X[15]||=o(`h2`,{class:`text-2xl font-black mb-4 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),s(` Managing Providers at Runtime `)],-1),r(d,{language:`bash`,code:G})]),o(`section`,D,[X[17]||=o(`h2`,{class:`text-2xl font-black mb-4 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),s(` Using the UI `)],-1),o(`div`,O,[X[16]||=o(`p`,{class:`text-slate-400 text-sm mb-3`},[s(` Open `),o(`code`,{class:`text-violet-300`},`http://localhost:63987/app/`),s(` in your browser (the daemon embeds the full UI when built with Node 22; otherwise `),o(`code`,{class:`text-violet-300`},`/ui`),s(` is a light dashboard): `)],-1),o(`ul`,k,[(a(),u(l,null,m(J,e=>o(`li`,{key:e,class:`flex items-start gap-2 text-sm text-slate-400`},[r(i,{name:`check-circle`,class:`text-emerald-500 text-xs mt-0.5 flex-shrink-0`}),s(` `+t(e),1)])),64))])])]),o(`section`,A,[X[18]||=o(`h2`,{class:`text-2xl font-black mb-4 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),s(` Running Tests `)],-1),r(d,{language:`bash`,code:K})]),o(`section`,j,[X[19]||=o(`h2`,{class:`text-2xl font-black mb-6 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),s(` Next Steps `)],-1),o(`div`,M,[(a(),u(l,null,m(Y,i=>r(n(f),{key:i.to,to:i.to,class:`rounded-xl border border-white/8 bg-[#0d0d14] hover:border-violet-500/30 p-5 transition-all group`},{default:e(()=>[o(`div`,N,t(i.icon),1),o(`div`,P,t(i.title),1),o(`div`,F,t(i.desc),1)]),_:2},1032,[`to`])),64))])])])])]))}});export{q as default};