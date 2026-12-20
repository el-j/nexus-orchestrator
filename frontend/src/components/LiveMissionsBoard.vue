<!--
  LiveMissionsBoard: the heart of Mission Control, the tasks that are being worked on right now as cards (or as
  compact rows), with a density switch that is remembered. Shows placeholders while the first load runs, a calm
  line when nothing runs, and a "show more" button past 30 missions.
  Props: missions (LiveMission[]), loading (the first load is running), error (message of a failed load).
  Emits: open(taskId), cancel(taskId).
-->
<template>
  <section aria-labelledby="live-missions" data-testid="live-board">
    <div class="mb-3 flex items-center gap-3">
      <h2
        id="live-missions"
        class="text-xs font-semibold uppercase tracking-[0.12em] text-slate-400"
      >
        Live missions
        <span class="ml-1 text-white" data-testid="live-count">{{ missions.length }}</span>
      </h2>
      <span class="flex-1"></span>
      <span class="text-xs text-slate-400">Density</span>
      <button
        v-for="option in DENSITIES"
        :key="option.value"
        type="button"
        :aria-pressed="density === option.value"
        :class="[
          'rounded-lg border px-3 py-1 text-xs',
          density === option.value
            ? 'border-violet-500 bg-violet-500/20 text-white'
            : 'border-white/10 text-slate-300 hover:border-white/20',
        ]"
        @click="choose(option.value)"
      >
        {{ option.label }}
      </button>
    </div>

    <p v-if="error" role="alert" class="mb-2 text-xs text-amber-300" data-testid="board-error">
      Could not refresh the missions ({{ error }}). Showing the last answer.
    </p>

    <div
      v-if="loading && missions.length === 0"
      class="grid gap-4"
      :style="gridStyle"
      data-testid="board-loading"
    >
      <div
        v-for="n in 3"
        :key="n"
        class="space-y-2 rounded-xl border border-white/10 bg-[#12121a] p-4"
      >
        <UiSkeleton height="0.75rem" />
        <UiSkeleton height="1.25rem" />
        <UiSkeleton height="6rem" />
      </div>
    </div>

    <p
      v-else-if="missions.length === 0"
      class="rounded-xl border border-white/10 bg-[#12121a] px-4 py-6 text-center text-sm text-slate-400"
      data-testid="board-empty"
    >
      Nothing is running right now.
    </p>

    <div v-else class="grid gap-4" :style="gridStyle">
      <MissionCard
        v-for="mission in visible"
        :key="mission.taskId"
        :mission="mission"
        :density="density"
        @open="emit('open', $event)"
        @cancel="emit('cancel', $event)"
      />
    </div>

    <button
      v-if="hidden > 0"
      type="button"
      class="mt-3 rounded-lg border border-white/10 px-3 py-1.5 text-xs text-slate-300 hover:border-white/20"
      data-testid="show-more"
      @click="limit += PAGE"
    >
      Show {{ Math.min(hidden, PAGE) }} more ({{ hidden }} hidden)
    </button>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import MissionCard from './MissionCard.vue';
import UiSkeleton from '../ui/UiSkeleton.vue';
import type { LiveMission } from '../composables/useMissions';

const props = defineProps<{ missions: LiveMission[]; loading: boolean; error: string | null }>();
const emit = defineEmits<{ open: [id: string]; cancel: [id: string] }>();

const DENSITIES = [
  { label: 'Cards', value: 'cards' },
  { label: 'Rows', value: 'rows' },
] as const;
const KEY = 'nexus.missions.density';
const PAGE = 30;

type Density = 'cards' | 'rows';
function saved(): Density {
  try {
    return localStorage.getItem(KEY) === 'rows' ? 'rows' : 'cards';
  } catch {
    return 'cards';
  }
}
const density = ref<Density>(saved());
function choose(value: Density): void {
  density.value = value;
  try {
    localStorage.setItem(KEY, value);
  } catch {
    // storage is unavailable: the choice lasts for this visit only
  }
}

const limit = ref(PAGE);
const visible = computed(() => props.missions.slice(0, limit.value));
const hidden = computed(() => Math.max(0, props.missions.length - limit.value));
const gridStyle = computed(() => ({
  gridTemplateColumns:
    density.value === 'rows' ? 'minmax(0, 1fr)' : 'repeat(auto-fit, minmax(min(100%, 22rem), 1fr))',
}));
</script>
