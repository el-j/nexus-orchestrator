<!--
  NeedsYouLane: failures of the last day that wait for a decision (failed, no provider, too large), newest
  first, with Retry and Open. The lane stays quiet when there are none.
  Props: items (NeedsYouItem[]), retrying (id of the task being queued again, or null).
  Emits: open(task), retry(id).
-->
<template>
  <section
    id="needs-you"
    aria-labelledby="needs-you-title"
    :class="[
      'rounded-xl border bg-[#12121a] p-4',
      items.length > 0 ? 'border-red-400/35' : 'border-white/10',
    ]"
  >
    <h2
      id="needs-you-title"
      :class="[
        'mb-3 text-xs font-semibold uppercase tracking-[0.12em]',
        items.length > 0 ? 'text-red-300' : 'text-slate-400',
      ]"
    >
      Needs you
    </h2>
    <p v-if="items.length === 0" class="text-sm text-slate-400" data-testid="needs-you-empty">
      Nothing needs you.
    </p>
    <ul v-else class="space-y-3 text-sm">
      <li v-for="item in items" :key="item.task.id" class="flex items-center gap-3">
        <span class="min-w-0 flex-1">
          <b class="text-red-300">{{ item.label }}</b>
          <span class="ml-1 text-white">{{ item.task.instruction }}</span>
          <span v-if="item.detail" class="block truncate text-xs text-slate-400">{{
            item.detail
          }}</span>
        </span>
        <button
          type="button"
          class="lane-btn"
          :disabled="retrying === item.task.id"
          @click="emit('retry', item.task.id)"
        >
          Retry
        </button>
        <button type="button" class="lane-btn" @click="emit('open', item.task)">Open</button>
      </li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import type { NeedsYouItem } from '../utils/missionLanes';
import type { Task } from '../types/domain';

defineProps<{ items: NeedsYouItem[]; retrying: string | null }>();
const emit = defineEmits<{ open: [task: Task]; retry: [id: string] }>();
</script>

<style scoped>
.lane-btn {
  border-radius: 0.5rem;
  border: 1px solid rgb(255 255 255 / 0.12);
  background: #1b1b27;
  padding: 0.3rem 0.75rem;
  font-size: 0.8rem;
  color: #e2e8f0;
}
.lane-btn:hover:not(:disabled) {
  background: #242436;
}
.lane-btn:disabled {
  opacity: 0.5;
}
</style>
