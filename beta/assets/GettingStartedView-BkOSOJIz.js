import{C as e,D as t,T as n,_ as r,a as i,b as a,d as o,f as s,g as c,l,m as u,n as d,o as f,v as p,x as m}from"./app-DEXkeCHb.js";import{t as h}from"./DocPage-D7P8rLTZ.js";var g={class:`reveal`},_={class:`inline-flex items-center gap-2 px-3 py-1.5 rounded-full border border-violet-500/30 bg-violet-500/5 text-sm text-violet-300 mb-4`},v={id:`installation`,class:`reveal`},y={id:`starting-daemon`,class:`reveal`},b={id:`connect-agents`,class:`reveal`},x={id:`first-task`,class:`reveal`},S={id:`task-management`,class:`reveal`},C={id:`providers`,class:`reveal`},w={id:`dashboard`,class:`reveal`},T={class:`rounded-xl border border-white/8 bg-[#0d0d14] p-6`},E={class:`space-y-2 list-none p-0`},D={id:`testing`,class:`reveal`},O={id:`next-steps`,class:`reveal`},k={class:`grid grid-cols-1 sm:grid-cols-3 gap-4`},A={class:`text-xl mb-2`},j={class:`font-bold text-white text-sm mb-1 group-hover:text-violet-300 transition-colors`},M={class:`text-xs text-slate-500`},N=`# macOS desktop app (no Gatekeeper dialog), or the CLI + daemon on any system
curl -sSfL https://raw.githubusercontent.com/el-j/nexus-orchestrator/main/scripts/install.sh | sh -s -- --desktop
curl -sSfL https://raw.githubusercontent.com/el-j/nexus-orchestrator/main/scripts/install.sh | sh

# Or from source: one command builds and starts everything
git clone https://github.com/el-j/nexus-orchestrator.git
cd nexus-orchestrator
nvm use          # Node >= 22 builds the full UI
make start`,P=`# Which agents on this machine can call Nexus? (changes nothing)
nexus-cli connect

# Connect them: Antigravity, Cursor, Claude Code
nexus-cli connect --write`,F=`# Start with default settings
./nexus-daemon
# HTTP API:   http://127.0.0.1:63987
# MCP server: http://127.0.0.1:63988/mcp
# Full UI:    http://127.0.0.1:63987/app/   (light dashboard: /ui)`,I=`# Use environment variables for custom settings (default database: ~/.nexus/nexus.db)
NEXUS_DB_PATH=/path/to/nexus.db \\
NEXUS_LISTEN_ADDR=:8080 \\
NEXUS_MCP_ADDR=:8081 \\
./nexus-daemon`,L=`# OpenAI
NEXUS_OPENAI_API_KEY=sk-... NEXUS_OPENAI_MODEL=gpt-4o-mini ./nexus-daemon

# Anthropic
NEXUS_ANTHROPIC_API_KEY=sk-ant-... NEXUS_ANTHROPIC_MODEL=claude-3-5-sonnet-20241022 ./nexus-daemon

# GitHub Copilot
NEXUS_GITHUBCOPILOT_TOKEN=ghu_... NEXUS_GITHUBCOPILOT_MODEL=gpt-4o ./nexus-daemon`,R=`# Submit a code-generation task
curl -s -X POST http://localhost:63987/api/tasks \\
  -H "Content-Type: application/json" \\
  -d '{
    "projectPath": "'$PWD'",
    "targetFile": "hello.go",
    "instruction": "Write a Go function that returns Hello World"
  }' | jq .`,z=`{
  "task_id": "a1b2c3d4-...",
  "status": "QUEUED"
}`,B=`# Get task by ID
curl -s http://localhost:63987/api/tasks/TASK_ID | jq .

# List all pending tasks
curl -s http://localhost:63987/api/tasks | jq .`,V=`curl -X DELETE http://localhost:63987/api/tasks/TASK_ID
# Returns 204 No Content on success`,H=`# List all providers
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
curl -X DELETE http://localhost:63987/api/providers/My%20OpenAI`,U=`# Full test suite with race detection
CGO_ENABLED=1 go test -race ./...

# Service tests only
CGO_ENABLED=1 go test ./internal/core/services/...

# Lint
go vet ./...`,W=p({__name:`GettingStartedView`,setup(p){let W=[{id:`prerequisites`,label:`Prerequisites`},{id:`installation`,label:`Installation`},{id:`starting-daemon`,label:`Starting the Daemon`},{id:`connect-agents`,label:`Connect Your Agents`},{id:`first-task`,label:`Your First Task`},{id:`task-management`,label:`Task Management`},{id:`providers`,label:`Managing Providers`},{id:`dashboard`,label:`Using the Dashboard`},{id:`testing`,label:`Running Tests`},{id:`next-steps`,label:`Next Steps`}],G=[`Mission Control: active work, recent completions, agents and providers, task submission`,`Live output of a running task while the model writes it`,`Projects: activity, plans, history, backlog and the project brain as tabs`,`Each task says who ran it: Nexus on a provider, or an agent that only reported a status`],K=[{icon:`⚡`,title:`Standalone CLIs & Microservices`,desc:`Run RAG (nexus-brain), LLM Gateway (nexus-router), and Runner Gates (nexus-runner) independently`,to:`/guides/standalone-clis`},{icon:`📡`,title:`API Reference`,desc:`Full HTTP and MCP endpoint docs`,to:`/api-reference`},{icon:`🔌`,title:`MCP Integration`,desc:`Connect Claude Code, Cursor, Antigravity and Claude Desktop`,to:`/mcp-integration`},{icon:`🏗️`,title:`Architecture`,desc:`Understand the hexagonal design`,to:`/architecture`}];return(p,q)=>(a(),s(h,{toc:W,spaced:``},{default:e(()=>[o(`div`,g,[o(`div`,_,[r(i,{name:`book`,class:`text-xs`}),q[0]||=c(` Step-by-step guide `,-1)]),q[1]||=o(`h1`,{class:`text-4xl font-black mb-4`},[c(`Getting `),o(`span`,{class:`gradient-text`},`Started`)],-1),q[2]||=o(`p`,{class:`text-lg text-slate-400`},` Be up and running with nexus-orchestrator in under 5 minutes. `,-1)]),q[20]||=o(`section`,{id:`prerequisites`,class:`reveal`},[o(`h2`,{class:`text-2xl font-black mb-6 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),c(` Prerequisites `)]),o(`div`,{class:`grid grid-cols-1 sm:grid-cols-3 gap-4 mb-6`},[o(`div`,{class:`rounded-xl border border-white/8 bg-[#0d0d14] p-4`},[o(`div`,{class:`text-lg mb-2`},`🔷`),o(`div`,{class:`font-bold text-white text-sm mb-1`},`Go 1.27+`),o(`div`,{class:`text-xs text-slate-500`},`With CGO_ENABLED=1 and a C compiler (gcc/clang)`)]),o(`div`,{class:`rounded-xl border border-white/8 bg-[#0d0d14] p-4`},[o(`div`,{class:`text-lg mb-2`},`🗄️`),o(`div`,{class:`font-bold text-white text-sm mb-1`},`C Compiler`),o(`div`,{class:`text-xs text-slate-500`},`Required by go-sqlite3 (gcc or clang)`)]),o(`div`,{class:`rounded-xl border border-white/8 bg-[#0d0d14] p-4`},[o(`div`,{class:`text-lg mb-2`},`🤖`),o(`div`,{class:`font-bold text-white text-sm mb-1`},`LLM Provider`),o(`div`,{class:`text-xs text-slate-500`},`LM Studio, Ollama, or cloud API keys`)])]),o(`div`,{class:`rounded-xl border border-amber-500/20 bg-amber-500/5 p-4 text-sm text-amber-300`},[o(`strong`,null,`Provider options:`),o(`ul`,{class:`mt-2 space-y-1 list-disc list-inside text-amber-400/80`},[o(`li`,null,[o(`a`,{href:`https://lmstudio.ai/`,target:`_blank`,rel:`noopener`,class:`underline`},`LM Studio`),c(` running on 127.0.0.1:1234 `)]),o(`li`,null,[o(`a`,{href:`https://ollama.ai/`,target:`_blank`,rel:`noopener`,class:`underline`},`Ollama`),c(` running on 127.0.0.1:11434 `)]),o(`li`,null,`Cloud API keys for OpenAI, Anthropic, or GitHub Copilot`)])])],-1),o(`section`,v,[q[3]||=o(`h2`,{class:`text-2xl font-black mb-6 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),c(` Installation `)],-1),r(d,{language:`bash`,code:N})]),o(`section`,y,[q[4]||=o(`h2`,{class:`text-2xl font-black mb-4 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),c(` Starting the Daemon `)],-1),r(d,{language:`bash`,code:F}),q[5]||=o(`h3`,{class:`text-lg font-bold mt-8 mb-3 text-slate-200`},`Custom Configuration`,-1),r(d,{language:`bash`,code:I}),q[6]||=o(`h3`,{class:`text-lg font-bold mt-8 mb-3 text-slate-200`},`Cloud Provider Configuration`,-1),r(d,{language:`bash`,code:L})]),o(`section`,b,[q[7]||=o(`h2`,{class:`text-2xl font-black mb-4 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),c(` Connect Your Agents `)],-1),q[8]||=o(`p`,{class:`text-slate-400 text-sm mb-4`},` An agent that cannot call Nexus tools can only work around them, for example by editing the database by hand, and then Nexus shows state it never ran. Connect the agents on your machine once: `,-1),r(d,{language:`bash`,code:P}),q[9]||=o(`p`,{class:`text-slate-500 text-sm mt-3`},[c(` With the VS Code extension installed, the editor's own agent is connected for you (VS Code 1.101+ through its MCP support, Antigravity after one prompt). Then `),o(`code`,{class:`text-violet-300`},`make init-project PROJECT=/path/to/repo`),c(` teaches Nexus the project, and every session starts with its briefing. `)],-1)]),o(`section`,x,[q[10]||=o(`h2`,{class:`text-2xl font-black mb-4 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),c(` Submitting Your First Task `)],-1),r(d,{language:`bash`,code:R}),q[11]||=o(`p`,{class:`text-slate-500 text-sm mt-3 mb-2`},`Response:`,-1),r(d,{language:`json`,code:z})]),o(`section`,S,[q[12]||=o(`h2`,{class:`text-2xl font-black mb-4 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),c(` Task Management `)],-1),q[13]||=o(`h3`,{class:`text-lg font-bold mb-3 text-slate-200`},`Checking Task Status`,-1),r(d,{language:`bash`,code:B}),q[14]||=o(`h3`,{class:`text-lg font-bold mt-6 mb-3 text-slate-200`},`Cancelling a Task`,-1),r(d,{language:`bash`,code:V})]),o(`section`,C,[q[15]||=o(`h2`,{class:`text-2xl font-black mb-4 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),c(` Managing Providers at Runtime `)],-1),r(d,{language:`bash`,code:H})]),o(`section`,w,[q[17]||=o(`h2`,{class:`text-2xl font-black mb-4 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),c(` Using the UI `)],-1),o(`div`,T,[q[16]||=o(`p`,{class:`text-slate-400 text-sm mb-3`},[c(` Open `),o(`code`,{class:`text-violet-300`},`http://localhost:63987/app/`),c(` in your browser (the daemon embeds the full UI when built with Node 22; otherwise `),o(`code`,{class:`text-violet-300`},`/ui`),c(` is a light dashboard): `)],-1),o(`ul`,E,[(a(),u(l,null,m(G,e=>o(`li`,{key:e,class:`flex items-start gap-2 text-sm text-slate-400`},[r(i,{name:`check-circle`,class:`text-emerald-500 text-xs mt-0.5 flex-shrink-0`}),c(` `+t(e),1)])),64))])])]),o(`section`,D,[q[18]||=o(`h2`,{class:`text-2xl font-black mb-4 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),c(` Running Tests `)],-1),r(d,{language:`bash`,code:U})]),o(`section`,O,[q[19]||=o(`h2`,{class:`text-2xl font-black mb-6 flex items-center gap-2`},[o(`span`,{class:`text-violet-400`},`#`),c(` Next Steps `)],-1),o(`div`,k,[(a(),u(l,null,m(K,i=>r(n(f),{key:i.to,to:i.to,class:`rounded-xl border border-white/8 bg-[#0d0d14] hover:border-violet-500/30 p-5 transition-all group`},{default:e(()=>[o(`div`,A,t(i.icon),1),o(`div`,j,t(i.title),1),o(`div`,M,t(i.desc),1)]),_:2},1032,[`to`])),64))])])]),_:1}))}});export{W as default};