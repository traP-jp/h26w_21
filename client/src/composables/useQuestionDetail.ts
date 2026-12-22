import { computed, ref, watch } from "vue";

import {
  closeQuestion,
  createAnswer,
  getQuestionDetail,
  markQuestionRead,
  replaceQuestionTags,
  setAnswerHeart,
  setAnswerStamp,
  setQuestionStamp,
  setQuestionInterest,
} from "@/lib/api";
import { hasPostText } from "@/lib/post";
import { rememberStamp } from "@/lib/stamps";
import type { MemberProfile, QuestionDetail, SavedPost } from "@/types/question";

import { refreshInterestUnread } from "./useInterestUnread";
import { useMe } from "./useMe";
import { useRequestSignal } from "./useRequestSignal";

function syncAuthorDisplayName(target: QuestionDetail | undefined, profile: MemberProfile | null) {
  if (!target || !profile) return;
  if (target.author.traqId === profile.traqId) {
    target.author.displayName = profile.displayName;
  }
  for (const answer of target.answers) {
    if (answer.author.traqId === profile.traqId) {
      answer.author.displayName = profile.displayName;
    }
  }
}

export function useQuestionDetail(questionId: () => number) {
  const question = ref<QuestionDetail>();
  const isLoading = ref(false);
  const errorMessage = ref("");
  const closing = ref(false);
  const writesDisabled = computed(() => closing.value || isLoading.value || !!errorMessage.value);
  const closeError = ref("");
  const actionError = ref("");
  const reloadRequest = ref({ afterSave: false });
  const { me } = useMe();
  let togglingInterest = false;
  const pendingHeartIds = new Set<number>();
  const reactionQueues = new Map<string, Promise<void>>();

  function enqueueReaction(key: string, task: () => Promise<void>) {
    const previous = reactionQueues.get(key) ?? Promise.resolve();
    const current = previous.then(task, task);
    reactionQueues.set(key, current);
    return current.finally(() => {
      if (reactionQueues.get(key) === current) {
        reactionQueues.delete(key);
      }
    });
  }

  function runAnswerReaction(
    id: number,
    answerId: number,
    request: () => Promise<QuestionDetail["answers"][number]["reactions"]>,
    fallbackError: string,
  ) {
    actionError.value = "";
    return enqueueReaction(`answer:${answerId}`, async () => {
      try {
        const reactions = await request();
        if (questionId() === id && question.value) {
          const target = question.value.answers.find((item) => item.id === answerId);
          if (target) target.reactions = reactions;
        }
      } catch (cause) {
        if (questionId() === id) {
          actionError.value = cause instanceof Error ? cause.message : fallbackError;
        }
      }
    });
  }

  watch([() => me.value?.traqId, () => me.value?.displayName], () => {
    syncAuthorDisplayName(question.value, me.value);
  });

  // 詳細を開いたら、それまでの回答を既読にする。失敗しても表示は続け、次に開いたときに再度試す。
  async function markRead(id: number) {
    try {
      const { unreadCount } = await markQuestionRead(id);
      if (questionId() === id && question.value) question.value.unreadCount = unreadCount;
      void refreshInterestUnread();
    } catch {
      // 既読化は表示に必須ではないため、エラーは出さない。
    }
  }

  function reload() {
    reloadRequest.value = { afterSave: false };
  }

  watch(
    [questionId, reloadRequest],
    async ([id, request], [previousId]) => {
      if (id !== previousId) {
        question.value = undefined;
        closeError.value = "";
        actionError.value = "";
        closing.value = false;
      }
      const signal = useRequestSignal();
      isLoading.value = true;
      errorMessage.value = "";
      try {
        const result = await getQuestionDetail(id, signal);
        if (!signal.aborted) {
          question.value = result;
          if (result.unreadCount > 0) void markRead(id);
        }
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
        needsReload = true;
      }
    } else {
      Object.assign(current, saved);
      if (saved.status === "closed" && !("permissions" in saved)) {
        current.permissions = { ...current.permissions, canClose: false };
      }
    }
    if (needsReload) reloadRequest.value = { afterSave: true };
  }

  // お礼のコメントを投稿し終えた質問。閉じるのに失敗して再試行するとき、コメントを二重に投稿しない。
  let thanksPostedFor: number | undefined;

  /** お礼のコメントが入力されていれば回答として投稿してから、質問を閉じる。 */
  async function close(thanks = "") {
    const current = question.value;
    if (!current?.permissions.canClose || writesDisabled.value) return false;
    const { id } = current;
    closing.value = true;
    closeError.value = "";
    let postedThanks: SavedPost | undefined;
    try {
      if (hasPostText(thanks) && thanksPostedFor !== id) {
        postedThanks = await createAnswer(id, thanks);
        thanksPostedFor = id;
      }
      const saved = await closeQuestion(id);
      // 回答の追加で始まる再取得が、閉じる前の状態で上書きしないよう、両方終えてから反映する。
      if (postedThanks) onSaved(postedThanks);
      onSaved(saved);
      return true;
    } catch (cause) {
      if (postedThanks) onSaved(postedThanks);
      if (questionId() === id) {
        const message = cause instanceof Error ? cause.message : "質問を閉じられませんでした。";
        closeError.value =
          thanksPostedFor === id
            ? `お礼のコメントは投稿しましたが、質問を閉じられませんでした。${message}`
            : message;
      }
      return false;
    } finally {
      if (questionId() === id) closing.value = false;
    }
  }

  async function toggleInterest() {
    const current = question.value;
    if (!current || togglingInterest || writesDisabled.value) return;
    const { id } = current;
    togglingInterest = true;
    actionError.value = "";
    try {
      const updated = await setQuestionInterest(id, !current.interested);
      if (questionId() === id && question.value) {
        question.value.interested = updated.interested;
        question.value.interestCount = updated.interestCount;
        question.value.interestedMembers = updated.interestedMembers;
        question.value.unreadCount = updated.unreadCount;
      }
      void refreshInterestUnread();
    } catch (cause) {
      if (questionId() === id) {
        actionError.value =
          cause instanceof Error ? cause.message : "「気になる」の更新に失敗しました。";
      }
    } finally {
      togglingInterest = false;
    }
  }

  function toggleHeart(answerId: number) {
    const current = question.value;
    if (!current?.permissions.isAuthor || pendingHeartIds.has(answerId) || writesDisabled.value) {
      return Promise.resolve();
    }
    const answer = current.answers.find((item) => item.id === answerId);
    if (!answer) return Promise.resolve();
    const nextHearted = !answer.reactions.hearted;
    pendingHeartIds.add(answerId);
    return runAnswerReaction(
      current.id,
      answerId,
      () => setAnswerHeart(answerId, nextHearted),
      "ハートの更新に失敗しました。",
    ).finally(() => {
      pendingHeartIds.delete(answerId);
    });
  }

  async function updateStamp(answerId: number | null, stampId: string, action: "add" | "toggle") {
    const current = question.value;
    if (!current || writesDisabled.value) return;
    const id = current.id;
    const normalized = stampId.toLowerCase();
    const target = answerId === null ? "question:" + id : "answer:" + answerId;
    actionError.value = "";
    try {
      await enqueueReaction(target, async () => {
        // 先行するパレット操作やクリックの結果を反映してから付与・取消を判定する。
        const stamps =
          answerId === null
            ? current.stamps
            : current.answers.find((a) => a.id === answerId)?.reactions.stamps;
        if (!stamps) return;
        const add = action === "add" || !stamps.some((s) => s.stampId === normalized && s.stamped);
        if (answerId === null) {
          const updated = await setQuestionStamp(id, normalized, add);
          if (question.value?.id === id) question.value.stamps = updated.stamps;
        } else {
          const updated = await setAnswerStamp(answerId, normalized, add);
          const answer = question.value?.answers.find((a) => a.id === answerId);
          if (answer && question.value?.id === id) answer.reactions = updated;
        }
        if (add) rememberStamp(normalized);
      });
    } catch {
      if (questionId() === id) actionError.value = "スタンプの更新に失敗しました。";
    }
  }
  async function saveTags(tags: string[]) {
    const current = question.value;
    if (!current || writesDisabled.value) return;
    const saved = await replaceQuestionTags(current.id, tags);
    onSaved(saved);
  }

  return {
    question,
    isLoading,
    errorMessage,
    writesDisabled,
    reload,
    onSaved,
    close,
    closing,
    closeError,
    actionError,
    toggleInterest,
    toggleHeart,
    updateStamp,
    saveTags,
  };
}
