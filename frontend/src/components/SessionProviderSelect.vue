<!--
  SessionProviderSelect: the provider and model that do an agent session's work, as two selects (Auto
  first, naming the provider Auto would pick now). Props: session (its preferredProvider and
  preferredModel are shown), providers (the registered providers, loaded once by the page). Emits
  change(provider, model) when the operator picks; an empty provider means Auto. Clicks stop here so a
  session card around it does not open.
-->
<template>
  <div class="grid grid-cols-2 gap-2" @click.stop>
    <UiSelect
      :model-value="provider"
      :options="providerOptions(providers)"
      label="Provider"
      class="text-xs"
      @update:model-value="emit('change', String($event), '')"
    />
    <UiSelect
      :model-value="model"
      :options="modelOptions(providers, provider)"
      label="Model"
      :disabled="!provider"
      class="text-xs"
      @update:model-value="emit('change', provider, String($event))"
    />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import UiSelect from '../ui/UiSelect.vue';
import { providerOptions, modelOptions } from '../utils/providerOptions';
import type { AISession, ProviderInfo } from '../types/domain';

const props = defineProps<{ session: AISession; providers: ProviderInfo[] }>();
const emit = defineEmits<{ (e: 'change', provider: string, model: string): void }>();

const provider = computed(() => props.session.preferredProvider ?? '');
const model = computed(() => props.session.preferredModel ?? '');
</script>
