<!--
  Layout shared by the documentation pages: a table of contents beside the page content.
  Props: toc (the contents entries), scrollable (the contents scroll with the page), spaced (vertical gap
  between the page's blocks). Slots: default (the page), toc (extra content above the contents list).
-->
<template>
  <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16">
    <div class="grid grid-cols-1 lg:grid-cols-4 gap-12">
      <DocToc :items="toc" :scrollable="scrollable">
        <slot name="toc" />
      </DocToc>
      <main class="lg:col-span-3" :class="{ 'space-y-16': spaced }">
        <slot />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import DocToc from './DocToc.vue';

defineProps<{
  toc: InstanceType<typeof DocToc>['$props']['items'];
  scrollable?: boolean;
  spaced?: boolean;
}>();
</script>
