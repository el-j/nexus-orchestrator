<!--
  DraftsLane: tasks that are saved as drafts or sit in the backlog, each with a Promote button that queues it.
  Renders nothing when there are none.
  Props: tasks (DRAFT and BACKLOG tasks), promoting (id of the task being promoted, or null).
  Emits: open(task), promote(id).
-->
<template>
  <section
    v-if="tasks.length > 0"
    aria-labelledby="drafts-lane"
    class="rounded-xl border border-white/10 bg-[#12121a] p-4"
    data-testid="drafts-lane"
  >
    <h2
      id="drafts-lane"
      class="mb-3 text-xs font-semibold uppercase tracking-[0.12em] text-slate-400"
    >
      Drafts and backlog <span class="ml-1 text-white">{{ tasks.length }}</span>
    </h2>
    <ul class="divide-y divide-white/5 text-sm">
      <li v-for="task in tasks" :key="task.id" class="flex items-center gap-3 py-2">
        <TaskStatusBadge :status="task.status" />
        <button
          type="button"
          class="min-w-0 flex-1 truncate text-left text-white"
          @click="emit('open', task)"
        >
          {{ task.instruction }}
        </button>
        <button
          type="button"
          class="rounded border border-violet-500/30 px-2 py-1 text-xs text-violet-300 hover:border-violet-500/60 disabled:opacity-50"
          :disabled="promoting === task.id"
          @click="emit('promote', task.id)"
        >
          {{ promoting === task.id ? '…' : 'Promote ↑' }}
        </button>
      </li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import TaskStatusBadge from './TaskStatusBadge.vue';
import type { Task } from '../types/domain';

defineProps<{ tasks: Task[]; promoting: string | null }>();
const emit = defineEmits<{ open: [task: Task]; promote: [id: string] }>();
</script>
