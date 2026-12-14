export const DEFAULT_QUESTION_PAGE_SIZE = 20;

export const QUESTION_TABS = [
  { value: "timeline", label: "タイムライン" },
  { value: "unanswered", label: "未回答" },
  { value: "unresolved", label: "未解決" },
  { value: "assigned", label: "あなたへの質問" },
] as const;

export const QUESTION_LEVEL_FILTERS = [
  { value: "all", label: "レベル: すべて" },
  { value: "beginner", label: "レベル: 初級" },
  { value: "intermediate", label: "レベル: 中級" },
  { value: "advanced", label: "レベル: 上級" },
] as const;

export const QUESTION_STATUS_LABELS = {
  unanswered: "未回答",
  open: "受付中",
  solved: "解決済み",
  closed: "未解決終了",
} as const;

export type QuestionStatusFilter = keyof typeof QUESTION_STATUS_LABELS | "all";
export type QuestionStatus = Exclude<QuestionStatusFilter, "all" | "unanswered">;

export const QUESTION_STATUS_FILTERS = [
  { value: "all", label: "ステータス: すべて" },
  ...Object.entries(QUESTION_STATUS_LABELS).map(([value, label]) => ({
    value,
    label: `ステータス: ${label}`,
  })),
];

export const QUESTION_SORTS = [
  { value: "updated", label: "最終更新順" },
  { value: "newest", label: "新着順" },
  { value: "interest", label: "気になる順" },
  { value: "answers", label: "回答数順" },
] as const;

export const QUESTION_CATEGORIES = [
  "algorithm",
  "SysAd",
  "graphics",
  "sound",
  "CTF",
  "game",
  "kaggle",
  "Univ",
  "日常",
] as const;

export type QuestionCategory = (typeof QUESTION_CATEGORIES)[number];
export type QuestionCategoryFilter = QuestionCategory | "all";
export type QuestionTab = (typeof QUESTION_TABS)[number]["value"];
export type QuestionLevelFilter = (typeof QUESTION_LEVEL_FILTERS)[number]["value"];
export type QuestionSort = (typeof QUESTION_SORTS)[number]["value"];

export const QUESTION_CATEGORY_FILTERS: ReadonlyArray<{
  value: QuestionCategoryFilter;
  label: string;
}> = [
  { value: "all", label: "すべて" },
  ...QUESTION_CATEGORIES.map((category) => ({
    value: category,
    label: category,
  })),
];

export function sameTags(a: readonly string[], b: readonly string[]) {
  return a.length === b.length && a.every((tag, i) => tag === b[i]);
}

export function updateTags(current: readonly string[], values: readonly string[]) {
  const next = new Set(
    values.map((value) => value.trim().replace(/^#+/, "").trim()).filter(Boolean),
  );
  // VCombobox は既存のタグを再入力すると末尾に移すため、残すタグは元の順序を保つ。
  const retained = current.filter((tag) => next.delete(tag));
  return [...retained, ...next];
}

export function isQuestionTab(value: unknown): value is QuestionTab {
  return QUESTION_TABS.some((tab) => tab.value === value);
}

export function getDisplayStatus(
  question: { status: QuestionStatus } & (
    | { answerCount: number }
    | { answers: readonly unknown[] }
  ),
) {
  const count = "answers" in question ? question.answers.length : question.answerCount;
  return question.status === "open" && count === 0 ? "unanswered" : question.status;
}
