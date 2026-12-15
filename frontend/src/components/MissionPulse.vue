<!--
  MissionPulse: the top strip of Mission Control. Counts of running, queued, waiting and failed work (read out
  politely by screen readers when they change) and the New task button.
  Props: running, queued, waiting, needsYou (counts), waitingUntil (ISO time the waiting work resumes, or null).
  Emits: new (the New task button), review (the Needs you count was chosen).
-->
<template>
  <header
    class="flex flex-wrap items-center gap-x-6 gap-y-2 px-5 py-3 border-b border-white/5 bg-[#0a0a10] shrink-0"
  >
    <h1 class="text-sm font-bold text-white">Mission Control</h1>
    <div
      role="status"
      aria-live="polite"
      class="flex flex-wrap items-center gap-x-5 gap-y-1 text-sm"
    >
      <span data-testid="pulse-running">
        <b class="text-violet-300 text-lg tabular-nums">{{ running }}</b>
        <span class="text-slate-300"> running</span>
      </span>
      <span data-testid="pulse-queued">
        <b class="text-white text-lg tabular-nums">{{ queued }}</b>
        <span class="text-slate-300"> queued</span>
      </span>
      <span v-if="waiting > 0" data-testid="pulse-waiting">
        <b class="text-amber-300 text-lg tabular-nums">{{ waiting }}</b>
        <span class="text-slate-300"> waiting</span>
        <span v-if="waitingUntil" class="text-slate-400">
          (until {{ clockTime(waitingUntil) }})</span
        >
      </span>
      <button
        type="button"
        class="rounded px-1 hover:bg-white/5"
        data-testid="pulse-needs-you"
        @click="emit('review')"
      >
        <b :class="[needsYou > 0 ? 'text-red-300' : 'text-white', 'text-lg tabular-nums']">{{
          needsYou
        }}</b>
        <span class="text-slate-300"> need you</span>
      </button>
    </div>
    <span class="flex-1"></span>
    <button
      type="button"
      class="rounded-lg border border-violet-500 bg-violet-600 px-3.5 py-2 text-sm font-medium text-white hover:bg-violet-500"
      data-testid="new-task"
      @click="emit('new')"
    >
      + New task <kbd class="ml-1 text-xs opacity-80">n</kbd>
    </button>
  </header>
</template>

<script setup lang="ts">
import { clockTime } from '../utils/missionTime';

defineProps<{
  running: number;
  queued: number;
  waiting: number;
  needsYou: number;
  waitingUntil: string | null;
}>();
const emit = defineEmits<{ new: []; review: [] }>();
</script>
