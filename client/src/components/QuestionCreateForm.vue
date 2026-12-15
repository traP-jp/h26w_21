<template>
  <PostForm
    v-model="body"
    v-bind="formProps"
    mode="create-question"
    placeholder="本文を入力"
    @cancel="emit('cancel')"
    @submit="submit"
  >
    <QuestionFields v-model="draft" creating :disabled="saving" :title-error="titleError" />
  </PostForm>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";

import { usePostEditor } from "../composables/usePostEditor";
import { createQuestion } from "../lib/api";
import { questionTitleError } from "../lib/post";
import type { QuestionDraft, SavedQuestion } from "../types/question";
import PostForm from "./PostForm.vue";
import QuestionFields from "./QuestionFields.vue";

const draft = ref<QuestionDraft>({ title: "", tags: [] });
const emit = defineEmits<{
  cancel: [];
  saved: [question: SavedQuestion];
}>();
const titleError = computed(() => draft.value.title && questionTitleError(draft.value.title));
const { body, saving, formProps, save } = usePostEditor(
  () => !!draft.value.title && !titleError.value && !!draft.value.category,
);

async function submit() {
  const { title, category, tags } = draft.value;
  if (!category) return;
  const saved = await save(() => createQuestion({ title, category, tags, body: body.value }));
  if (saved) emit("saved", saved);
}
</script>
