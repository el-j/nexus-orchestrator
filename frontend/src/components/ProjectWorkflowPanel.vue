<!--
  ProjectWorkflowPanel: unified project workspace hub mounted at the top of Mission Control.
  Combines: (1) selected project info (path, Brain status + 1-click Init, policy verify command,
  quick links), (2) live 7-stage Auto-Mode workflow visualizer, and (3) direct 4-tier
  role-to-provider/model assignment (Local + Cloud/Subscription) with live effective routing.
-->
<template>
  <div class="space-y-3" data-testid="project-workflow-panel">
    <AutoModeCard @update:latest-run="latestRun = $event" />

    <section
      v-if="currentProject"
      class="rounded-xl border border-white/10 bg-white/[0.02] p-4 space-y-4"
      data-testid="project-workspace-overview"
    >
      <!-- 1. Project Info Header -->
      <div class="flex items-start justify-between gap-3 flex-wrap">
        <div class="min-w-0">
          <div class="flex items-center gap-2 flex-wrap">
            <h2 class="text-xs font-semibold text-white uppercase tracking-wider">
              {{ baseName(currentProject) }}
            </h2>
            <span
              v-if="brainStatus?.initialized"
              data-testid="workflow-brain-ready"
              class="text-[10px] px-2 py-0.5 rounded-full bg-emerald-500/15 text-emerald-300 font-medium"
            >
              Brain: {{ brainStatus.entryCount }} entries
            </span>
            <button
              v-else
              data-testid="workflow-brain-init"
              :disabled="initBusy"
              class="text-[10px] px-2 py-0.5 rounded-full bg-amber-500/15 text-amber-300 hover:bg-amber-500/25 disabled:opacity-50"
              @click="handleInitBrain"
            >
              {{ initBusy ? 'Indexing…' : 'Init Brain' }}
            </button>
            <span
              v-if="policy.verify"
              data-testid="workflow-verify-cmd"
              class="text-[10px] px-2 py-0.5 rounded bg-white/5 text-slate-400 font-mono truncate max-w-[260px]"
              :title="policy.verify"
            >
              verify: {{ policy.verify }}
            </span>
          </div>
          <p class="text-[11px] text-slate-500 font-mono truncate mt-0.5">{{ currentProject }}</p>
        </div>

        <div class="flex items-center gap-1.5 flex-wrap">
          <button
            v-for="nav in quickLinks"
            :key="nav.to"
            :data-testid="'workflow-nav-' + nav.id"
            class="text-[10px] px-2 py-1 rounded-lg border border-white/10 text-slate-300 hover:border-violet-500/40 hover:text-white transition-colors"
            @click="router.push(nav.to)"
          >
            {{ nav.label }}
          </button>
        </div>
      </div>

      <!-- 2. Live 7-Stage Pipeline Visualizer -->
      <div class="space-y-1.5">
        <div class="flex items-center justify-between text-[10px] text-slate-500">
          <span class="uppercase tracking-wider font-semibold">Live Orchestration Workflow</span>
          <span v-if="latestRun" class="font-mono text-slate-400">
            {{ latestRun.phase.toUpperCase() }}
          </span>
        </div>
        <ol class="grid grid-cols-2 sm:grid-cols-7 gap-1.5" data-testid="workflow-stepper">
          <li
            v-for="(step, idx) in pipelineSteps"
            :key="step.id"
            :data-testid="'workflow-step-' + step.id"
            class="px-2 py-1.5 rounded-lg border text-[10px] font-medium text-center transition-colors"
            :class="stepClass(idx)"
          >
            {{ step.label }}
          </li>
        </ol>
      </div>

      <!-- 3. 4-Tier Role -> Provider/Model Assignment Matrix -->
      <div class="space-y-2">
        <div class="flex items-center justify-between gap-2 flex-wrap">
          <div>
            <h3 class="text-[11px] font-semibold text-slate-300 uppercase tracking-wider">
              4-Tier Model Assignment
            </h3>
            <p class="text-[10px] text-slate-500">
              Assign local or cloud models per orchestration tier — changes save immediately to
              <code class="font-mono">.nexus/policy.json</code>.
            </p>
          </div>
          <div class="flex items-center gap-2">
            <span
              v-if="statusNote"
              data-testid="workflow-status-note"
              class="text-[10px] text-emerald-400"
            >
              {{ statusNote }}
            </span>
            <button
              data-testid="workflow-auto-configure"
              :disabled="saving"
              class="text-[10px] px-2.5 py-1 rounded-lg border border-emerald-500/30 text-emerald-300 hover:bg-emerald-500/10 disabled:opacity-50"
              @click="autoConfigureTiers"
            >
              Auto-Configure 4-Tier
            </button>
            <button
              data-testid="workflow-save-global"
              :disabled="saving"
              class="text-[10px] px-2.5 py-1 rounded-lg border border-violet-500/30 text-violet-300 hover:bg-violet-500/10 disabled:opacity-50"
              @click="saveAsGlobalDefault"
            >
              Apply as Global Default
            </button>
          </div>
        </div>

        <p v-if="error" data-testid="workflow-error" class="text-xs text-amber-400 font-mono">
          {{ error }}
        </p>

        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-2.5">
          <div
            v-for="tier in tiers"
            :key="tier.id"
            :data-testid="'workflow-tier-' + tier.id"
            class="rounded-lg border border-white/10 bg-black/25 p-2.5 space-y-1.5"
          >
            <div class="flex items-center justify-between gap-1">
              <span class="text-xs font-semibold text-white">{{ tier.label }}</span>
              <span class="text-[10px] font-mono text-slate-500">{{ tier.badge }}</span>
            </div>
            <p class="text-[10px] text-slate-500">{{ tier.desc }}</p>
            <select
              :data-testid="'workflow-select-' + tier.id"
              :value="assigned[tier.id]"
              :disabled="saving"
              class="w-full px-2 py-1 text-[11px] font-mono text-slate-200 bg-[#0d0d16] border border-white/10 rounded-lg focus:outline-none focus:border-violet-500/50"
              @change="assignTier(tier.id, ($event.target as HTMLSelectElement).value)"
            >
              <option value="">Auto (intelligent routing)</option>
              <optgroup v-if="localOptions.length > 0" label="Local Models">
                <option v-for="opt in localOptions" :key="'loc-' + opt.value" :value="opt.value">
                  {{ opt.label }}
                </option>
              </optgroup>
              <optgroup v-if="cloudOptions.length > 0" label="Cloud & Subscriptions">
                <option v-for="opt in cloudOptions" :key="'cld-' + opt.value" :value="opt.value">
                  {{ opt.label }}
                </option>
              </optgroup>
            </select>
            <p class="text-[10px] font-mono text-sky-300/90 truncate" :title="effective[tier.id]">
              Active: {{ effective[tier.id] || '—' }}
            </p>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue';
