<template>
  <span class="attachment-chip" :class="{ 'is-missing': failed }">
    <img
      v-if="meta && isImageFile(meta.mime)"
      :src="fileContentUrl(fileId)"
      alt=""
      class="chip-thumb"
    />
    <v-icon v-else :icon="icon" size="18" class="chip-icon" aria-hidden="true" />
    <span class="chip-name" :title="meta?.name">{{ label }}</span>
    <span v-if="meta" class="chip-size">{{ formatFileSize(meta.size) }}</span>
    <button
      type="button"
      class="chip-remove"
      :disabled="disabled"
      :aria-label="`${meta?.name ?? 'ファイル'} の添付を外す`"
      @click="emit('remove')"
    >
      <v-icon :icon="mdiClose" size="14" />
    </button>
  </span>
</template>

<script setup lang="ts">
import { mdiClose, mdiFileAlertOutline, mdiFileOutline } from "@mdi/js";
import { computed, ref, watch } from "vue";

import { type FileMeta, fileContentUrl } from "@/lib/api";
import { fileIcon, formatFileSize, isImageFile, loadFileMeta } from "@/lib/files";

const props = defineProps<{ fileId: string; disabled: boolean }>();
const emit = defineEmits<{ remove: [] }>();

const meta = ref<FileMeta>();
const failed = ref(false);

watch(
  () => props.fileId,
  (id) => {
    meta.value = undefined;
    failed.value = false;
    loadFileMeta(id)
      .then((value) => {
        if (props.fileId === id) meta.value = value;
      })
      .catch(() => {
        if (props.fileId === id) failed.value = true;
      });
  },
  { immediate: true },
);

const icon = computed(() => {
  if (meta.value) return fileIcon(meta.value.mime);
  return failed.value ? mdiFileAlertOutline : mdiFileOutline;
});
const label = computed(() => {
  if (meta.value) return meta.value.name;
  return failed.value ? "見つからないファイル" : "読み込み中…";
});
</script>

<style scoped>
.attachment-chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  max-width: 280px;
  height: 32px;
  padding: 0 4px 0 6px;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--surface);
  font-size: 12px;
}

.chip-thumb {
  flex-shrink: 0;
  width: 20px;
  height: 20px;
  border-radius: 2px;
  object-fit: cover;
}

.chip-icon {
  flex-shrink: 0;
  color: var(--primary-text);
}

.attachment-chip.is-missing .chip-icon {
  color: var(--text-muted);
}

.chip-name {
  overflow: hidden;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.chip-size {
  flex-shrink: 0;
  color: var(--text-muted);
}

.chip-remove {
  display: inline-flex;
  border: 0;
  background: none;
  cursor: pointer;
  flex-shrink: 0;
  padding: 4px;
  border-radius: 2px;
  color: var(--text-muted);
}

.chip-remove:hover:not(:disabled) {
  background: var(--subtle);
  color: var(--text);
}
</style>
