<!--
  Operator tab "Router": provider health, the routing order for a role in a project with cooldowns, and
  the last day's token use. The project is typed in; it defaults to the one selected elsewhere.
  No props.
-->
<template>
  <section class="space-y-3 text-sm text-slate-200" data-testid="operator-router">
    <p v-if="error" class="text-rose-300" data-testid="operator-router-error">{{ error }}</p>
    <ul class="space-y-1" data-testid="operator-providers">
      <li v-for="p in providers" :key="p.name" class="font-mono text-xs">
        {{ p.active ? 'up' : 'down' }} · {{ p.name }} · {{ p.activeModel || '—' }}
      </li>
    </ul>
    <label class="flex items-center gap-2 text-xs text-slate-400">
      Project
      <input
        v-model="project"
        class="flex-1 rounded border border-white/10 bg-black/30 px-2 py-1 font-mono text-white"
        data-testid="operator-project"
      />
    </label>
    <ol v-if="order.length" class="space-y-1" data-testid="operator-order">
      <li v-for="e in order" :key="e.position" class="font-mono text-xs">
        {{ e.position }}. {{ e.provider }} {{ e.model || '' }}
        <span v-if="e.coolingUntil" class="text-amber-300">cooling until {{ e.coolingUntil }}</span>
      </li>
    </ol>
    <p v-if="usage" class="text-xs text-slate-400" data-testid="operator-usage">
      Last 24 h: {{ usage.totals.calls }} calls,
      {{ usage.totals.inputTokens + usage.totals.outputTokens }} tokens
    </p>
    <button
      type="button"
      class="text-xs text-violet-300"
      data-testid="operator-refresh"
      @click="load"
    >
      Refresh
    </button>
  </section>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { getProviders, getRouting, getUsage } from '../../types/wails';
import { currentProject } from '../../composables/useProjectState';
import type { ProviderInfo, RoutingEntry, UsageReport } from '../../types/domain';

const providers = ref<ProviderInfo[]>([]);
const order = ref<RoutingEntry[]>([]);
const usage = ref<UsageReport | null>(null);
const project = ref(currentProject.value ?? '');
const error = ref('');

/** Reads providers, usage and, when a project is named, the routing order. */
async function load() {
  error.value = '';
  try {
    providers.value = await getProviders();
    usage.value = await getUsage('24h');
    order.value = project.value ? (await getRouting(project.value)).order : [];
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'The router state could not be read';
  }
}

onMounted(load);
</script>
