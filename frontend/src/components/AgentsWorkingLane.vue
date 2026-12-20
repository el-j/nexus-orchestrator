<!--
  AgentsWorkingLane: the external agent sessions that are connected (Copilot, Claude Code, Cursor, ...), with
  their project, model and how long they have been quiet. Renders nothing when no agent is connected.
  Props: sessions (AISession[]).
-->
<template>
  <section
    v-if="sessions.length > 0"
    aria-labelledby="agents-working"
    class="rounded-xl border border-white/10 bg-[#12121a] px-4 py-3"
    data-testid="agents-lane"
  >
    <h2
      id="agents-working"
      class="mb-2 text-xs font-semibold uppercase tracking-[0.12em] text-slate-400"
    >
      Agents connected
    </h2>
    <ul class="flex flex-wrap gap-x-6 gap-y-1 text-sm">
      <li v-for="s in sessions" :key="s.id">
        <span
          :class="[
            'mr-1.5 inline-block h-2 w-2 rounded-full',
            s.status === 'active' ? 'bg-emerald-400' : 'bg-yellow-500',
          ]"
          aria-hidden="true"
        ></span>
        <b class="text-white">{{ s.agentName }}</b>
        <span class="text-slate-400">
          · {{ s.projectPath ? baseName(s.projectPath) : '—'
          }}<template v-if="s.modelId"> · {{ s.modelId }}</template> · {{ formatSessionStatus(s) }}
        </span>
      </li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import type { AISession } from '../types/domain';
import { baseName } from '../utils/path';
import { formatSessionStatus } from '../utils/missionFormat';

defineProps<{ sessions: AISession[] }>();
</script>
