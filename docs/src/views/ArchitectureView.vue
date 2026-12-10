<!--
  Architecture page: the hexagonal layout, ports and adapters, rendered from docs/architecture.md.
-->
<template>
  <DocPage :toc="toc" spaced>
    <!-- Hero -->
    <div class="reveal">
      <div
        class="inline-flex items-center gap-2 px-3 py-1.5 rounded-full border border-violet-500/30 bg-violet-500/5 text-sm text-violet-300 mb-4"
      >
        <UiIcon name="sitemap" class="text-xs" />
        Ports &amp; Adapters
      </div>
      <h1 class="text-4xl font-black mb-4"><span class="gradient-text">Architecture</span></h1>
      <p class="text-lg text-slate-400">
        nexus-orchestrator follows hexagonal architecture with strict inward dependency rules.
      </p>
    </div>

    <!-- Hexagonal Architecture -->
    <section id="hexagonal" class="reveal">
      <h2 class="text-2xl font-black mb-4 flex items-center gap-2">
        <span class="text-violet-400">#</span> Hexagonal Architecture
      </h2>
      <p class="text-slate-400 text-sm mb-6">
        The core business logic never imports adapter code — all external concerns are abstracted
        behind interfaces.
      </p>
      <div class="rounded-xl border border-white/8 bg-[#0a0a10] p-6 overflow-x-auto mb-6">
        <pre class="!border-0 !bg-transparent !p-0 text-xs text-slate-400">{{ fullDiagram }}</pre>
      </div>
      <p class="text-slate-400 text-sm">
        The dependency flow is strictly <strong class="text-white">inward</strong>:
      </p>
      <div class="rounded-xl border border-white/8 bg-[#0a0a10] p-4 mt-3">
        <pre class="!border-0 !bg-transparent !p-0 text-xs text-violet-300">
inbound adapters → core services → ports ← outbound adapters</pre
        >
      </div>
    </section>

    <!-- Domain Layer -->
    <section id="domain" class="reveal">
      <h2 class="text-2xl font-black mb-4 flex items-center gap-2">
        <span class="text-violet-400">#</span> Domain Layer
      </h2>
      <p class="text-slate-400 text-sm mb-6">Pure Go types with no framework imports.</p>

      <h3 class="text-lg font-bold mb-3 text-slate-200">Task Entity</h3>
      <p class="text-slate-500 text-sm mb-3">
        The central entity representing a single unit of AI work:
      </p>
      <DocTable :headers="['Field', 'Type', 'Description']" :rows="taskFields">
        <template #row="{ row: row }">
          <td class="px-4 py-2.5 font-mono text-violet-300 text-xs">{{ row.field }}</td>
          <td class="px-4 py-2.5 font-mono text-cyan-400 text-xs">{{ row.type }}</td>
          <td class="px-4 py-2.5 text-slate-400 text-xs">{{ row.desc }}</td>
        </template>
      </DocTable>
    </section>

    <!-- TaskStatus Lifecycle -->
    <section id="status-lifecycle" class="reveal">
      <h2 class="text-2xl font-black mb-4 flex items-center gap-2">
        <span class="text-violet-400">#</span> TaskStatus Lifecycle
      </h2>
      <div class="rounded-xl border border-white/8 bg-[#0a0a10] p-6 mb-6 overflow-x-auto">
        <pre class="!border-0 !bg-transparent !p-0 text-xs text-slate-400">{{ statusDiagram }}</pre>
      </div>

      <DocTable :headers="['Status', 'Description']" :rows="statusRows">
        <template #row="{ row: row }">
          <td class="px-4 py-2.5">
            <span
              :class="`inline-block px-2 py-0.5 rounded text-xs font-mono font-bold ${row.color}`"
              >{{ row.status }}</span
            >
          </td>
          <td class="px-4 py-2.5 text-slate-400 text-xs">{{ row.desc }}</td>
        </template>
      </DocTable>
    </section>

    <!-- CommandType -->
    <section id="command-type" class="reveal">
      <h2 class="text-2xl font-black mb-4 flex items-center gap-2">
        <span class="text-violet-400">#</span> CommandType
      </h2>
      <DocTable :headers="['Command', 'Description']" :rows="commandRows">
        <template #row="{ row: row }">
          <td class="px-4 py-2.5 font-mono text-violet-300 text-xs">{{ row.cmd }}</td>
          <td class="px-4 py-2.5 text-slate-400 text-xs">{{ row.desc }}</td>
        </template>
      </DocTable>
    </section>

    <!-- Port Contracts -->
    <section id="ports" class="reveal">
      <h2 class="text-2xl font-black mb-4 flex items-center gap-2">
        <span class="text-violet-400">#</span> Port Contracts
      </h2>
      <p class="text-slate-500 text-sm mb-6">
        All external dependencies are abstracted behind Go interfaces in
        <code class="text-slate-300">internal/core/ports/ports.go</code>.
      </p>

      <div class="space-y-6">
        <div
          v-for="port in ports"
          :key="port.name"
          class="rounded-xl border border-white/8 bg-[#0d0d14] overflow-hidden"
        >
          <div
            class="px-4 py-3 bg-[#14141f] border-b border-white/5 flex items-center justify-between"
          >
            <span class="font-mono text-sm font-bold text-violet-300">{{ port.name }}</span>
            <span class="text-xs text-slate-500">{{ port.direction }} Port</span>
          </div>
          <div class="p-4">
            <p class="text-xs text-slate-500 mb-3">{{ port.desc }}</p>
            <CodeBlock language="go" :code="port.code" />
          </div>
        </div>
      </div>
    </section>

    <!-- Adapters -->
    <section id="adapters" class="reveal">
      <h2 class="text-2xl font-black mb-4 flex items-center gap-2">
        <span class="text-violet-400">#</span> Adapters
      </h2>

      <h3 class="text-lg font-bold mb-3 text-slate-200">Inbound Adapters</h3>
      <DocTable
        class="mb-8"
        :headers="['Adapter', 'Package', 'Protocol', 'Default Port']"
        :rows="inboundAdapters"
      >
        <template #row="{ row: row }">
          <td class="px-4 py-2.5 font-semibold text-white text-xs">{{ row.adapter }}</td>
          <td class="px-4 py-2.5 font-mono text-cyan-400 text-xs">{{ row.pkg }}</td>
          <td class="px-4 py-2.5 text-slate-400 text-xs">{{ row.proto }}</td>
          <td class="px-4 py-2.5 font-mono text-violet-300 text-xs">{{ row.port }}</td>
        </template>
      </DocTable>

      <h3 class="text-lg font-bold mb-3 text-slate-200">Outbound Adapters</h3>
      <DocTable :headers="['Adapter', 'Package', 'Backend']" :rows="outboundAdapters">
        <template #row="{ row: row }">
          <td class="px-4 py-2.5 font-semibold text-white text-xs">{{ row.adapter }}</td>
          <td class="px-4 py-2.5 font-mono text-cyan-400 text-xs">{{ row.pkg }}</td>
          <td class="px-4 py-2.5 text-slate-400 text-xs">{{ row.backend }}</td>
        </template>
      </DocTable>
    </section>

    <!-- Concurrency -->
    <section id="concurrency" class="reveal">
      <h2 class="text-2xl font-black mb-4 flex items-center gap-2">
        <span class="text-violet-400">#</span> Concurrency Model
      </h2>
      <div class="space-y-3">
        <div
          v-for="point in concurrencyPoints"
          :key="point"
          class="flex items-start gap-3 rounded-xl border border-white/5 bg-[#0d0d14] p-4"
        >
          <UiIcon name="check-circle" class="text-emerald-500 text-sm mt-0.5 flex-shrink-0" />
          <p class="text-sm text-slate-400" v-html="point"></p>
        </div>
      </div>
    </section>

    <!-- Monorepo Packages -->
    <section id="monorepo" class="reveal">
      <h2 class="text-2xl font-black mb-4 flex items-center gap-2">
        <span class="text-violet-400">#</span> Monorepo Packages &amp; Standalone CLIs
      </h2>
      <p class="text-slate-400 text-sm mb-6">
        The monorepo decouples core capabilities into standalone libraries and micro-CLIs that can
        run independently in CI/CD or together in the orchestrator:
      </p>
      <DocTable :headers="['Package / Binary', 'Kind', 'Description']" :rows="monorepoPackages">
        <template #row="{ row: row }">
          <td class="px-4 py-2.5 font-mono text-violet-300 text-xs">{{ row.name }}</td>
          <td class="px-4 py-2.5 font-semibold text-cyan-400 text-xs">{{ row.type }}</td>
          <td class="px-4 py-2.5 text-slate-400 text-xs">{{ row.desc }}</td>
        </template>
      </DocTable>
    </section>
  </DocPage>
