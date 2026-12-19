import { ref, watch, type Ref } from "vue";

import { ApiError, getQuestions, setQuestionInterest } from "@/lib/api";
import { DEFAULT_QUESTION_PAGE_SIZE } from "@/lib/question";
import type { QuestionFilters, QuestionSummary } from "@/types/question";

import { refreshInterestUnread } from "./useInterestUnread";
import { useRequestSignal } from "./useRequestSignal";

type InterestState = Pick<
  QuestionSummary,
  "interested" | "interestCount" | "interestedMembers" | "unreadCount"
>;

type QuestionPage = { items: QuestionSummary[]; total: number };

type QuestionPageOptions<T> = {
  /** 取得に失敗したときの文言。undefined なら例外のメッセージを使う。 */
  errorMessage?: (cause: unknown, source: T) => string | undefined;
  /** 「気になる」を切り替えたあと、並び順が変わるので取り直すかどうか。 */
  reloadAfterInterest?: (source: T) => boolean;
};

export function useQuestions(filters: Readonly<Ref<QuestionFilters>>) {
  return useQuestionPages(
    filters,
    ({ query, mode, ...otherFilters }, page, signal) => {
      const search = mode === "vector" ? { vectorQuery: query } : { fullText: query };
      return getQuestions(
        { ...otherFilters, ...search, page, pageSize: DEFAULT_QUESTION_PAGE_SIZE },
        signal,
      );
    },
    {
      errorMessage: (cause, { mode, query }) =>
        mode === "vector" && query && cause instanceof ApiError && cause.status === 503
          ? "現在、ベクトル検索を利用できません。字句検索に切り替えるか、時間をおいて再試行してください。"
          : undefined,
      reloadAfterInterest: ({ sort }) => sort === "interest",
    },
  );
}

/** source が変わるたびに 1 ページ目から質問を取り直し、ページ送りと「気になる」の切り替えを扱う。 */
export function useQuestionPages<T>(
  source: Readonly<Ref<T>>,
  fetchPage: (source: T, page: number, signal: AbortSignal) => Promise<QuestionPage>,
  options: QuestionPageOptions<T> = {},
) {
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
    source,
    () => {
      page.value = 1;
    },
    { flush: "sync" },
  );

  watch(
    [source, page, reloadKey],
    async ([criteria, requestedPage]) => {
      const signal = useRequestSignal();

      interestOverrides.clear();
      isLoading.value = true;
      errorMessage.value = "";

      try {
        const result = await fetchPage(criteria, requestedPage, signal);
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
            options.errorMessage?.(cause, criteria) ??
            (cause instanceof Error ? cause.message : "質問の読み込みに失敗しました。");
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

      void refreshInterestUnread();
      // 順位が変わる場合はページをまたぐ移動も反映する。
      if (options.reloadAfterInterest?.(source.value)) reload();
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
