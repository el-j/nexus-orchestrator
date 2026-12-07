<!--
  Operator tab "Runner": the task being executed now, or the last one that ran, with its status and log,
  and a cancel button while it is queued or running.
  No props.
-->
<template>
  <section class="space-y-3 text-sm text-slate-200" data-testid="operator-runner">
    <p v-if="error" class="text-rose-300" data-testid="operator-runner-error">{{ error }}</p>
    <p v-if="!task && !error" class="text-slate-500" data-testid="operator-idle">
      No task has run.
    </p>
    <div v-if="task" data-testid="operator-task">
      <p class="font-mono text-xs">
        {{ running ? 'Running' : 'Last' }}: {{ task.status }} · {{ task.id }}
      </p>
      <p class="text-slate-400">{{ task.instruction }}</p>
      <pre
        class="mt-2 max-h-64 overflow-auto rounded bg-black/40 p-2 text-xs"
        data-testid="operator-logs"
        >{{ task.logs || '(no log yet)' }}</pre
      >
      <button
        v-if="cancellable"
        type="button"
        class="mt-2 text-xs text-rose-300"
        data-testid="operator-cancel"
        @click="cancel"
      >
        Cancel task
      </button>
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
import { computed, onMounted, ref } from 'vue';
import { cancelTask, getAllTasks } from '../../types/wails';
import type { Task } from '../../types/domain';

const task = ref<Task | null>(null);
const error = ref('');
const running = computed(() => task.value?.status === 'PROCESSING');
const cancellable = computed(() => running.value || task.value?.status === 'QUEUED');

/** Picks the task being processed, else the most recently updated one. */
async function load() {
  error.value = '';
  try {
    const all = await getAllTasks();
    const byUpdate = [...all].sort((a, b) => b.updatedAt.localeCompare(a.updatedAt));
    task.value = all.find((t) => t.status === 'PROCESSING') ?? byUpdate[0] ?? null;
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'The task list could not be read';
  }
}

/** Cancels the shown task and reloads; a refusal is shown. */
async function cancel() {
  try {
    await cancelTask(task.value!.id); // the button exists only while a task is shown
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'The task could not be cancelled';
    return;
  }
  await load();
}

onMounted(load);
</script>