</template>

<script setup lang="ts">
import DocTable from '../components/DocTable.vue';
import UiIcon from '../ui/UiIcon.vue';
import CodeBlock from '../components/CodeBlock.vue';
import DocPage from '../components/DocPage.vue';
import {
  commandRows,
  concurrencyPoints,
  inboundAdapters,
  monorepoPackages,
  outboundAdapters,
  ports,
  statusRows,
  taskFields,
} from '../data/architecture';

const toc = [
  { id: 'hexagonal', label: 'Hexagonal Architecture' },
  { id: 'domain', label: 'Domain Layer' },
  { id: 'status-lifecycle', label: 'Status Lifecycle' },
  { id: 'command-type', label: 'CommandType' },
  { id: 'ports', label: 'Port Contracts' },
  { id: 'adapters', label: 'Adapters' },
  { id: 'concurrency', label: 'Concurrency Model' },
  { id: 'monorepo', label: 'Monorepo Packages' },
];

const fullDiagram = `┌───────────────────────────────────────────────────────────┐
│                     Inbound Adapters                       │
│  HTTP API (chi)  │  MCP (JSON-RPC)  │  CLI  │  Wails GUI │
├───────────────────────────────────────────────────────────┤
│                      Core Services                         │
│         OrchestratorService   │   DiscoveryService         │
├───────────────────────────────────────────────────────────┤
│                     Port Interfaces                        │
│  Orchestrator │ LLMClient │ TaskRepo │ FileWriter │ Sess  │
├───────────────────────────────────────────────────────────┤
│                    Outbound Adapters                       │
│  LM Studio │ Ollama │ OpenAI │ Anthropic │ SQLite  │  FS  │
└───────────────────────────────────────────────────────────┘`;

const statusDiagram = `          ┌──────────┐
          │  QUEUED   │
          └────┬─────┘
               │
          ┌────▼─────┐
          │PROCESSING │
          └────┬─────┘
               │
    ┌──────────┼──────────┬────────────┐
    ▼          ▼          ▼            ▼
COMPLETED   FAILED   TOO_LARGE   NO_PROVIDER

   WAITING (all providers cooling down) → QUEUED at the reset
              CANCELLED (from QUEUED or WAITING)`;
</script>
