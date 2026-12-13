<template>
  <form class="post-form" :class="{ 'is-editing': !!post }" @submit.prevent="submit">
    <h2 v-if="!post">回答を投稿する</h2>

    <div v-if="question" class="field-section">
      <div class="field-header">
        <label :for="titleInputId" class="field-label">タイトル</label>
        <span class="field-hint">最大 {{ titleLimit }} 文字</span>
      </div>
      <v-text-field
        :id="titleInputId"
        v-model="title"
        single-line
        :disabled="saving"
        :error-messages="titleError"
        hide-details="auto"
      />
    </div>

    <div v-if="question && category !== undefined" class="field-section">
      <div class="field-header">
        <label :for="categoryInputId" class="field-label">カテゴリ</label>
      </div>
      <v-select
        :id="categoryInputId"
        v-model="category"
        :items="QUESTION_CATEGORIES"
        :menu-icon="mdiChevronDown"
        single-line
        :disabled="saving"
        class="category-select"
      />
    </div>

    <div class="field-section">
      <div v-if="post" class="field-header">
        <label :for="bodyInputId" class="field-label">本文</label>
        <span class="field-hint">最大 {{ bodyLimit }} 文字</span>
      </div>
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
        </div>
        <textarea
          :id="bodyInputId"
          v-show="activeTab === '編集'"
          v-model="body"
          :aria-label="post ? undefined : '回答本文'"
          :placeholder="question ? '質問を書く…' : '回答を書く…'"
          :disabled="saving"
          :aria-invalid="!!bodyError"
        />
        <div v-if="activeTab === 'プレビュー'" class="preview">
          <MarkdownBody v-if="hasPostText(body)" :body="body" />
        </div>
      </div>
    </div>

    <p v-if="bodyError || error" class="text-error" role="alert">
      {{ bodyError || error }}
    </p>
    <div class="form-row">
      <span class="character-count"
        >{{ bodyLength.toLocaleString("ja-JP") }} / {{ bodyLimit }} 文字</span
      >
      <div class="actions">
        <v-btn v-if="post" variant="text" height="40" :disabled="saving" @click="emit('cancel')">
          キャンセル
        </v-btn>
        <v-btn
          type="submit"
          variant="flat"
          color="primary"
          height="40"
          :loading="saving"
          :disabled="!canSubmit"
          :aria-disabled="saving || undefined"
        >
          {{ post ? "変更を保存" : "回答を投稿する" }}
        </v-btn>
      </div>
    </div>
  </form>
</template>

<script setup lang="ts">
import { mdiChevronDown } from "@mdi/js";
import { ref, useId } from "vue";

import { usePostEditor, type PostEditorProps } from "../composables/usePostEditor";
import { hasPostText, MAX_BODY_LENGTH, MAX_TITLE_LENGTH } from "../lib/post";
import { QUESTION_CATEGORIES } from "../lib/question";
import type { SavedPost } from "../types/question";
import MarkdownBody from "./MarkdownBody.vue";

const props = defineProps<PostEditorProps>();
const emit = defineEmits<{
  cancel: [];
  saved: [post: SavedPost];
}>();
const {
  question,
  title,
  category,
  body,
  bodyLength,
  titleError,
  bodyError,
  saving,
  error,
  canSubmit,
  save,
} = usePostEditor(props);

defineExpose({ saving });

const titleInputId = useId();
const categoryInputId = useId();
const bodyInputId = useId();
const titleLimit = MAX_TITLE_LENGTH.toLocaleString("ja-JP");
const bodyLimit = MAX_BODY_LENGTH.toLocaleString("ja-JP");
const tabs = ["編集", "プレビュー"] as const;
const activeTab = ref<(typeof tabs)[number]>("編集");

async function submit() {
  const saved = await save();
  if (!saved) return;
  activeTab.value = "編集";
  emit("saved", saved);
}
</script>

<style scoped>
.post-form {
  --editor-height: 140px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.post-form.is-editing {
  --editor-height: 180px;
  gap: 20px;
}

.field-section {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.field-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.field-label {
  font-size: 13px;
  font-weight: 700;
  line-height: 18px;
}

.category-select {
  max-width: 240px;
}

.field-hint,
.character-count {
  font-size: 12px;
  line-height: 18px;
  color: var(--text-muted);
}

.form-row,
.actions,
.editor-tabs {
  display: flex;
  align-items: center;
}

.form-row,
.actions {
  gap: 8px;
}

.form-row {
  flex-wrap: wrap;
}

.actions {
  margin-left: auto;
}

h2 {
  margin: 0;
  font-size: 15px;
  line-height: 22px;
}

.editor {
  border: 1px solid var(--border);
  border-radius: var(--radius-sm);
  overflow: hidden;
}

.editor-tabs {
  height: 41px;
  padding-inline: 10px;
  gap: 4px;
  background: var(--subtle);
  border-bottom: 1px solid var(--border);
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
  min-height: var(--editor-height);
  padding: 10px 14px;
}

textarea {
  display: block;
  font-size: 13px;
  line-height: 22px;
  border: 0;
  height: var(--editor-height);
  resize: vertical;
  outline-offset: -2px;
}

textarea::placeholder {
  color: var(--text-muted);
  opacity: 1;
}
</style>
