import { computed, ref, watch } from "vue";

import { closeQuestion, getQuestionDetail, getUnansweredCount } from "../lib/api";
import type { QuestionDetail, SavedPost } from "../types/question";
import { useRequestSignal } from "./useRequestSignal";

export function useQuestionDetail(questionId: () => number) {
  const question = ref<QuestionDetail>();
  const isLoading = ref(false);
  const errorMessage = ref("");
  const closing = ref(false);
  const writesDisabled = computed(() => closing.value || isLoading.value || !!errorMessage.value);
  const closeError = ref("");
  const reloadRequest = ref({ afterSave: false });

  function reload() {
    reloadRequest.value = { afterSave: false };
  }

  watch(
    [questionId, reloadRequest],
    async ([id, request], [previousId]) => {
      if (id !== previousId) {
        question.value = undefined;
        closeError.value = "";
        closing.value = false;
      }
      const signal = useRequestSignal();
      isLoading.value = true;
      errorMessage.value = "";
      try {
        const result = await getQuestionDetail(id, signal);
        if (!signal.aborted) question.value = result;
      } catch (cause) {
        if (signal.aborted) return;
        const message = cause instanceof Error ? cause.message : "質問の読み込みに失敗しました。";
        errorMessage.value =
          id === previousId && request.afterSave
            ? `保存しましたが、再読み込みに失敗しました。${message}`
            : message;
      } finally {
        if (!signal.aborted) isLoading.value = false;
      }
    },
    { immediate: true },
  );

  // 件数の取得は、詳細の読み込みが失敗しても独立して完了させる。
  const unansweredCount = ref<number | null>(null);
  const countReloadKey = ref(0);
  watch(
    [questionId, countReloadKey],
    async () => {
      const signal = useRequestSignal();
      try {
        const count = await getUnansweredCount(signal);
        if (!signal.aborted) unansweredCount.value = count;
      } catch {
        if (!signal.aborted) unansweredCount.value = null;
      }
    },
    { immediate: true },
  );

  function onSaved(saved: SavedPost) {
    const current = question.value;
    const id = "questionId" in saved ? saved.questionId : saved.id;
    if (!current || current.id !== id) return;

    // 先に開始した再取得の結果が、今回の保存内容を上書きするのを防ぐ。
    let needsReload = isLoading.value;
    if ("questionId" in saved) {
      const answer = current.answers.find((item) => item.id === saved.id);
      if (answer) Object.assign(answer, saved);
      else {
        // 新規回答の表示順は詳細 API で確定する。再取得に失敗しても保存結果は残す。
        current.answers.push({
          ...saved,
          permissions: { isAuthor: true },
        });
        current.answerCount = current.answers.length;
        if (current.status === "open" && current.answerCount === 1) countReloadKey.value++;
        needsReload = true;
      }
    } else {
      if (current.status !== saved.status && current.answerCount === 0) countReloadKey.value++;
      Object.assign(current, saved);
      if (saved.status === "closed" && !("permissions" in saved)) {
        current.permissions = { ...current.permissions, canClose: false };
      }
    }
    if (needsReload) reloadRequest.value = { afterSave: true };
  }

  async function close() {
    const current = question.value;
    if (!current?.permissions.canClose || writesDisabled.value) return;
    const { id } = current;
    closing.value = true;
    closeError.value = "";
    try {
      const saved = await closeQuestion(id);
      onSaved(saved);
    } catch (cause) {
      if (questionId() === id) {
        closeError.value = cause instanceof Error ? cause.message : "質問を閉じられませんでした。";
      }
    } finally {
      if (questionId() === id) closing.value = false;
    }
  }

  return {
    question,
    unansweredCount,
    isLoading,
    errorMessage,
    writesDisabled,
    reload,
    onSaved,
    close,
    closing,
    closeError,
  };
}
