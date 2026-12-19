<template>
  <PostForm
    v-model="body"
    v-bind="formProps"
    :saving="locked"
    mode="create-question"
    placeholder="本文を入力"
    @cancel="emit('cancel')"
    @submit="submit"
  >
    <QuestionFields
      v-model="draft"
      v-model:tag-input-error="tagInputError"
      creating
      :disabled="locked"
      :title-error="titleError"
      :tags-error="tagsError"
    />
  </PostForm>
</template>

<script setup lang="ts">
import { computed, inject, ref, watch } from "vue";

import PostForm from "@/components/post/PostForm.vue";
import QuestionFields from "@/components/post/QuestionFields.vue";
import { postDirtyKey, usePostEditor } from "@/composables/usePostEditor";
import { createQuestion } from "@/lib/api";
import { questionTitleError } from "@/lib/post";
import { questionTagsError } from "@/lib/question";
import type { QuestionDraft, SavedQuestion } from "@/types/question";

const props = defineProps<{ busy?: boolean }>();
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
    !props.busy &&
    !!draft.value.title &&
    !titleError.value &&
    !tagsError.value &&
    !tagInputError.value &&
    !!draft.value.category,
);
const locked = computed(() => saving.value || !!props.busy);

const dialogDirty = inject(postDirtyKey, undefined);
const isDirty = computed(
  () =>
    !!(
      draft.value.title ||
      draft.value.category !== undefined ||
      draft.value.tags.length > 0 ||
      body.value
    ),
);
watch(
  isDirty,
  (value) => {
    if (dialogDirty) dialogDirty.value = value;
  },
  { immediate: true },
);

async function submit() {
  const { title, category, tags } = draft.value;
  if (!category) return;
  const saved = await save(() => createQuestion({ title, category, tags, body: body.value }));
  if (saved) {
    if (dialogDirty) dialogDirty.value = false;
    emit("saved", saved);
  }
}
</script>
