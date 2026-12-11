<!--
  The small operator page: four tabs (daemon, router, brain, runner) that answer "is Nexus working and
  why not" using only the daemon's own API, so it works with no other service running.
  No props.
-->
<template>
  <div class="p-6 text-white" data-testid="operator-view">
    <h1 class="mb-4 text-lg font-semibold">Operator</h1>
    <nav class="mb-4 flex gap-2" role="tablist">
      <button
        v-for="t in tabs"
        :key="t.id"
        type="button"
        role="tab"
        :aria-selected="tab === t.id"
        :class="['rounded px-3 py-1 text-xs', tab === t.id ? 'bg-purple-600/70' : 'bg-white/5']"
        :data-testid="`operator-tab-${t.id}`"
        @click="tab = t.id"
      >
        {{ t.label }}
      </button>
    </nav>
    <component :is="current" />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import OperatorBrainTab from '../components/operator/OperatorBrainTab.vue';
import OperatorDaemonTab from '../components/operator/OperatorDaemonTab.vue';
import OperatorRouterTab from '../components/operator/OperatorRouterTab.vue';
import OperatorRunnerTab from '../components/operator/OperatorRunnerTab.vue';

const tabs = [
  { id: 'daemon', label: 'Daemon', component: OperatorDaemonTab },
  { id: 'router', label: 'Router', component: OperatorRouterTab },
  { id: 'brain', label: 'Brain', component: OperatorBrainTab },
  { id: 'runner', label: 'Runner', component: OperatorRunnerTab },
];
const tab = ref('daemon');
const current = computed(() => tabs.find((t) => t.id === tab.value)!.component);
</script>
