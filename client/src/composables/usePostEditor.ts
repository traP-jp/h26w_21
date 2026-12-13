import { computed, ref } from "vue";

import { createAnswer, updateAnswer, updateQuestion } from "../lib/api";
import {
  hasPostText,
  MAX_BODY_LENGTH,
  MAX_TITLE_LENGTH,
  postTextLength,
  validPostText,
} from "../lib/post";
import type { AnswerDetail, QuestionChanges, QuestionDetail } from "../types/question";

export type PostEditorProps = { disabled: boolean } & (
  | { post: QuestionDetail | AnswerDetail; questionId?: never }
  | { post?: never; questionId: number }
);

export function usePostEditor(props: PostEditorProps) {
  // 再取得で post が置き換わっても、差分の基準は編集開始時のままにする。
  const { post, questionId } = props;
  const question = post && "title" in post ? post : undefined;
  const initialTitle = question?.title;
  const initialCategory = question?.category;
  const initialBody = post?.body ?? "";
  const title = ref(initialTitle ?? "");
  const category = ref(initialCategory);
  const body = ref(initialBody);
  const saving = ref(false);
  const error = ref("");
  const bodyLength = computed(() => postTextLength(body.value));
  const titleError = computed(() =>
    question && !validPostText(title.value, MAX_TITLE_LENGTH)
      ? `タイトルは空白以外を含む${MAX_TITLE_LENGTH}文字以内で入力してください。`
      : "",
  );
  const bodyError = computed(() => {
    if (bodyLength.value > MAX_BODY_LENGTH)
      return `本文は${MAX_BODY_LENGTH.toLocaleString("ja-JP")}文字以内で入力してください。`;
    if ((post || bodyLength.value > 0) && !hasPostText(body.value))
      return "本文を入力してください。";
    return "";
  });
  const changes = computed(() => {
    const fields: QuestionChanges = {};
    if (question && title.value !== initialTitle) fields.title = title.value;
    if (question && category.value !== undefined && category.value !== initialCategory) {
      fields.category = category.value;
    }
    if (body.value !== initialBody) fields.body = body.value;
    return fields;
  });

  const canSubmit = computed(
    () =>
      !props.disabled &&
      !titleError.value &&
      !bodyError.value &&
      Object.keys(changes.value).length > 0,
  );

  async function save() {
    if (saving.value || !canSubmit.value) return;
    saving.value = true;
    error.value = "";
    try {
      if (question) return await updateQuestion(question.id, changes.value);
      if (post) return await updateAnswer(post.id, body.value);
      const saved = await createAnswer(questionId, body.value);
      body.value = "";
      return saved;
    } catch (cause) {
      error.value = cause instanceof Error ? cause.message : "保存に失敗しました。";
    } finally {
      saving.value = false;
    }
  }

  return {
    question,
    title,
    category,
    body,
    bodyLength,
    titleError,
    bodyError,
    saving,
    error,
    canSubmit,
    save,
  };
}
