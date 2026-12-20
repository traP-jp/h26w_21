<template>
  <div class="markdown-body" @click="toggleSpoiler" v-html="rendered.html" />
  <FileAttachmentList :file-ids="rendered.fileIds" />
</template>

<script setup lang="ts">
import "@traptitech/traq-markdown-it/index.css";
import "katex/dist/katex.min.css";
import { computed, watchEffect } from "vue";

import FileAttachmentList from "@/components/file/FileAttachmentList.vue";
import { hasStampSyntax, renderMarkdown } from "@/lib/markdown";
import { loadCatalog } from "@/lib/stamps";

const props = defineProps<{ body: string }>();
const rendered = computed(() => renderMarkdown(props.body));

watchEffect(() => {
  if (hasStampSyntax(props.body)) void loadCatalog().catch(() => undefined);
});

function toggleSpoiler(event: MouseEvent) {
  if (event.target instanceof Element) event.target.closest(".spoiler")?.toggleAttribute("shown");
}
</script>

<style scoped>
.markdown-body {
  font-size: 14px;
  line-height: 24px;
  overflow-wrap: anywhere;
  overflow-x: auto;
}

.markdown-body :deep(a[href]) {
  color: var(--primary-text);
}

.markdown-body :deep(p) {
  margin-bottom: 12px;
}

.markdown-body :deep(:not(pre) > code),
.markdown-body :deep(pre) {
  background: #272b30;
  color: #ebf0f5;
  font-size: 12px;
  line-height: 18px;
  max-width: 100%;
}

.markdown-body :deep(pre code) {
  background: transparent;
  padding: 10px 16px;
}
</style>
