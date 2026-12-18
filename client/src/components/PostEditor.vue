<template>
  <PostForm
    v-model="body"
    v-bind="formProps"
    :mode="post ? 'edit' : 'reply'"
    :placeholder="question ? '質問を書く…' : '回答を書く…'"
    :can-close="canClose"
    :closing="closing"
    @cancel="emit('cancel')"
    @close="emit('close')"
    @submit="submit"
  >
    <h2 v-if="!post">回答を投稿する</h2>
    <QuestionFields
      v-if="question"
      v-model="draft"
      v-model:tag-input-error="tagInputError"
      :disabled="saving"
      :title-error="titleError"
      :tags-error="tagsError"
    />
  </PostForm>
</template>

<script setup lang="ts">
import { computed, inject, ref, watch } from "vue";

import { postDirtyKey, usePostEditor } from "../composables/usePostEditor";
import { createAnswer, replaceQuestionTags, updateAnswer, updateQuestion } from "../lib/api";
import { questionTitleError } from "../lib/post";
import { questionTagsError, sameTags } from "../lib/question";
import type {
  AnswerDetail,
  QuestionChanges,
  QuestionDetail,
  QuestionDraft,
  SavedPost,
  SavedQuestion,
} from "../types/question";
import PostForm from "./PostForm.vue";
import QuestionFields from "./QuestionFields.vue";

const props = defineProps<
  { disabled: boolean; canClose?: boolean; closing?: boolean } & (
    | { post: QuestionDetail | AnswerDetail; questionId?: never }
    | { post?: never; questionId: number }
  )
>();
const emit = defineEmits<{
  cancel: [];
  close: [];
  saved: [post: SavedPost];
  partialSaved: [post: SavedQuestion];
}>();

// 詳細の再取得があっても、変更の比較には編集開始時の値を使う。
const { post, questionId } = props;
const question = post && "title" in post ? post : undefined;
const initial = ref({
  title: question?.title ?? "",
  category: question?.category,
  tags: [...(question?.tags ?? [])],
});
const initialBody = ref(post?.body);
const { body, saving, formProps, save } = usePostEditor(canSubmit, initialBody.value);

const draft = ref<QuestionDraft>({ ...initial.value, tags: [...initial.value.tags] });
const tagInputError = ref("");
const titleError = computed(() => (question ? questionTitleError(draft.value.title) : ""));
const tagsError = computed(() => (question ? questionTagsError(draft.value.tags) : ""));
const changes = computed(() => {
  const fields: QuestionChanges = {};
  const { title, category } = draft.value;
  if (question) {
    if (title !== initial.value.title) fields.title = title;
    if (category !== undefined && category !== initial.value.category) fields.category = category;
  }
  if (body.value !== initialBody.value) fields.body = body.value;
  return fields;
});

const tagsChanged = computed(() => !!question && !sameTags(draft.value.tags, initial.value.tags));
const hasChanges = computed(
  () => !!post && (tagsChanged.value || Object.keys(changes.value).length > 0),
);

const dialogDirty = inject(postDirtyKey, undefined);
watch(
  hasChanges,
  (dirty) => {
    if (dialogDirty) dialogDirty.value = dirty;
  },
  { immediate: true },
);

function canSubmit() {
  return (
    !props.disabled &&
    !titleError.value &&
    !tagsError.value &&
    !tagInputError.value &&
    (!post || hasChanges.value)
  );
}

async function submit() {
  const saved = await save<SavedPost>(async () => {
    if (question) {
      let savedQuestion: SavedQuestion | undefined;
      if (Object.keys(changes.value).length) {
        savedQuestion = await updateQuestion(question.id, changes.value);
        if (!tagsChanged.value) return savedQuestion;
        // タグ更新が失敗しても、保存済みの質問本体と差分基準を同期しておく。
        initial.value = {
          ...initial.value,
          title: savedQuestion.title,
          category: savedQuestion.category,
        };
        initialBody.value = savedQuestion.body;
        emit("partialSaved", savedQuestion);
      }
      return tagsChanged.value
        ? replaceQuestionTags(question.id, draft.value.tags)
        : (savedQuestion ?? question);
    }
    if (post) return updateAnswer(post.id, body.value);
    return createAnswer(questionId, body.value);
  });
  if (!saved) return;
  if (dialogDirty) dialogDirty.value = false;
  if (!post) body.value = "";
  emit("saved", saved);
}
</script>

<style scoped>
h2 {
  margin: 0;
  font-size: 15px;
  line-height: 22px;
}
</style>
