<!--
  Mission Control: a live overview of the work. A pulse strip (running, queued, waiting, needs you), the missions
  being worked on right now as cards, the agents that are connected, what starts next and why it is not running,
  what needs the operator, the drafts, the recent history, the providers and usage. New tasks are submitted from
  a drawer (the New task button or the n key).
-->
<template>
  <div class="flex flex-col h-full overflow-hidden">
    <MissionPulse
      :running="processingCount"
      :queued="queuedCount"
      :waiting="waitingTasks.length"
      :waiting-until="waitingUntil"
      :needs-you="attention.length"
      @new="newTaskOpen = true"
      @review="reviewNeedsYou"
    />

    <div class="flex-1 min-h-0 overflow-y-auto p-4 space-y-4">
      <ProjectWorkflowPanel />

      <LiveMissionsBoard
        :missions="liveMissions"
        :loading="missionsLoading"
        :error="missionsError"
        @open="openMission"
        @cancel="askCancel"
      />
      <OtherProjectsWork :tasks="elsewhere" />
      <AgentsWorkingLane :sessions="connectedSessions" />

      <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <NextUpLane :items="upNext" @open="openDetail" />
        <NeedsYouLane
          :items="attention"
          :retrying="retrying"
          @open="openDetail"
          @retry="handleRetry"
        />
      </div>

      <DraftsLane
        :tasks="drafts"
        :promoting="promoting"
        @open="openDetail"
        @promote="handlePromote"
      />

      <section aria-labelledby="history-title">
        <div class="flex flex-wrap items-center gap-3 mb-3">
          <h2
            id="history-title"
            class="text-xs font-semibold text-slate-400 uppercase tracking-[0.12em]"
          >
            Recently finished
          </h2>
          <button
            type="button"
            class="text-xs text-slate-300 hover:text-white px-2.5 py-1 rounded-lg border border-white/10 hover:border-violet-500/40"
            @click="showAllHistory = !showAllHistory"
          >
            {{ showAllHistory ? 'Show recent' : 'All history' }}
          </button>
          <div v-if="showAllHistory" class="flex items-center gap-1">
            <button
              v-for="f in historyFilters"
              :key="f.value"
              type="button"
              :aria-pressed="historyFilter === f.value"
              :class="[
                'px-2.5 py-1 rounded-lg text-xs font-medium border',
                historyFilter === f.value
                  ? 'bg-violet-600/20 text-violet-300 border-violet-500/30'
                  : 'text-slate-400 hover:text-slate-200 border-transparent',
              ]"
              @click="historyFilter = f.value"
            >
              {{ f.label }}
            </button>
          </div>
        </div>
        <div class="rounded-xl border border-white/10 bg-[#12121a] overflow-hidden">
          <p v-if="displayedHistory.length === 0" class="p-4 text-center text-sm text-slate-400">
            No completed tasks yet
          </p>
          <ul v-else class="divide-y divide-white/5">
            <li v-for="task in displayedHistory" :key="task.id">
              <button
                type="button"
                class="flex w-full items-center gap-3 px-4 py-2.5 text-left hover:bg-white/5"
                @click="openDetail(task)"
              >
                <TaskStatusBadge :status="task.status" />
                <span class="text-xs text-white truncate flex-1">{{ task.instruction }}</span>
                <span class="text-xs text-slate-400 shrink-0">
                  {{ task.ranBy || task.providerName || '' }} {{ formatDuration(task.durationMs) }}
                </span>
                <span class="text-xs text-slate-400 shrink-0">{{
                  formatRelativeTime(task.updatedAt)
                }}</span>
              </button>
            </li>
          </ul>
        </div>
      </section>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <ProvidersRail :providers="providers" :loading="providersLoading" />
        <UsageCard />
      </div>
    </div>

    <NewTaskDrawer v-model="newTaskOpen" :preferred="preferred" @submitted="handleSubmitted" />
    <TaskDetailDrawer
      v-model="detailOpen"
      :task="selectedTask"
      @cancelled="onCancelled"
      @retried="onCancelled"
    />
    <AppConfirmDialog v-bind="confirmProps" v-on="confirmListeners" />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue';
import { useToast } from '../composables/useToast';
import { useConfirmDialog } from '../composables/useConfirmDialog';
import { useTasks } from '../composables/useTasks';
import { useProviders } from '../composables/useProviders';
import { useAISessions } from '../composables/useAISessions';
import { useMissions } from '../composables/useMissions';
import { currentProject } from '../composables/useProjectState';
import { useMissionHistory } from '../composables/useMissionHistory';
import { useWorkTasks } from '../composables/useWorkTasks';
import { useSessionPreference } from '../composables/useSessionPreference';
import { cancelTask } from '../types/wails';
import { needsYou, nextUp } from '../utils/missionLanes';
import { formatDuration, formatRelativeTime } from '../utils/missionFormat';
import type { Task } from '../types/domain';
import TaskStatusBadge from '../components/TaskStatusBadge.vue';
import TaskDetailDrawer from '../components/TaskDetailDrawer.vue';
import UsageCard from '../components/UsageCard.vue';
import ProjectWorkflowPanel from '../components/ProjectWorkflowPanel.vue';
import OtherProjectsWork from '../components/OtherProjectsWork.vue';
import AppConfirmDialog from '../components/AppConfirmDialog.vue';
import MissionPulse from '../components/MissionPulse.vue';
import LiveMissionsBoard from '../components/LiveMissionsBoard.vue';
import AgentsWorkingLane from '../components/AgentsWorkingLane.vue';
import NextUpLane from '../components/NextUpLane.vue';
import NeedsYouLane from '../components/NeedsYouLane.vue';
import DraftsLane from '../components/DraftsLane.vue';
import ProvidersRail from '../components/ProvidersRail.vue';
import NewTaskDrawer from '../components/NewTaskDrawer.vue';

