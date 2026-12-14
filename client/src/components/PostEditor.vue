<template>
  <PostForm
    v-model="body"
    v-bind="formProps"
    :mode="post ? 'edit' : 'reply'"
    :placeholder="question ? '質問を書く…' : '回答を書く…'"
    @cancel="emit('cancel')"
    @submit="submit"
  >
    <h2 v-if="!post">回答を投稿する</h2>
    <QuestionFields v-if="question" v-model="draft" :disabled="saving" :title-error="titleError" />
  </PostForm>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";

import { usePostEditor } from "../composables/usePostEditor";
import { createAnswer, replaceQuestionTags, updateAnswer, updateQuestion } from "../lib/api";
import { questionTitleError } from "../lib/post";
import { sameTags } from "../lib/question";
import type {
  AnswerDetail,
  QuestionChanges,
  QuestionDetail,
  QuestionDraft,
  SavedPost,
} from "../types/question";
import PostForm from "./PostForm.vue";
import QuestionFields from "./QuestionFields.vue";

const props = defineProps<
  { disabled: boolean } & (
    | { post: QuestionDetail | AnswerDetail; questionId?: never }
    | { post?: never; questionId: number }
  )
>();
const emit = defineEmits<{ cancel: []; saved: [post: SavedPost] }>();

// 詳細の再取得があっても、変更の比較には編集開始時の値を使う。
const { post, questionId } = props;
const question = post && "title" in post ? post : undefined;
const initial = {
  title: question?.title ?? "",
  category: question?.category,
  tags: question?.tags ?? [],
};
const initialBody = post?.body;
const { body, saving, formProps, save } = usePostEditor(canSubmit, initialBody);

const draft = ref<QuestionDraft>({ ...initial });
const titleError = computed(() => (question ? questionTitleError(draft.value.title) : ""));
const changes = computed(() => {
  const fields: QuestionChanges = {};
  const { title, category } = draft.value;
  if (question) {
    if (title !== initial.title) fields.title = title;
    if (category !== undefined && category !== initial.category) fields.category = category;
  }
  if (body.value !== initialBody) fields.body = body.value;
  return fields;
});

const tagsChanged = computed(() => !!question && !sameTags(draft.value.tags, initial.tags));

function canSubmit() {
  return (
    !props.disabled &&
    !titleError.value &&
    (!post || tagsChanged.value || Object.keys(changes.value).length > 0)
  );
}

async function submit() {
  const saved = await save<SavedPost>(async () => {
    if (question) {
      const savedQuestion = Object.keys(changes.value).length
        ? await updateQuestion(question.id, changes.value)
        : question;
      return tagsChanged.value ? replaceQuestionTags(question.id, draft.value.tags) : savedQuestion;
    }
    if (post) return updateAnswer(post.id, body.value);
    return createAnswer(questionId, body.value);
  });
  if (!saved) return;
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
