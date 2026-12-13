<template>
  <v-card tag="article" variant="flat" border class="post" :class="{ question }">
    <QuestionHeading v-if="question" :question="question" />
    <header>
      <PostAuthor :post="post" />
      <div v-if="post.permissions.canEdit || question?.permissions.canChangeStatus" class="actions">
        <v-btn
          v-if="post.permissions.canEdit"
          min-width="0"
          variant="flat"
          border
          :aria-label="editLabel"
          :disabled="disabled || changing"
          @click="startEditing"
        >
          編集
        </v-btn>
        <v-btn
          v-if="question?.permissions.canChangeStatus"
          variant="flat"
          border
          :loading="changing"
          :aria-disabled="changing || undefined"
          :disabled="disabled"
          @click="emit('changeStatus')"
        >
          {{ question.status === "open" ? "質問を閉じる" : "質問を再開する" }}
        </v-btn>
      </div>
    </header>
    <p v-if="statusError" role="alert" class="text-error">{{ statusError }}</p>
    <MarkdownBody :body="post.body" />
    <PostEditDialog
      v-if="post.permissions.canEdit"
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
  changing?: boolean;
  statusError?: string;
}>();
const emit = defineEmits<{
  saved: [post: SavedPost];
  changeStatus: [];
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
