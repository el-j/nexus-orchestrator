<!--
  Striped reference table. Props: headers (column titles), rows (the data). The row slot receives each
  `row` and renders its <td> cells.
-->
<template>
  <div class="overflow-x-auto rounded-xl border border-white/8">
    <table class="w-full text-sm">
      <thead>
        <tr class="bg-[#0d0d14] text-left">
          <th v-for="h in headers" :key="h" class="px-4 py-3 text-slate-400 font-semibold">
            {{ h }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="(row, i) in rows"
          :key="i"
          :class="i % 2 === 0 ? 'bg-[#0a0a10]' : 'bg-[#0d0d14]'"
        >
          <slot name="row" :row="row" />
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts" generic="T">
defineProps<{ headers: readonly string[]; rows: readonly T[] }>();
</script>
