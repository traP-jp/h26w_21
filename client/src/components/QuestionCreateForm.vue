<template>
  <PostForm
    v-model="body"
    v-bind="formProps"
    mode="create-question"
    placeholder="本文を入力"
    class="create-form"
    @cancel="emit('cancel')"
    @submit="submit"
  >
    <QuestionFields v-model="draft" creating :disabled="saving" :title-error="titleError" />
  </PostForm>
</template>

<script setup lang="ts">
import { computed, ref, watch } from "vue";

import { usePostEditor } from "../composables/usePostEditor";
import { createQuestion } from "../lib/api";
import { questionTitleError } from "../lib/post";
import type { QuestionDraft, SavedQuestion } from "../types/question";
import PostForm from "./PostForm.vue";
import QuestionFields from "./QuestionFields.vue";

const draft = ref<QuestionDraft>({ title: "", tags: [] });
const emit = defineEmits<{
  cancel: [];
  saving: [value: boolean];
  saved: [question: SavedQuestion];
}>();
const titleError = computed(() => draft.value.title && questionTitleError(draft.value.title));
const { body, saving, formProps, save } = usePostEditor(
  () => !!draft.value.title && !titleError.value && !!draft.value.category,
);

watch(saving, (value) => emit("saving", value));

async function submit() {
  const { title, category, tags } = draft.value;
  if (!category) return;
  const saved = await save(() => createQuestion({ title, category, tags, body: body.value }));
  if (saved) emit("saved", saved);
}
</script>

<style scoped>
.create-form {
  --category-width: 272px;
  --editor-height: clamp(140px, 23dvh, 240px);
  --form-gap: 16px;
  --editor-font-size: 14px;
  --editor-line-height: 24px;
}

.create-form :deep(.v-field) {
  font-size: var(--editor-font-size);
  --v-input-control-height: 44px;
}
</style>
