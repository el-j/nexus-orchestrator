<!--
  NextUpLane: the queued and waiting tasks in the order they start, each with the reason it is not running yet
  (blocked by a dependency, waiting for a provider to recover, or just its place in the queue).
  Props: items (NextUpItem[]). Emits: open(task).
-->
<template>
  <section aria-labelledby="next-up" class="rounded-xl border border-white/10 bg-[#12121a] p-4">
    <h2 id="next-up" class="mb-3 text-xs font-semibold uppercase tracking-[0.12em] text-slate-400">
      Next up
    </h2>
    <p v-if="items.length === 0" class="text-sm text-slate-400" data-testid="next-up-empty">
      Nothing is waiting.
    </p>
    <ol v-else class="space-y-3 text-sm">
      <li v-for="item in items" :key="item.task.id">
        <button type="button" class="block w-full text-left" @click="emit('open', item.task)">
          <span class="font-mono text-slate-400">{{ item.position }}</span>
          <span class="ml-1 text-white">{{ item.task.instruction }}</span>
          <span
            :class="[
              'ml-4 block text-xs',
              item.tone === 'ready' ? 'text-slate-400' : 'text-amber-300',
            ]"
            :data-tone="item.tone"
          >
            {{ item.reason }}
          </span>
        </button>
      </li>
    </ol>
  </section>
</template>

<script setup lang="ts">
import type { NextUpItem } from '../utils/missionLanes';
import type { Task } from '../types/domain';

defineProps<{ items: NextUpItem[] }>();
const emit = defineEmits<{ open: [task: Task] }>();
</script>
