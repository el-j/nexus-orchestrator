<!--
  Segmented control that picks a time frame.
  Props: modelValue (selected value), options ({ value, label }[]), testIdPrefix (buttons get
  `${testIdPrefix}-${value}`, the group gets `${testIdPrefix}-selector`).
  Emits: update:modelValue(value).
-->
<template>
  <div
    class="flex items-center rounded-lg bg-black/40 p-0.5 border border-white/5 text-[10px]"
    :data-testid="`${testIdPrefix}-selector`"
  >
    <button
      v-for="tf in options"
      :key="tf.value"
      type="button"
      :class="[
        'px-2 py-0.5 rounded transition font-medium',
        modelValue === tf.value
          ? 'bg-purple-600/70 text-white shadow-sm'
          : 'text-slate-400 hover:text-slate-200',
      ]"
      :data-testid="`${testIdPrefix}-${tf.value}`"
      @click="$emit('update:modelValue', tf.value)"
    >
      {{ tf.label }}
    </button>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  modelValue: string;
  options: ReadonlyArray<{ value: string; label: string }>;
  testIdPrefix: string;
}>();
defineEmits<{ 'update:modelValue': [value: string] }>();
</script>
