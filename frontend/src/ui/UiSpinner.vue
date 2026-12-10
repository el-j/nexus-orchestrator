<!--
  Centered loading spinner.
  Props: size (md = 24px, default; sm = 20px), padding (Tailwind vertical padding class, default py-16).
-->
<template>
  <div class="flex items-center justify-center" :class="padding ?? 'py-16'" role="status">
    <div
      class="border-2 border-violet-500 border-t-transparent rounded-full animate-spin"
      :class="size === 'sm' ? 'w-5 h-5' : 'w-6 h-6'"
    ></div>
  </div>
</template>

<script setup lang="ts">
defineProps<{ size?: 'sm' | 'md'; padding?: string }>();
</script>
