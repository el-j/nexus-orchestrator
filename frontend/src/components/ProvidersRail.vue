<!--
  ProvidersRail: the providers as compact chips (ready or down, the model, cooldown and quota badges, failures)
  next to the missions they serve. Details stay on the Providers page.
  Props: providers (ProviderInfo[]), loading.
-->
<template>
  <section
    aria-labelledby="providers-rail"
    class="rounded-xl border border-white/10 bg-[#12121a] p-4"
  >
    <h2
      id="providers-rail"
      class="mb-3 text-xs font-semibold uppercase tracking-[0.12em] text-slate-400"
    >
      Providers
    </h2>
    <div v-if="loading" class="space-y-2"><UiSkeleton v-for="i in 2" :key="i" height="2rem" /></div>
    <p
      v-else-if="providers.length === 0"
      class="text-sm text-slate-400"
      data-testid="providers-empty"
    >
      No providers available
    </p>
    <ul v-else class="space-y-2">
      <li
        v-for="p in providers"
        :key="p.name"
        class="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm"
      >
        <span
          :class="['h-2 w-2 rounded-full', p.active ? 'bg-emerald-400' : 'bg-red-500']"
          aria-hidden="true"
        ></span>
        <b class="text-white">{{ p.name }}</b>
        <span class="sr-only">{{ p.active ? 'ready' : 'down' }}</span>
        <ProviderLimitBadges :provider="p" />
        <span
          v-if="p.consecutiveFails && p.consecutiveFails > 0"
          class="rounded-full bg-red-500/20 px-1.5 py-0.5 text-[10px] font-semibold text-red-300"
        >
          {{ p.consecutiveFails }} fail{{ p.consecutiveFails > 1 ? 's' : '' }}
        </span>
        <span class="text-xs text-slate-400">{{ p.activeModel || 'no model' }}</span>
      </li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import UiSkeleton from '../ui/UiSkeleton.vue';
import ProviderLimitBadges from './ProviderLimitBadges.vue';
import type { ProviderInfo } from '../types/domain';

defineProps<{ providers: ProviderInfo[]; loading: boolean }>();
</script>
