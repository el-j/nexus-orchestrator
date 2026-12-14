<!--
  OtherProjectsWork: the active tasks of the projects that the sidebar filter hides, one line each with the
  project, the task and the provider that runs it, and a button that switches the sidebar to All Projects.
  Props: tasks (the active tasks outside the selected project). It renders nothing when there are none.
-->
<template>
  <div
    v-if="tasks.length > 0"
    data-testid="other-projects-work"
    class="rounded-xl border border-violet-500/20 bg-violet-500/5 mt-3"
  >
    <div class="flex items-center justify-between px-4 py-2 border-b border-white/5">
      <span class="text-xs font-semibold text-violet-300 uppercase tracking-wider">
        Running in other projects
        <span class="ml-1 text-white">{{ tasks.length }}</span>
      </span>
      <button
        class="text-xs text-slate-300 hover:text-white px-2 py-1 rounded-lg border border-white/10 hover:border-violet-500/40 transition-all"
        @click="setProject(null)"
      >
        Show all projects
      </button>
    </div>
    <ul class="divide-y divide-white/5">
      <li v-for="task in tasks" :key="task.id" class="flex items-center gap-3 px-4 py-2 text-xs">
        <TaskStatusBadge :status="task.status" />
        <span class="font-mono text-slate-400 shrink-0">
          {{ task.projectPath ? baseName(task.projectPath) : '—' }}
        </span>
        <span class="text-white truncate flex-1">{{ task.instruction }}</span>
        <span class="text-slate-400 shrink-0">
          {{ task.ranBy || task.providerName || task.providerHint || '—' }}
        </span>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import TaskStatusBadge from './TaskStatusBadge.vue';
import { setProject } from '../composables/useProjectState';
import { baseName } from '../utils/path';
import type { Task } from '../types/domain';

defineProps<{ tasks: Task[] }>();
</script>
