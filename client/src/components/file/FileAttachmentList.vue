<template>
  <ul v-if="fileIds.length" class="attachments" aria-label="添付ファイル">
    <li v-for="item in items" :key="item.id" class="attachment" :class="item.kind">
      <!-- 画像はサムネイルを出し、クリックで拡大する。 -->
      <button
        v-if="item.kind === 'image' && item.meta"
        type="button"
        class="image-tile"
        :aria-label="`${item.meta.name} を拡大表示`"
        @click="viewing = item.meta"
      >
        <img :src="fileContentUrl(item.id)" :alt="item.meta.name" loading="lazy" />
      </button>

      <FileCard v-else :file-id="item.id" :meta="item.meta" :state="item.state" />
    </li>
  </ul>

  <v-dialog
    :model-value="!!viewing"
    max-width="min(1080px, 96vw)"
    @update:model-value="viewing = undefined"
  >
    <v-card v-if="viewing" class="viewer" border>
      <img :src="fileContentUrl(viewing.id)" :alt="viewing.name" class="viewer-image" />
      <div class="viewer-footer">
        <div class="viewer-meta">
          <span class="viewer-name">{{ viewing.name }}</span>
          <span class="viewer-size">{{ formatFileSize(viewing.size) }}</span>
        </div>
        <v-btn
          :href="fileContentUrl(viewing.id)"
          :download="viewing.name"
          :prepend-icon="mdiDownload"
          variant="flat"
          color="primary"
          height="36"
        >
          ダウンロード
        </v-btn>
        <v-btn
          icon
          variant="text"
          size="36"
          rounded="sm"
          aria-label="閉じる"
          @click="viewing = undefined"
        >
          <v-icon :icon="mdiClose" size="20" />
        </v-btn>
      </div>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { mdiClose, mdiDownload } from "@mdi/js";
import { computed, reactive, ref, watch } from "vue";

import { ApiError, type FileMeta, fileContentUrl } from "@/lib/api";
import { formatFileSize, isImageFile, loadFileMeta } from "@/lib/files";

import FileCard from "./FileCard.vue";

const props = defineProps<{ fileIds: string[] }>();

type LoadState = "loading" | "missing" | "error" | "ready";
const metas = reactive(new Map<string, FileMeta>());
const states = reactive(new Map<string, LoadState>());
const viewing = ref<FileMeta>();

watch(
  () => props.fileIds,
  (ids) => {
    for (const id of ids) {
      if (states.has(id)) continue;
      states.set(id, "loading");
      loadFileMeta(id)
        .then((meta) => {
          metas.set(id, meta);
          states.set(id, "ready");
        })
        .catch((cause: unknown) => {
          states.set(id, cause instanceof ApiError && cause.status === 404 ? "missing" : "error");
        });
    }
  },
  { immediate: true },
);

// 画像を先に並べ、それ以外のファイルはカードにする。
const items = computed(() =>
  props.fileIds
    .map((id) => {
      const meta = metas.get(id);
      const kind = meta && isImageFile(meta.mime) ? ("image" as const) : ("file" as const);
      return { id, meta, kind, state: states.get(id) ?? "loading" };
    })
    .sort((a, b) => Number(b.kind === "image") - Number(a.kind === "image")),
);
</script>

<style scoped>
.attachments {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 12px 0 0;
  padding: 0;
  list-style: none;
}

.attachment.image {
  flex: 0 1 240px;
}

.attachment.file {
  flex: 1 1 100%;
  max-width: 400px;
}

.image-tile {
  display: block;
  width: 100%;
  height: 160px;
  padding: 0;
  overflow: hidden;
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  background: var(--subtle);
  cursor: zoom-in;
}

.image-tile img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: contain;
  transition: transform 0.15s ease;
}

.image-tile:hover img {
  transform: scale(1.03);
}

.viewer {
  border-color: var(--border);
}

.viewer-image {
  display: block;
  max-width: 100%;
  max-height: calc(90dvh - 64px);
  margin: 0 auto;
  object-fit: contain;
  background: var(--subtle);
}

.viewer-footer {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 12px 12px 20px;
  border-top: 1px solid var(--border);
}

.viewer-meta {
  display: flex;
  flex: 1;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
}

.viewer-name {
  overflow: hidden;
  font-size: 14px;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.viewer-size {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--text-muted);
}
</style>