import { useRouter } from 'vue-router';
import AutoModeCard from './AutoModeCard.vue';
import type { AutoModeRun, BrainStatus, ProjectPolicy } from '../types/domain';
import {
  getBrainStatus,
  getPolicy,
  getRouting,
  initProject,
  setPolicy,
  updateRuntimeConfig,
} from '../types/wails';
import { currentProject } from '../composables/useProjectState';
import { useProviders } from '../composables/useProviders';
import { baseName } from '../utils/path';

interface TierDef {
  id: 'planner' | 'scout' | 'builder' | 'advisor';
  label: string;
  badge: string;
  desc: string;
  primaryRole: string;
  roles: string[];
}

const tiers: TierDef[] = [
  {
    id: 'planner',
    label: 'Planner',
    badge: 'architect',
    desc: 'Locks plan & task DAG',
    primaryRole: 'architect',
    roles: ['architect'],
  },
  {
    id: 'scout',
    label: 'Scout & Auditor',
    badge: 'scout/auditor',
    desc: 'Repo map, grep & diff audit',
    primaryRole: 'scout',
    roles: ['scout', 'auditor'],
  },
  {
    id: 'builder',
    label: 'Builder',
    badge: 'coder',
    desc: 'Writes code, tests & fixes',
    primaryRole: 'coder',
    roles: ['coder'],
  },
  {
    id: 'advisor',
    label: 'Advisor & Review',
    badge: 'advisor/review',
    desc: 'Error ×2 & final sign-off',
    primaryRole: 'advisor',
    roles: ['advisor', 'reviewer'],
  },
];

const pipelineSteps = [
  { id: 'syncing', label: '1. Brain Sync' },
  { id: 'planning', label: '2. Plan' },
  { id: 'executing', label: '3. Scout & Build' },
  { id: 'verifying', label: '4. Verify' },
  { id: 'repairing', label: '5. Repair' },
  { id: 'reviewing', label: '6. Audit & Sign-Off' },
  { id: 'learning', label: '7. Learn' },
];

const quickLinks = [
  { id: 'plans', label: 'Plans', to: '/projects/plans' },
  { id: 'backlog', label: 'Backlog', to: '/projects/backlog' },
  { id: 'brain', label: 'Brain', to: '/projects/brain' },
  { id: 'history', label: 'History', to: '/projects/history' },
];

const router = useRouter();
const { providers } = useProviders();

const latestRun = ref<AutoModeRun | null>(null);
const brainStatus = ref<BrainStatus | null>(null);
const policy = ref<ProjectPolicy>({});
const initBusy = ref(false);
const saving = ref(false);
const error = ref<string | null>(null);
const statusNote = ref<string | null>(null);

const assigned = ref<Record<string, string>>({
  planner: '',
  scout: '',
  builder: '',
  advisor: '',
});
const effective = ref<Record<string, string>>({
  planner: '',
  scout: '',
  builder: '',
  advisor: '',
});

