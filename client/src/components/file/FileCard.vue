<template>
  <div class="file-card" :class="{ 'is-missing': state === 'missing' || state === 'error' }">
    <v-icon :icon="icon" size="28" class="file-icon" aria-hidden="true" />
    <div class="file-text">
      <template v-if="meta">
        <span class="file-name" :title="meta.name">{{ meta.name }}</span>
        <span class="file-sub">{{ formatFileSize(meta.size) }}</span>
      </template>
      <template v-else-if="state === 'missing'">
        <span class="file-name">ファイルが見つかりません</span>
        <span class="file-sub">削除された可能性があります</span>
      </template>
      <template v-else-if="state === 'error'">
        <span class="file-name">ファイルの情報を読み込めませんでした</span>
        <span class="file-sub">時間をおいて再度お試しください</span>
      </template>
      <template v-else>
        <span class="skel skel-name" />
        <span class="skel skel-sub" />
      </template>
    </div>
    <slot name="action">
      <v-btn
        v-if="meta"
        :href="fileContentUrl(fileId)"
        :download="meta.name"
        icon
        variant="text"
        size="32"
        rounded="sm"
        :aria-label="`${meta.name} をダウンロード`"
      >
        <v-icon :icon="mdiDownload" size="18" />
      </v-btn>
    </slot>
  </div>
</template>

<script setup lang="ts">
import { mdiDownload, mdiFileAlertOutline, mdiFileOutline } from "@mdi/js";
import { computed } from "vue";

import { type FileMeta, fileContentUrl } from "@/lib/api";
import { fileIcon, formatFileSize } from "@/lib/files";

const props = defineProps<{
  fileId: string;
  meta?: FileMeta;
  state: "loading" | "missing" | "error" | "ready";
}>();

const icon = computed(() => {
  if (props.meta) return fileIcon(props.meta.mime);
  return props.state === "loading" ? mdiFileOutline : mdiFileAlertOutline;
});
</script>

<style scoped>
.file-card {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 56px;
  padding: 8px 8px 8px 12px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--surface);
}

.file-icon {
  flex-shrink: 0;
  color: var(--primary-text);
}

.file-card.is-missing .file-icon {
  color: var(--text-muted);
}

.file-text {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.file-name {
  overflow: hidden;
  font-size: 13px;
  font-weight: 700;
  line-height: 20px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-card.is-missing .file-name {
  font-weight: 500;
  color: var(--text-secondary);
}

.file-sub {
  font-size: 12px;
  line-height: 16px;
  color: var(--text-muted);
}

.skel {
  display: block;
  height: 12px;
  border-radius: 4px;
  background: var(--subtle);
}

.skel-name {
  width: 60%;
}

.skel-sub {
  width: 30%;
}
</style>
