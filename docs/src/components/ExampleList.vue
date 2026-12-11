<!--
  A list of request/response examples of the MCP tools. Prop: examples (a title, the request JSON and an
  optional response JSON each). The response block is left out when an example has none.
-->
<template>
  <div class="space-y-8">
    <div v-for="example in examples" :key="example.title">
      <h3 class="text-lg font-bold mb-3 text-slate-200">{{ example.title }}</h3>
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <div>
          <p class="text-xs text-slate-500 mb-2">Request</p>
          <CodeBlock language="json" :code="example.request" />
        </div>
        <div v-if="example.response">
          <p class="text-xs text-slate-500 mb-2">Response</p>
          <CodeBlock language="json" :code="example.response" />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import CodeBlock from './CodeBlock.vue';

defineProps<{ examples: { title: string; request: string; response?: string }[] }>();
</script>
