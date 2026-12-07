<!--
  Operator tab "Daemon": what the daemon is (version, API version, auth), whether it answers, how many
  tasks wait or run, and the most recent failures. Works without any other service.
  No props.
-->
<template>
  <section class="space-y-3 text-sm text-slate-200" data-testid="operator-daemon">
    <p v-if="error" class="text-rose-300" data-testid="operator-daemon-error">{{ error }}</p>
    <dl v-if="caps" class="grid grid-cols-2 gap-x-4 gap-y-1" data-testid="operator-daemon-facts">
      <dt class="text-slate-500">Version</dt>
      <dd data-testid="operator-version">{{ caps.build.version }} ({{ caps.build.commit }})</dd>
      <dt class="text-slate-500">API</dt>
      <dd>{{ caps.apiVersion }}</dd>
      <dt class="text-slate-500">Auth</dt>
      <dd>{{ caps.auth.active }}</dd>
      <dt class="text-slate-500">Health</dt>
      <dd data-testid="operator-health">{{ healthy ? 'answering' : 'not answering' }}</dd>
      <dt class="text-slate-500">Queue</dt>
      <dd data-testid="operator-queue">{{ queued }} waiting, {{ running }} running</dd>
    </dl>
    <div>
      <h3 class="text-xs font-semibold uppercase tracking-wider text-slate-400">Recent errors</h3>
      <p v-if="errors.length === 0" class="text-slate-500" data-testid="operator-no-errors">
        None.
      </p>
      <ul v-else class="space-y-1" data-testid="operator-errors">
        <li v-for="t in errors" :key="t.id" class="font-mono text-xs">
          {{ t.status }} · {{ t.id }} · {{ t.instruction }}
        </li>
      </ul>
    </div>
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
import { getAllTasks, getCapabilities, request } from '../../types/wails';
import type { DaemonCapabilities, Task } from '../../types/domain';

const FAILED = new Set(['FAILED', 'NO_PROVIDER', 'TOO_LARGE']);
const caps = ref<DaemonCapabilities | null>(null);
const healthy = ref(false);
const queued = ref(0);
const running = ref(0);
const errors = ref<Task[]>([]);
const error = ref('');

/** Reads capabilities, health and the task list; one failure is shown, the rest still load. */
async function load() {
  error.value = '';
  try {
    caps.value = await getCapabilities();
    await request('GET', '/api/health');
    healthy.value = true;
  } catch (e) {
    healthy.value = false;
    error.value = e instanceof Error ? e.message : 'The daemon did not answer';
  }
  try {
    const tasks = await getAllTasks();
    queued.value = tasks.filter((t) => t.status === 'QUEUED').length;
    running.value = tasks.filter((t) => t.status === 'PROCESSING').length;
    errors.value = tasks
      .filter((t) => FAILED.has(t.status))
      .slice(-10)
      .reverse();
  } catch {
    errors.value = [];
  }
}

onMounted(load);
</script>