const LOCAL_NAMES = ['ollama', 'lm studio', 'lmstudio', 'localai', 'vllm'];
function isLocalName(name: string): boolean {
  const n = name.toLowerCase();
  return LOCAL_NAMES.some((k) => n.includes(k));
}

const localOptions = computed(() =>
  providers.value
    .filter((p) => isLocalName(p.name))
    .map((p) => ({
      value: `${p.name}/*`,
      label: p.active ? `${p.name} (${p.activeModel || 'local'})` : `${p.name} (offline)`,
    })),
);

const cloudOptions = computed(() =>
  providers.value
    .filter((p) => !isLocalName(p.name))
    .map((p) => ({
      value: `${p.name}/*`,
      label: p.activeModel ? `${p.name} · ${p.activeModel}` : p.name,
    })),
);

function stepClass(idx: number): string {
  const phase = latestRun.value?.phase;
  if (!phase) return 'border-white/5 bg-white/[0.02] text-slate-500';
  if (phase === 'completed') return 'border-emerald-500/30 bg-emerald-500/10 text-emerald-300';
  if (phase === 'failed') return 'border-red-500/30 bg-red-500/10 text-red-300';
  if (phase === 'stopped') return 'border-slate-500/30 bg-slate-500/10 text-slate-400';
  const activeIdx = pipelineSteps.findIndex((s) => s.id === phase);
  if (idx < activeIdx) return 'border-emerald-500/25 bg-emerald-500/10 text-emerald-300';
  if (idx === activeIdx)
    return 'border-violet-500/50 bg-violet-500/20 text-violet-200 animate-pulse';
  return 'border-white/5 bg-white/[0.02] text-slate-500';
}

async function refreshRouting(project: string) {
  await Promise.all(
    tiers.map(async (t) => {
      try {
        const res = await getRouting(project, t.primaryRole);
        const top = res.order?.[0];
        effective.value[t.id] = top ? [top.provider, top.model].filter(Boolean).join(' · ') : '';
      } catch {
        effective.value[t.id] = '';
      }
    }),
  );
}

async function loadProject(project: string | null) {
  error.value = null;
  statusNote.value = null;
  if (!project) return;
  try {
    brainStatus.value = await getBrainStatus(project);
  } catch {
    brainStatus.value = null;
  }
  try {
    const reply = await getPolicy(project);
    policy.value = reply.policy;
    const lad = reply.policy.ladder ?? {};
    for (const t of tiers) {
      assigned.value[t.id] = lad[t.primaryRole]?.[0] ?? '';
    }
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to load project policy';
  }
  await refreshRouting(project);
}

function buildUpdatedLadder(): Record<string, string[]> {
  const next: Record<string, string[]> = { ...(policy.value.ladder ?? {}) };
  for (const t of tiers) {
    const chosen = assigned.value[t.id];
    for (const role of t.roles) {
      if (chosen) next[role] = [chosen];
      else delete next[role];
    }
  }
  return next;
}

async function assignTier(tierId: string, value: string) {
  assigned.value[tierId] = value;
  saving.value = true;
  error.value = null;
  statusNote.value = null;
  try {
    const ladder = buildUpdatedLadder();
    const nextPolicy: ProjectPolicy = { ...policy.value };
    if (Object.keys(ladder).length > 0) nextPolicy.ladder = ladder;
    else delete nextPolicy.ladder;
    const reply = await setPolicy(currentProject.value as string, nextPolicy);
    policy.value = reply.policy;
    await refreshRouting(currentProject.value as string);
    statusNote.value = 'Saved';
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to update assignment';
  } finally {
    saving.value = false;
  }
}

async function saveAsGlobalDefault() {
  saving.value = true;
  error.value = null;
  statusNote.value = null;
  try {
    await updateRuntimeConfig({ defaultLadder: buildUpdatedLadder() });
    statusNote.value = 'Saved as global default';
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to save global default';
  } finally {
    saving.value = false;
  }
}

async function autoConfigureTiers() {
  const active = providers.value.filter((p) => p.active);
  const pick = (pred: (n: string, m: string) => boolean) => {
    const found = active.find((p) =>
      pred(p.name.toLowerCase(), (p.activeModel || '').toLowerCase()),
    );
    return found ? `${found.name}/*` : '';
  };
  const cheap = pick((n) => isLocalName(n)) || pick((_n, m) => /(haiku|flash|mini)/.test(m));
  const builder = pick((_n, m) => /(sonnet|codex)/.test(m));
  const frontier = pick((_n, m) => /(opus|o1|o3)/.test(m));
  assigned.value = {
    planner: frontier || builder,
    scout: cheap,
    builder: builder || frontier,
    advisor: frontier || builder,
  };
  await assignTier('builder', assigned.value.builder);
}

async function handleInitBrain() {
  initBusy.value = true;
  error.value = null;
  try {
    brainStatus.value = await initProject(currentProject.value as string);
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to initialize brain';
  } finally {
    initBusy.value = false;
  }
}

watch(currentProject, (p) => void loadProject(p), { immediate: true });
</script>
