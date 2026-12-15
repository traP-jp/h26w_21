<template>
  <PostForm
    v-model="body"
    v-bind="formProps"
    mode="create-question"
    placeholder="本文を入力"
    @cancel="emit('cancel')"
    @submit="submit"
  >
    <QuestionFields
      v-model="draft"
      v-model:tag-input-error="tagInputError"
      creating
      :disabled="saving"
      :title-error="titleError"
      :tags-error="tagsError"
    />
  </PostForm>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";

import { usePostEditor } from "../composables/usePostEditor";
import { createQuestion } from "../lib/api";
import { questionTitleError } from "../lib/post";
import { questionTagsError } from "../lib/question";
import type { QuestionDraft, SavedQuestion } from "../types/question";
import PostForm from "./PostForm.vue";
import QuestionFields from "./QuestionFields.vue";

const draft = ref<QuestionDraft>({ title: "", tags: [] });
const tagInputError = ref("");
const emit = defineEmits<{
  cancel: [];
  saved: [question: SavedQuestion];
}>();
const titleError = computed(() => draft.value.title && questionTitleError(draft.value.title));
const tagsError = computed(() => questionTagsError(draft.value.tags));
const { body, saving, formProps, save } = usePostEditor(
  () =>
    !!draft.value.title &&
    !titleError.value &&
    !tagsError.value &&
    !tagInputError.value &&
    !!draft.value.category,
);

async function submit() {
  const { title, category, tags } = draft.value;
  if (!category) return;
  const saved = await save(() => createQuestion({ title, category, tags, body: body.value }));
  if (saved) emit("saved", saved);
}
</script>
