<!--
  MissionCard: one task that is being worked on now. Shows the project, a status dot and a running timer, the
  instruction, the provider with the reason it was chosen, the agent turn, the latest step, the verification
  state and the tail of the model's output (it stops moving while the pointer is over it). A mission without
  activity for a while turns amber with a warning.
  Props: mission (a LiveMission), density ('cards' shows everything, 'rows' one compact line without output).
  Emits: open(taskId), cancel(taskId).
-->
<template>
  <article
    :data-testid="`mission-${mission.taskId}`"
    :class="[
      'rounded-xl border bg-[#12121a] min-w-0',
      mission.stalled ? 'border-amber-400/40' : 'border-white/10',
      rows ? 'px-3 py-2 flex items-center gap-3 text-xs' : 'p-4 flex flex-col gap-2.5',
    ]"
  >
    <div class="flex items-center gap-2 text-xs shrink-0">
      <span
        aria-hidden="true"
        :class="['w-2 h-2 rounded-full', mission.stalled ? 'bg-amber-400' : 'bg-violet-400']"
      ></span>
      <b :class="mission.stalled ? 'text-amber-300' : 'text-violet-300'" class="tracking-wide">
        {{ statusLabel }}
      </b>
      <span class="text-slate-400 truncate">· {{ project }}</span>
      <span v-if="!rows" class="flex-1"></span>
      <span class="font-mono tabular-nums text-sm text-slate-100" data-testid="elapsed">
        {{ formatElapsed(mission.elapsedMs) }}
      </span>
    </div>

    <h3
      :class="
        rows
          ? 'flex-1 truncate text-slate-100'
          : 'text-base font-semibold leading-snug text-white line-clamp-2'
      "
      :title="mission.title"
    >
      {{ mission.title }}
    </h3>

    <div class="text-sm text-slate-300 shrink-0" data-testid="route">
      {{ providerLabel }}
      <span v-if="mission.reason" class="text-slate-400">· {{ mission.reason }}</span>
    </div>

    <div v-if="!rows" class="space-y-1">
      <div class="flex justify-between text-xs text-slate-400">
        <span class="font-mono" data-testid="turn">{{ turnLabel }}</span>
        <span data-testid="verify">{{ verifyLabel }}</span>
      </div>
      <div
        class="h-1.5 rounded bg-white/10 overflow-hidden"
        role="progressbar"
        aria-label="Agent turns"
        :aria-valuenow="percent ?? undefined"
        aria-valuemin="0"
        aria-valuemax="100"
      >
        <div
          :class="[
            'h-full rounded motion-safe:transition-all',
            mission.stalled ? 'bg-amber-400' : 'bg-violet-400',
            percent === null ? 'w-1/3 motion-safe:animate-pulse' : '',
          ]"
          :style="percent === null ? undefined : { width: `${percent}%` }"
        ></div>
      </div>
    </div>
    <span v-else class="text-slate-400 font-mono shrink-0">{{ turnLabel }}</span>

    <div
      v-if="mission.step"
      class="font-mono text-xs text-violet-300 truncate"
      :class="rows ? 'max-w-[18rem] shrink-0' : ''"
      data-testid="step"
    >
      › {{ mission.step }}
    </div>

    <pre
      v-if="!rows"
      ref="tailEl"
      data-testid="tail"
      class="m-0 h-24 overflow-hidden rounded-lg bg-[#0a0a10] p-2.5 font-mono text-[11.5px] leading-relaxed text-slate-400 whitespace-pre-wrap"
      @mouseenter="paused = true"
      @mouseleave="paused = false"
      >{{ shownTail.join('\n') }}</pre>

    <div
      v-if="mission.stalled"
      role="alert"
      class="rounded-lg bg-amber-400/10 px-2.5 py-1.5 text-xs text-amber-300"
      data-testid="stall"
    >
      No activity for {{ formatSpan(mission.idleMs) }}. The provider may be stuck.
    </div>

    <div class="flex gap-2 shrink-0" :class="rows ? '' : 'mt-0.5'">
      <button type="button" class="mission-btn" @click="emit('open', mission.taskId)">Open</button>
      <button type="button" class="mission-btn" @click="emit('cancel', mission.taskId)">
        Cancel
      </button>
      <button v-if="!rows" type="button" class="mission-btn ml-auto text-slate-400" @click="copyId">
        {{ copied ? 'Copied' : 'Copy id' }}
      </button>
    </div>
  </article>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue';
import type { LiveMission } from '../composables/useMissions';
import { baseName } from '../utils/path';
import { formatElapsed, formatSpan } from '../utils/missionTime';

const props = defineProps<{ mission: LiveMission; density: 'cards' | 'rows' }>();
const emit = defineEmits<{ open: [id: string]; cancel: [id: string] }>();

const rows = computed(() => props.density === 'rows');
const project = computed(() =>
  props.mission.projectPath ? baseName(props.mission.projectPath) : '—',
);
const statusLabel = computed(() =>
  props.mission.stalled
    ? 'NO ACTIVITY'
    : props.mission.phase === 'routing'
      ? 'ROUTING'
      : 'PROCESSING',
);
const providerLabel = computed(() => {
  const { provider, model } = props.mission;
  if (!provider) return 'Choosing a provider…';
  return model ? `${provider} / ${model}` : provider;
});
const percent = computed(() =>
  props.mission.maxTurns
    ? Math.min(100, Math.round(((props.mission.turn ?? 0) / props.mission.maxTurns) * 100))
    : null,
);
const turnLabel = computed(() =>
  props.mission.maxTurns
    ? `turn ${props.mission.turn ?? 0} of ${props.mission.maxTurns}`
    : 'working',
);
const verifyLabel = computed(() => {
  const attempt = props.mission.verifyAttempt ?? 0;
  switch (props.mission.verify) {
    case 'running':
      return `verify: attempt ${attempt} running`;
    case 'passed':
      return 'verify: passed';
    case 'failed':
      return `verify: attempt ${attempt} failed`;
    default:
      return 'verify: not yet';
  }
});

// The output tail stops moving while the pointer is over it, so a line can be read.
const paused = ref(false);
const frozen = ref<string[]>([]);
const shownTail = computed(() => (paused.value ? frozen.value : props.mission.tail));
watch(paused, (now) => {
  if (now) frozen.value = [...props.mission.tail];
});
const tailEl = ref<HTMLElement | null>(null);
watch(
  () => props.mission.tail,
  async () => {
    await nextTick();
    if (tailEl.value && !paused.value) tailEl.value.scrollTop = tailEl.value.scrollHeight;
  },
);

const copied = ref(false);
async function copyId(): Promise<void> {
  try {
    await navigator.clipboard.writeText(props.mission.taskId);
    copied.value = true;
    setTimeout(() => (copied.value = false), 1500);
  } catch {
    // the clipboard is not available: the id stays selectable in the task drawer
  }
}
</script>

<style scoped>
.mission-btn {
  border-radius: 0.5rem;
  border: 1px solid rgb(255 255 255 / 0.12);
  background: #1b1b27;
  padding: 0.35rem 0.8rem;
  font-size: 0.8rem;
  color: #e2e8f0;
}
.mission-btn:hover {
  background: #242436;
}
</style>
