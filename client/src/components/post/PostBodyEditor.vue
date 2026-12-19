<template>
  <div class="editor input-frame" :class="{ 'is-error': !!errorId }">
    <div class="editor-tabs" role="group" aria-label="本文の表示切り替え">
      <v-btn
        v-for="tab in tabs"
        :key="tab"
        class="editor-tab"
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
    <div v-if="activeTab === 'プレビュー'" class="preview" :class="{ 'is-empty': !hasBody }">
      <MarkdownBody v-if="hasBody" :body="body" />
      <span v-else class="preview-empty">プレビューする内容がありません</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";

import MarkdownBody from "@/components/common/MarkdownBody.vue";
import { hasPostText } from "@/lib/post";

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

const hasBody = computed(() => hasPostText(body.value));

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
  flex-wrap: wrap;
  padding: 4px 10px;
  gap: 4px;
  background: var(--subtle);
  border-bottom: 1px solid var(--border);
}

.editor-tab {
  padding-inline: 10px;
  border-radius: 2px;
  color: var(--text-secondary);
}

.editor-tab[aria-pressed="true"] {
  color: var(--primary);
}

textarea,
.preview {
  width: 100%;
  min-height: var(--editor-height, 180px);
  padding: 10px 14px;
}

.preview.is-empty {
  display: flex;
  align-items: center;
  justify-content: center;
}

.preview-empty {
  font-size: 13px;
  color: var(--text-muted);
}

textarea {
  display: block;
  font-size: var(--editor-font-size, 13px);
  line-height: var(--editor-line-height, 22px);
  border: 0;
  resize: vertical;
  outline: none;
}

textarea::placeholder {
  color: var(--text-muted);
  opacity: 1;
}
</style>
