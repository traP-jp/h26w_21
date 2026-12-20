<template>
  <AppHeader />

  <v-main tag="div">
    <main class="file-page">
      <v-sheet border class="file-box">
        <template v-if="meta">
          <img
            v-if="isImageFile(meta.mime)"
            :src="fileContentUrl(meta.id)"
            :alt="meta.name"
            class="file-preview"
          />
          <v-icon v-else :icon="fileIcon(meta.mime)" size="64" class="file-icon" />
          <h1 class="file-title">{{ meta.name }}</h1>
          <p class="file-meta">
            {{ formatFileSize(meta.size) }}・@{{ meta.uploader.traqId }} が
            {{ formatPostDate(meta.createdAt) }} にアップロード
          </p>
          <v-btn
            :href="fileContentUrl(meta.id)"
            :download="meta.name"
            :prepend-icon="mdiDownload"
            color="primary"
            variant="flat"
          >
            ダウンロード
          </v-btn>
        </template>

        <template v-else-if="errorMessage">
          <v-icon :icon="mdiFileAlertOutline" size="64" class="file-icon is-muted" />
          <h1 class="file-title">{{ errorMessage }}</h1>
          <v-btn :to="{ name: 'home' }" color="primary" variant="flat">ホームに戻る</v-btn>
        </template>

        <v-progress-circular v-else indeterminate color="primary" aria-label="読み込み中" />
      </v-sheet>
    </main>
  </v-main>
</template>

<script setup lang="ts">
import { mdiDownload, mdiFileAlertOutline } from "@mdi/js";
import { ref, watch } from "vue";
import { useRoute } from "vue-router";

import AppHeader from "@/components/layout/AppHeader.vue";
import { ApiError, type FileMeta, fileContentUrl } from "@/lib/api";
import { fileIcon, formatFileSize, isImageFile, loadFileMeta } from "@/lib/files";
import { formatPostDate } from "@/lib/post";

// 本文の途中に書かれたファイル URL（/files/{id}）を開いたときのページ。
const route = useRoute();
const meta = ref<FileMeta>();
const errorMessage = ref("");

watch(
  () => route.params.id,
  async (id) => {
    meta.value = undefined;
    errorMessage.value = "";
    if (typeof id !== "string") return;
    try {
      const value = await loadFileMeta(id);
      if (route.params.id === id) meta.value = value;
    } catch (cause) {
      if (route.params.id !== id) return;
      errorMessage.value =
        cause instanceof ApiError && (cause.status === 404 || cause.status === 400)
          ? "ファイルが見つかりません"
          : "ファイルの情報を読み込めませんでした";
    }
  },
  { immediate: true },
);
</script>

<style scoped>
.file-page {
  display: flex;
  justify-content: center;
  padding: 64px 24px;
}

.file-box {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  width: 100%;
  max-width: 640px;
  padding: 32px 24px;
  text-align: center;
  border-color: var(--border);
}

.file-preview {
  max-width: 100%;
  max-height: 60dvh;
  border-radius: var(--radius-sm);
  object-fit: contain;
}

.file-icon {
  color: var(--primary-text);
}

.file-icon.is-muted {
  color: var(--text-muted);
}

.file-title {
  margin: 0;
  font-size: 18px;
  font-weight: 700;
  line-height: 28px;
  overflow-wrap: anywhere;
}

.file-meta {
  margin: 0;
  font-size: 13px;
  color: var(--text-secondary);
}
</style>
