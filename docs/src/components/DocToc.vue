<!--
  Sticky "On this page" sidebar of a documentation page. Props: items (section id, label and an
  optional heading depth; depth 2 is a top-level entry, anything else is indented) and scrollable
  (cap the height and scroll for long lists). The default slot renders above the heading, for a
  back link. Clicking an entry scrolls to its section.
-->
<template>
  <aside class="lg:col-span-1">
    <div
      :class="[
        'sticky top-24 space-y-1',
        scrollable && 'max-h-[calc(100vh-8rem)] overflow-y-auto pr-2',
      ]"
    >
      <slot />
      <h4 class="text-xs font-semibold uppercase tracking-wider text-slate-500 mb-4">
        On this page
      </h4>
      <nav class="space-y-1" aria-label="On this page">
        <a
          v-for="item in items"
          :key="item.id"
          :href="`#${item.id}`"
          :class="entryClass(item.depth)"
          @click.prevent="scrollToId(item.id)"
          >{{ item.label }}</a
        >
      </nav>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { scrollToId } from '../utils/scroll';

/** One entry of the table of contents. */
export interface TocItem {
  id: string;
  label: string;
  depth?: number;
}

defineProps<{ items: TocItem[]; scrollable?: boolean }>();

const BASE = 'block text-sm transition-colors py-0.5 cursor-pointer hover:text-violet-400';

/** The classes of one entry: flat, a top-level heading (depth 2), or an indented sub-heading. */
function entryClass(depth: number | undefined): string {
  if (depth === undefined) return `${BASE} text-slate-500`;
  return depth === 2 ? `${BASE} text-slate-300 font-semibold mt-3` : `${BASE} text-slate-500 pl-3`;
}
</script>
