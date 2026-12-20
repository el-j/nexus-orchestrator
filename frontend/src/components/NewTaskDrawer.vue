<!--
  NewTaskDrawer: the task submit form in a right-hand drawer, opened by the New task button or the n key.
  Closes itself once the daemon has accepted the task.
  Props: modelValue (open state; v-model), preferred (provider and model of the chosen agent session).
  Emits: update:modelValue(open), submitted(id).
-->
<template>
  <UiDrawer
    :model-value="modelValue"
    label="New task"
    @update:model-value="emit('update:modelValue', $event)"
  >
    <template #header><span class="text-sm font-semibold text-white">New task</span></template>
    <TaskSubmitForm :preferred="preferred" @submitted="onSubmitted" />
  </UiDrawer>
</template>

<script setup lang="ts">
import UiDrawer from '../ui/UiDrawer.vue';
import TaskSubmitForm from './TaskSubmitForm.vue';

defineProps<{ modelValue: boolean; preferred?: { provider: string; model: string } }>();
const emit = defineEmits<{ 'update:modelValue': [open: boolean]; submitted: [id: string] }>();

function onSubmitted(id: string): void {
  emit('submitted', id);
  emit('update:modelValue', false);
}
</script>
