<!--
  Operator tab "Brain": whether a project's brain is initialised, how many entries it holds, of which
  kinds, and when it was last updated. The project is typed in; it defaults to the one selected elsewhere.
  No props.
-->
<template>
  <section class="space-y-3 text-sm text-slate-200" data-testid="operator-brain">
    <label class="flex items-center gap-2 text-xs text-slate-400">
      Project
      <input
        v-model="project"
        class="flex-1 rounded border border-white/10 bg-black/30 px-2 py-1 font-mono text-white"
        data-testid="operator-brain-project"
      />
    </label>
    <p v-if="error" class="text-rose-300" data-testid="operator-brain-error">{{ error }}</p>
    <dl v-if="status" class="grid grid-cols-2 gap-x-4 gap-y-1" data-testid="operator-brain-facts">
      <dt class="text-slate-500">Index</dt>
      <dd>{{ status.initialized ? 'initialised' : 'not initialised' }}</dd>
      <dt class="text-slate-500">Entries</dt>
      <dd>{{ status.entryCount }} ({{ kinds }})</dd>
      <dt class="text-slate-500">Tokens</dt>
      <dd>{{ status.totalTokens }}</dd>
      <dt class="text-slate-500">Last updated</dt>
      <dd data-testid="operator-brain-updated">{{ status.lastUpdated ?? 'never' }}</dd>
    </dl>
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
import { computed, onMounted, ref } from 'vue';
import { getBrainStatus } from '../../types/wails';
import { currentProject } from '../../composables/useProjectState';
import type { BrainStatus } from '../../types/domain';

const project = ref(currentProject.value ?? '');
const status = ref<BrainStatus | null>(null);
const error = ref('');
const kinds = computed(() =>
  Object.entries(status.value!.kindCounts) // only shown while a status is loaded
    .map(([k, n]) => `${n} ${k}`)
    .join(', '),
);

/** Reads the brain status of the named project; with none named there is nothing to read. */
async function load() {
  error.value = '';
  if (!project.value) {
    status.value = null;
    return;
  }
  try {
    status.value = await getBrainStatus(project.value);
  } catch (e) {
    status.value = null;
    error.value = e instanceof Error ? e.message : 'The brain status could not be read';
  }
}

onMounted(load);
</script>
