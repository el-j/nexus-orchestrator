<!--
  One guide of the site: a markdown file of the repository's docs/ folder with its table of
  contents. The guide is chosen by the route (meta.slug); links between guides are site pages.
-->
<template>
  <DocPage :toc="toc" scrollable
    ><template #toc>
      <RouterLink to="/guides" class="block text-xs text-violet-400 hover:underline mb-4"
        >← All guides</RouterLink
      >
    </template>
    <div class="mb-10">
      <div
        class="inline-flex items-center gap-2 px-3 py-1.5 rounded-full border border-violet-500/30 bg-violet-500/5 text-sm text-violet-300 mb-4"
      >
        <UiIcon name="book" class="text-xs" />
        Guide
      </div>
      <h1 class="text-4xl font-black mb-4">
        <span class="gradient-text">{{ guide.title }}</span>
      </h1>
      <p class="text-lg text-slate-400">{{ guide.summary }}</p>
      <p class="mt-4 text-sm text-slate-500">
        Rendered from
        <a
          class="text-violet-400 hover:underline"
          :href="`https://github.com/el-j/nexus-orchestrator/blob/main/docs/${guide.slug}.md`"
          target="_blank"
          rel="noopener"
          >docs/{{ guide.slug }}.md</a
        >
        in the repository, so it cannot drift from it.
      </p>
    </div>
    <MarkdownArticle :html="html" />
  </DocPage>
</template>

<script setup lang="ts">
import { RouterLink, useRoute } from 'vue-router';
import UiIcon from '../ui/UiIcon.vue';
import MarkdownArticle from '../components/MarkdownArticle.vue';
import { guides } from '../data/guides';
import DocPage from '../components/DocPage.vue';

const route = useRoute();
// The router only sends known slugs here (one route per guide).
const guide = guides.find((g) => g.slug === route.meta.slug)!;
const { html, toc } = guide.page;
</script>
