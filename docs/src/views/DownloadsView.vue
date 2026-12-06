<!--
  Downloads page: desktop and CLI release archives per platform (from data/downloads.ts),
  requirements and the install options.
-->
<template>
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
    <!-- Hero -->
    <div class="text-center mb-16 reveal">
      <div
        class="inline-flex items-center gap-2 px-3 py-1.5 rounded-full border border-violet-500/30 bg-violet-500/5 text-sm text-violet-300 mb-6"
      >
        <UiIcon name="download" class="text-xs" />
        Latest release always available on GitHub
      </div>
      <h1 class="text-4xl sm:text-5xl font-black mb-4">
        Download <span class="gradient-text">nexus-orchestrator</span>
      </h1>
      <p class="text-xl text-slate-400 mb-6">
        Get the desktop app or CLI tools for your platform · Free &amp; Open Source (AGPL-3.0)
      </p>

      <!-- Beta/stable version badge -->
      <div v-if="channel === 'beta'" class="flex items-center justify-center gap-3 mb-4">
        <span
          v-if="tagLoading"
          class="inline-flex items-center gap-2 px-3 py-1.5 rounded-full border border-amber-500/30 bg-amber-500/5 text-sm text-amber-400"
        >
          <UiIcon name="spinner" class="animate-spin text-xs" />
          Resolving latest beta release…
        </span>
        <span
          v-else-if="latestTag"
          class="inline-flex items-center gap-2 px-3 py-1.5 rounded-full border border-amber-500/40 bg-amber-500/10 text-sm font-mono text-amber-300"
        >
          <UiIcon name="tag" class="text-xs" />
          {{ latestTag }}
        </span>
        <span
          v-else
          class="inline-flex items-center gap-2 px-3 py-1.5 rounded-full border border-slate-700 bg-slate-800/50 text-sm text-slate-400"
        >
          <UiIcon name="exclamation-circle" class="text-xs" />
          No beta release yet — links point to latest stable
        </span>
      </div>

      <!-- OS Detection badge -->
      <div
        class="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-[#0d0d14] border border-white/10 text-sm"
      >
        <span class="text-slate-400">Detected:</span>
        <span class="font-semibold text-violet-300">{{ detectedOS }}</span>
      </div>
    </div>

    <!-- Desktop App Section -->
    <section class="mb-16">
      <div class="flex items-center gap-3 mb-6 reveal">
        <span class="text-2xl">🖥️</span>
        <h2 class="text-2xl font-black">Desktop App</h2>
        <span
          class="px-2 py-0.5 text-xs rounded-full bg-violet-600/20 border border-violet-500/30 text-violet-300"
          >Recommended</span
        >
      </div>
      <p class="text-slate-500 mb-8 reveal">
        Full UI with built-in HTTP API and MCP server. Best for most users. Keeps its data in
        <code class="text-slate-400">~/.nexus/nexus.db</code>; do not run it next to a separately
        started daemon (both use port 63987).
      </p>

      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div
          v-for="card in desktopCards"
          :key="card.platform + card.arch"
          :class="[
            'reveal rounded-xl border p-6 text-center transition-all group',
            isRecommended(card.osKey)
              ? 'border-violet-500/60 bg-violet-600/5 glow-purple'
              : 'border-white/8 bg-[#0d0d14] hover:border-violet-500/30',
          ]"
        >
          <div class="text-3xl mb-3">{{ card.icon }}</div>
          <div v-if="isRecommended(card.osKey)" class="mb-2">
            <span class="px-2 py-0.5 text-xs rounded-full bg-violet-600 text-white font-bold"
              >Recommended</span
            >
          </div>
          <div class="font-bold text-white mb-1">{{ card.platform }}</div>
          <div class="text-xs text-slate-500 mb-1">{{ card.arch }}</div>
          <div class="text-xs text-slate-600 mb-4">~15 MB</div>
          <a
            :href="card.url"
            class="inline-flex items-center justify-center gap-1.5 w-full py-2 rounded-lg bg-violet-600 hover:bg-violet-500 text-white text-sm font-semibold transition-colors"
          >
            <UiIcon name="download" class="text-xs" />
            {{ card.ext }}
          </a>
        </div>
      </div>
    </section>

    <!-- macOS note: the app is not notarized yet -->
    <section class="mb-16 reveal">
      <div class="rounded-xl border border-amber-500/20 bg-amber-500/5 p-6">
        <h3 class="font-bold text-amber-300 mb-2">
          macOS: “Apple could not verify nexusOrchestrator”
        </h3>
        <p class="text-sm text-amber-200/70 mb-4">
          The app is not notarized with Apple yet, so macOS blocks a copy downloaded in a browser.
          This installer downloads with curl, checks the checksum and installs to
          <code class="text-amber-100">~/Applications</code> without the block:
        </p>
        <CodeBlock language="bash" :code="installDesktopScript" />
        <p class="text-xs text-amber-200/60 mt-4">
          Already downloaded the zip? Run
          <code class="text-amber-100">xattr -dr com.apple.quarantine nexusOrchestrator.app</code>,
          or click “Open Anyway” in System Settings → Privacy &amp; Security after the blocked
          attempt (macOS 15 no longer has right-click → Open).
        </p>
      </div>
    </section>

    <!-- CLI + Daemon Section -->
    <section class="mb-16">
      <div class="flex items-center gap-3 mb-6 reveal">
        <span class="text-2xl">⌨️</span>
        <h2 class="text-2xl font-black">CLI + Daemon</h2>
      </div>
      <p class="text-slate-500 mb-8 reveal">
        Headless daemon and thin CLI client. Ideal for servers, CI pipelines, and scripting.
      </p>

      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5 gap-4">
        <div
          v-for="card in cliCards"
          :key="card.platform + card.arch"
          :class="[
            'reveal rounded-xl border p-5 text-center transition-all',
            isRecommended(card.osKey)
              ? 'border-violet-500/40 bg-violet-600/5'
              : 'border-white/8 bg-[#0d0d14] hover:border-violet-500/20',
          ]"
        >
          <div class="text-2xl mb-2">{{ card.icon }}</div>
          <div class="font-semibold text-white text-sm mb-1">{{ card.platform }}</div>
          <div class="text-xs text-slate-500 mb-3">{{ card.arch }}</div>
          <a
            :href="card.url"
            class="inline-flex items-center justify-center gap-1 w-full py-1.5 rounded-lg border border-violet-500/40 text-violet-300 hover:bg-violet-600/10 text-xs font-semibold transition-colors"
          >
            <UiIcon name="download" class="text-xs" />
            {{ card.ext }}
          </a>
        </div>
      </div>
    </section>

    <!-- VS Code Extension Section -->
    <section class="mb-16">
      <div class="flex items-center gap-3 mb-6 reveal">
        <span class="text-2xl">🔌</span>
        <h2 class="text-2xl font-black">VS Code Extension</h2>
        <span
          class="px-2 py-0.5 text-xs rounded-full bg-cyan-600/20 border border-cyan-500/30 text-cyan-300"
          >New</span
        >
      </div>
      <p class="text-slate-500 mb-8 reveal">
        Task queue with live output, plan view, brain commands and the editor's models as providers
        — and it connects the editor's own agent to Nexus (VS Code 1.101+ through its MCP support,
        Antigravity through its MCP config). Requires VS Code 1.99+ and a running nexus daemon.
      </p>
      <div class="max-w-xs reveal">
        <div
          class="rounded-xl border border-white/8 bg-[#0d0d14] hover:border-cyan-500/30 p-6 text-center transition-all"
        >
          <div class="text-3xl mb-3">🔌</div>
          <div class="font-bold text-white mb-1">VS Code</div>
          <div class="text-xs text-slate-500 mb-1">1.99+</div>
          <div class="text-xs text-slate-600 mb-4">~2 MB</div>
          <a
            :href="vsixURL"
            class="inline-flex items-center justify-center gap-1.5 w-full py-2 rounded-lg border border-cyan-500/40 text-cyan-300 hover:bg-cyan-600/10 text-sm font-semibold transition-colors"
          >
            <UiIcon name="download" class="text-xs" />
            .vsix
          </a>
        </div>
      </div>
      <p class="text-xs text-slate-600 mt-4 reveal">
        Or install from the command line:
        <code class="text-slate-400">code --install-extension nexus-orchestrator.vsix</code>
      </p>
    </section>

    <!-- Quick Install -->
    <section class="mb-16 reveal">
      <div class="flex items-center gap-3 mb-6">
        <span class="text-2xl">⚡</span>
        <h2 class="text-2xl font-black">Quick Install</h2>
      </div>
      <div class="rounded-xl border border-white/8 bg-[#0d0d14] p-8 text-center">
        <p class="text-slate-400 mb-4">Install the latest CLI + Daemon with a single command:</p>
        <CodeBlock language="bash" :code="installScript" />
        <p class="text-xs text-slate-600 mt-4">
          Detects your OS and architecture automatically. Installs to
          <code class="text-slate-400">~/.local/bin</code>.
        </p>
      </div>
    </section>

    <!-- Verify Section -->
    <section class="mb-16 reveal">
      <div class="flex items-center gap-3 mb-6">
        <span class="text-2xl">🔒</span>
        <h2 class="text-2xl font-black">Verify Your Download</h2>
      </div>
      <p class="text-slate-500 mb-6">
        Each release includes <code class="text-slate-300">SHA256SUMS.txt</code> with SHA-256 hashes
        for every archive.
      </p>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-4">
        <div class="rounded-xl border border-white/8 bg-[#0d0d14] p-6">
          <div class="flex items-center gap-2 mb-3">
            <span class="text-xl">🍎</span>
            <h3 class="font-bold text-white">macOS / Linux</h3>
          </div>
          <CodeBlock language="bash" :code="verifyMac" />
        </div>
        <div class="rounded-xl border border-white/8 bg-[#0d0d14] p-6">
          <div class="flex items-center gap-2 mb-3">
            <span class="text-xl">🐧</span>
            <h3 class="font-bold text-white">Linux (sha256sum)</h3>
          </div>
          <CodeBlock language="bash" :code="verifyLinux" />
        </div>
        <div class="rounded-xl border border-white/8 bg-[#0d0d14] p-6">
          <div class="flex items-center gap-2 mb-3">
            <span class="text-xl">🪟</span>
            <h3 class="font-bold text-white">Windows (PowerShell)</h3>
          </div>
          <CodeBlock language="powershell" :code="verifyWin" />
        </div>
      </div>
    </section>

    <!-- System Requirements -->
    <section class="mb-16 reveal">
      <div class="flex items-center gap-3 mb-6">
        <span class="text-2xl">📋</span>
        <h2 class="text-2xl font-black">System Requirements</h2>
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div
          v-for="req in requirements"
          :key="req.title"
          class="rounded-xl border border-white/8 bg-[#0d0d14] p-6"
        >
          <div class="text-2xl mb-3">{{ req.icon }}</div>
          <h3 class="font-bold text-white mb-3">{{ req.title }}</h3>
          <ul class="space-y-1.5 list-none p-0">
            <li
              v-for="item in req.items"
              :key="item"
              class="text-xs text-slate-500 flex items-start gap-1.5"
            >
              <UiIcon name="check" class="text-violet-500 text-xs mt-0.5 flex-shrink-0" />
              <span v-html="item"></span>
            </li>
          </ul>
        </div>
      </div>
    </section>

    <!-- What's Included -->
    <section class="mb-16 reveal">
      <div class="flex items-center gap-3 mb-6">
        <span class="text-2xl">📦</span>
        <h2 class="text-2xl font-black">What's Included</h2>
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <div
          v-for="pkg in packages"
          :key="pkg.title"
          class="rounded-xl border border-white/8 bg-[#0d0d14] hover:border-violet-500/20 p-6 transition-all"
        >
          <h3 class="font-bold text-white mb-4 flex items-center gap-2">
            <span class="text-lg">{{ pkg.icon }}</span>
            {{ pkg.title }}
          </h3>
          <ul class="space-y-2 list-none p-0">
            <li
              v-for="item in pkg.items"
              :key="item"
              class="text-sm text-slate-400 flex items-start gap-2"
            >
              <UiIcon name="check-circle" class="text-emerald-500 text-xs mt-0.5 flex-shrink-0" />
              <span v-html="item"></span>
            </li>
          </ul>
        </div>
      </div>
    </section>

    <!-- CTA links -->
    <div class="text-center reveal">
      <RouterLink
        to="/getting-started"
        class="inline-flex items-center gap-2 px-6 py-3 rounded-xl bg-violet-600 hover:bg-violet-500 text-white font-bold transition-all mr-3"
      >
        Getting Started Guide <UiIcon name="arrow-right" class="text-xs" />
      </RouterLink>
      <a
        href="https://github.com/el-j/nexus-orchestrator"
        target="_blank"
        rel="noopener"
        class="inline-flex items-center gap-2 px-6 py-3 rounded-xl border border-white/10 hover:border-violet-500/40 text-slate-300 hover:text-white font-bold transition-all"
      >
        <UiIcon name="github" /> View Source on GitHub
      </a>
    </div>
  </div>
</template>

<script setup lang="ts">
import UiIcon from '../ui/UiIcon.vue';
import { RouterLink } from 'vue-router';
import CodeBlock from '../components/CodeBlock.vue';
import { requirements, packages } from '../data/downloads';
import { useDownloads } from '../composables/useDownloads';

const {
  channel,
  detectedOS,
  latestTag,
  tagLoading,
  isRecommended,
  vsixURL,
  desktopCards,
  cliCards,
  installScript,
  installDesktopScript,
  verifyMac,
  verifyLinux,
  verifyWin,
} = useDownloads();
</script>
