<template>
  <v-card tag="article" variant="flat" border class="post" :class="{ question }">
    <QuestionHeading v-if="question" :question="question" />
    <header>
      <PostAuthor :post="post" />
      <div v-if="post.permissions.isAuthor || question?.permissions.canClose" class="actions">
        <v-btn
          v-if="post.permissions.isAuthor"
          min-width="0"
          variant="flat"
          border
          :aria-label="editLabel"
          :disabled="disabled"
          @click="startEditing"
        >
          編集
        </v-btn>
        <v-btn
          v-if="question?.permissions.canClose"
          variant="flat"
          border
          :loading="closing"
          :aria-disabled="closing || undefined"
          :disabled="disabled && !closing"
          @click="emit('close')"
        >
          質問を閉じる
        </v-btn>
      </div>
    </header>
    <p v-if="closeError" role="alert" class="text-error">{{ closeError }}</p>
    <MarkdownBody :body="post.body" />
    <PostEditDialog
      v-if="post.permissions.isAuthor"
      v-model="editing"
      :title="editLabel"
      :post="post"
      :disabled="disabled"
      @saved="emit('saved', $event)"
    />
  </v-card>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";

import type { AnswerDetail, QuestionDetail, SavedPost } from "../types/question";
import MarkdownBody from "./MarkdownBody.vue";
import PostAuthor from "./PostAuthor.vue";
import PostEditDialog from "./PostEditDialog.vue";
import QuestionHeading from "./QuestionHeading.vue";

const props = defineProps<{
  post: QuestionDetail | AnswerDetail;
  disabled: boolean;
  closing?: boolean;
  closeError?: string;
}>();
const emit = defineEmits<{
  saved: [post: SavedPost];
  close: [];
  edit: [];
}>();
const question = computed(() => ("title" in props.post ? props.post : undefined));
const editLabel = computed(() => (question.value ? "質問を編集" : "回答を編集"));
const editing = ref(false);

function startEditing() {
  emit("edit");
  editing.value = true;
}
</script>

<style scoped>
.post {
  display: flex;
  flex-direction: column;
  padding: 24px;
  gap: 12px;
}

@media (min-width: 600px) {
  .post.question {
    padding: 28px;
  }
}

header,
.actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.actions {
  margin-left: auto;
}

.actions .v-btn {
  color: var(--text-secondary);
  padding-inline: 12px;
}

@media (max-width: 599.98px) {
  .post {
    padding: 16px;
  }
}
</style>
