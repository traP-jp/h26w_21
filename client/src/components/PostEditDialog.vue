<template>
  <PostDialog v-model="open" :title="title" max-width="640">
    <template #default="{ requestClose }">
      <PostEditor
        :post="post"
        :disabled="disabled"
        @cancel="requestClose"
        @partial-saved="emit('saved', $event)"
        @saved="onSaved"
      />
    </template>
  </PostDialog>
</template>

<script setup lang="ts">
import type { AnswerDetail, QuestionDetail, SavedPost } from "../types/question";
import PostDialog from "./PostDialog.vue";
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

function onSaved(saved: SavedPost) {
  open.value = false;
  emit("saved", saved);
}
</script>
