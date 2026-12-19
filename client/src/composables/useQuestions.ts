import { ref, watch, type Ref } from "vue";

import { ApiError, getQuestions, setQuestionInterest } from "@/lib/api";
import { DEFAULT_QUESTION_PAGE_SIZE } from "@/lib/question";
import type { QuestionFilters, QuestionSummary } from "@/types/question";

import { useRequestSignal } from "./useRequestSignal";

type InterestState = Pick<
  QuestionSummary,
  "interested" | "interestCount" | "interestedMembers" | "unreadCount"
>;

export function useQuestions(filters: Readonly<Ref<QuestionFilters>>) {
  const page = ref(1);
  const questions = ref<QuestionSummary[]>([]);
  const totalQuestions = ref(0);
  const isLoading = ref(false);
  const errorMessage = ref("");
  const showInterestError = ref(false);
  const reloadKey = ref(0);
  const pendingInterestQuestionIds = new Set<number>();
  // 一覧取得中に完了した「気になる」の更新を、取得結果より優先する。
  const interestOverrides = new Map<number, InterestState>();

  function reload() {
    reloadKey.value++;
  }

  watch(
    filters,
    () => {
      page.value = 1;
    },
    { flush: "sync" },
  );

  watch(
    [filters, page, reloadKey],
    async ([criteria, requestedPage]) => {
      const signal = useRequestSignal();

      interestOverrides.clear();
      isLoading.value = true;
      errorMessage.value = "";

      try {
        const { query, mode, ...otherFilters } = criteria;
        const search = mode === "vector" ? { vectorQuery: query } : { fullText: query };
        const result = await getQuestions(
          { ...otherFilters, ...search, page: requestedPage, pageSize: DEFAULT_QUESTION_PAGE_SIZE },
          signal,
        );
        if (signal.aborted) return;

        const lastPage = Math.max(1, Math.ceil(result.total / DEFAULT_QUESTION_PAGE_SIZE));
        if (requestedPage > lastPage) {
          page.value = lastPage;
          return;
        }

        questions.value = result.items.map((question) => {
          const update = interestOverrides.get(question.id);
          return update ? { ...question, ...update } : question;
        });
        totalQuestions.value = result.total;
      } catch (cause) {
        if (!signal.aborted) {
          errorMessage.value =
            criteria.mode === "vector" &&
            criteria.query &&
            cause instanceof ApiError &&
            cause.status === 503
              ? "現在、ベクトル検索を利用できません。字句検索に切り替えるか、時間をおいて再試行してください。"
              : cause instanceof Error
                ? cause.message
                : "質問の読み込みに失敗しました。";
        }
      } finally {
        if (!signal.aborted) isLoading.value = false;
      }
    },
    { immediate: true },
  );

  async function toggleInterest(questionId: number) {
    if (pendingInterestQuestionIds.has(questionId)) return;

    const question = questions.value.find((item) => item.id === questionId);
    if (!question) return;

    pendingInterestQuestionIds.add(questionId);
    try {
      const { interested, interestCount, interestedMembers, unreadCount } =
        await setQuestionInterest(questionId, !question.interested);
      const updated = { interested, interestCount, interestedMembers, unreadCount };
      if (isLoading.value) interestOverrides.set(questionId, updated);
      questions.value = questions.value.map((item) =>
        item.id === questionId ? { ...item, ...updated } : item,
      );

      // 気になる数で順位が変わる場合はページをまたぐ移動も反映する。
      if (filters.value.sort === "interest") reload();
    } catch {
      showInterestError.value = true;
    } finally {
      pendingInterestQuestionIds.delete(questionId);
    }
  }

  return {
    page,
    questions,
    totalQuestions,
    isLoading,
    errorMessage,
    showInterestError,
    reload,
    toggleInterest,
  };
}
