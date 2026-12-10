<!--
  The Refresh button at the foot of an operator tab. Emits: refresh().
-->
<template>
  <button
    type="button"
    class="text-xs text-violet-300"
    data-testid="operator-refresh"
    @click="$emit('refresh')"
  >
    Refresh
  </button>
</template>

<script setup lang="ts">
defineEmits<{ refresh: [] }>();
</script>
