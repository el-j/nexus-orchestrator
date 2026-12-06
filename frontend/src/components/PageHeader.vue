<!--
  Header bar of a full-height view: the title, a one-line subtitle (default slot) and the view's
  toolbar (actions slot). Props: title.
-->
<template>
  <header
    class="flex items-center justify-between px-5 py-3 border-b border-white/5 bg-[#0a0a10] flex-shrink-0"
  >
    <div>
      <h1 class="text-sm font-bold text-white">{{ title }}</h1>
      <p class="text-xs text-slate-500"><slot /></p>
    </div>
    <slot name="actions" />
  </header>
</template>

<script setup lang="ts">
defineProps<{ title: string }>();
</script>
