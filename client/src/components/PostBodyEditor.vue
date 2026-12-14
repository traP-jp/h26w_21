<template>
  <div class="editor">
    <div class="editor-tabs" role="group" aria-label="本文の表示切り替え">
      <v-btn
        v-for="tab in tabs"
        :key="tab"
        :variant="activeTab === tab ? 'flat' : 'text'"
        height="32"
        min-width="0"
        :border="activeTab === tab"
        :aria-pressed="activeTab === tab"
        @click="activeTab = tab"
      >
        {{ tab }}
      </v-btn>
      <v-btn
        v-if="newQuestion"
        variant="text"
        size="small"
        aria-label="ファイル添付"
        min-width="0"
        disabled
        class="attach"
      >
        <v-icon :icon="mdiPaperclip" />
        <span class="d-none d-sm-inline ml-2">ファイル添付</span>
      </v-btn>
    </div>
    <textarea
      :id="inputId"
      v-show="activeTab === '編集'"
      v-model="body"
      :aria-label="label"
      :placeholder="placeholder"
      :disabled="disabled"
      :aria-invalid="!!errorId"
      :aria-describedby="errorId"
      :required="newQuestion"
    />
    <div v-if="activeTab === 'プレビュー'" class="preview">
      <MarkdownBody v-if="hasPostText(body)" :body="body" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { mdiPaperclip } from "@mdi/js";
import { ref, watch } from "vue";

import { hasPostText } from "../lib/post";
import MarkdownBody from "./MarkdownBody.vue";

const tabs = ["編集", "プレビュー"] as const;
const activeTab = ref<(typeof tabs)[number]>("編集");
const body = defineModel<string>({ required: true });
defineProps<{
  inputId: string;
  label?: string;
  placeholder: string;
  disabled: boolean;
  errorId?: string;
  newQuestion?: boolean;
}>();

// プレビューから回答を投稿した後も、次の回答をすぐに入力できるようにする。
watch(body, (value) => {
  if (!value) activeTab.value = "編集";
});
</script>

<style scoped>
.editor {
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  overflow: hidden;
}

.editor-tabs {
  display: flex;
  align-items: center;
  min-height: 41px;
  flex-wrap: wrap;
  padding-inline: 10px;
  gap: 4px;
  background: var(--subtle);
  border-bottom: 1px solid var(--border);
}

.attach {
  margin-left: auto;
}

.editor-tabs .v-btn {
  padding-inline: 10px;
  border-radius: 2px;
  color: var(--text-secondary);
}

.editor-tabs [aria-pressed="true"] {
  color: var(--primary);
}

textarea,
.preview {
  width: 100%;
  min-height: var(--editor-height, 180px);
  padding: 10px 14px;
}

textarea {
  display: block;
  font-size: var(--editor-font-size, 13px);
  line-height: var(--editor-line-height, 22px);
  border: 0;
  resize: vertical;
  outline-offset: -2px;
}

textarea::placeholder {
  color: var(--text-muted);
  opacity: 1;
}
</style>