const toast = useToast();
const { showConfirm, confirmProps, confirmListeners } = useConfirmDialog();
const { tasks: allTasks, refresh: refreshTasks, promoteTask } = useTasks();
const { providers, loading: providersLoading } = useProviders();
const { sessions: allSessions } = useAISessions();
const {
  missions,
  now,
  loading: missionsLoading,
  error: missionsError,
  refresh: refreshMissions,
} = useMissions();

// The sidebar project narrows everything the page shows (no project = everything).
const inProject = <T extends { projectPath?: string }>(list: T[]): T[] =>
  currentProject.value === null ? list : list.filter((x) => x.projectPath === currentProject.value);
const tasks = computed(() => inProject(allTasks.value));
const sessions = computed(() => inProject(allSessions.value));
const preferred = useSessionPreference(sessions);
const liveMissions = computed(() => inProject(missions.value));
const connectedSessions = computed(() =>
  sessions.value.filter((s) => s.status === 'active' || s.status === 'idle'),
);

const {
  finished,
  historyFilters,
  historyFilter,
  showAllHistory,
  displayedHistory,
  refreshHistory,
} = useMissionHistory(inProject);
const { queuedCount, processingCount, elsewhere } = useWorkTasks(tasks, allTasks);

// The lanes are computed from the tasks and the clock of the page.
const upNext = computed(() => nextUp(tasks.value, providers.value, now.value));
const attention = computed(() => needsYou(inProject(finished.value), now.value));
const drafts = computed(() =>
  tasks.value.filter((t) => t.status === 'DRAFT' || t.status === 'BACKLOG'),
);
const waitingTasks = computed(() => allTasks.value.filter((t) => t.status === 'WAITING'));
const waitingUntil = computed(
  () =>
    waitingTasks.value
      .map((t) => t.waitUntil)
      .filter((w): w is string => !!w)
      .sort()[0] ?? null,
);

// A mission that ends moves to history, so history is read again.
watch(
  () => missions.value.length,
  (now, before) => {
    if (now < before) void refreshHistory();
  },
);

const promoting = ref<string | null>(null);
async function handlePromote(id: string) {
  if (promoting.value) return;
  promoting.value = id;
  try {
    const res = await promoteTask(id);
    if (res?.warning) {
      toast.add({ severity: 'warn', summary: 'Not Promoted', detail: res.warning, life: 5000 });
    }
    await refreshHistory();
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Promote Failed', detail: String(e), life: 5000 });
  } finally {
    promoting.value = null;
  }
}

const retrying = ref<string | null>(null);
async function handleRetry(id: string) {
  retrying.value = id;
  try {
    const res = await promoteTask(id);
    toast.add({
      severity: res?.warning ? 'warn' : 'success',
      summary: 'Task queued again',
      detail: res?.warning,
      life: 3000,
    });
    onCancelled();
  } catch (e) {
    toast.add({ severity: 'error', summary: 'Retry Failed', detail: String(e), life: 5000 });
  } finally {
    retrying.value = null;
  }
}

const detailOpen = ref(false);
const selectedTask = ref<Task | null>(null);
function openDetail(task: Task) {
  selectedTask.value = task;
  detailOpen.value = true;
}
function openMission(id: string) {
  const task = allTasks.value.find((t) => t.id === id);
  if (task) openDetail(task);
}
function askCancel(id: string) {
  const title = liveMissions.value.find((m) => m.taskId === id)?.title ?? id;
  showConfirm(
    'Cancel this task?',
    `"${title}" stops now. Work done so far is kept in the project.`,
    async () => {
      try {
        await cancelTask(id);
        onCancelled();
      } catch (e) {
        toast.add({ severity: 'error', summary: 'Cancel Failed', detail: String(e), life: 5000 });
      }
    },
  );
}

function onCancelled() {
  void refreshTasks();
  void refreshHistory();
  void refreshMissions();
}

const newTaskOpen = ref(false);
function handleSubmitted() {
  void refreshTasks();
  void refreshMissions();
}
function reviewNeedsYou() {
  document.getElementById('needs-you')?.scrollIntoView({ behavior: 'smooth', block: 'center' });
}

// "n" opens the new task drawer unless the person is typing.
function onKey(e: KeyboardEvent) {
  const el = e.target as HTMLElement | null;
  const typing =
    !!el && (['INPUT', 'TEXTAREA', 'SELECT'].includes(el.tagName) || el.isContentEditable);
  if (e.key === 'n' && !typing && !e.metaKey && !e.ctrlKey && !e.altKey && !newTaskOpen.value) {
    e.preventDefault();
    newTaskOpen.value = true;
  }
}
onMounted(() => window.addEventListener('keydown', onKey));
onUnmounted(() => window.removeEventListener('keydown', onKey));
</script>
