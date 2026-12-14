<template>
  <PostDialog v-model="open" :title="title" :saving="saving" max-width="640">
    <PostEditor
      v-if="open"
      :post="post"
      :disabled="disabled"
      @cancel="open = false"
      @saving="saving = $event"
      @saved="onSaved"
    />
  </PostDialog>
</template>

<script setup lang="ts">
import { ref } from "vue";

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

const saving = ref(false);

function onSaved(saved: SavedPost) {
  open.value = false;
  emit("saved", saved);
}
</script>
