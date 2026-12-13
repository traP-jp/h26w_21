<template>
  <v-dialog v-model="open" max-width="640" :persistent="saving">
    <v-card border class="edit-dialog-card">
      <div class="dialog-header">
        <h2 class="dialog-title">{{ title }}</h2>
        <v-btn
          icon
          variant="text"
          size="28"
          rounded="sm"
          aria-label="閉じる"
          :disabled="saving"
          class="close-button"
          @click="close"
        >
          <v-icon :icon="mdiClose" size="18" />
        </v-btn>
      </div>

      <PostEditor
        v-if="open"
        ref="editor"
        :post="post"
        :disabled="disabled"
        @cancel="close"
        @saved="onSaved"
      />
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { mdiClose } from "@mdi/js";
import { computed, useTemplateRef } from "vue";

import type { AnswerDetail, QuestionDetail, SavedPost } from "../types/question";
import PostEditor from "./PostEditor.vue";

const open = defineModel<boolean>({ required: true });
defineProps<{
  title: string;
  post: QuestionDetail | AnswerDetail;
  disabled: boolean;
}>();

const emit = defineEmits<{
  saved: [post: SavedPost];
}>();

const editor = useTemplateRef<InstanceType<typeof PostEditor>>("editor");
const saving = computed(() => editor.value?.saving ?? false);

function close() {
  if (!saving.value) open.value = false;
}

function onSaved(saved: SavedPost) {
  open.value = false;
  emit("saved", saved);
}
</script>

<style scoped>
.edit-dialog-card {
  gap: 20px;
  padding: 24px;
  box-shadow:
    0 14px 36px rgba(15, 23, 42, 0.13),
    0 3px 8px rgba(15, 23, 42, 0.07);
}

.dialog-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.dialog-title {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  line-height: 28px;
}

.close-button {
  color: var(--text-muted);
}

@media (max-width: 599.98px) {
  .edit-dialog-card {
    padding: 16px;
    gap: 16px;
  }
}
</style>
