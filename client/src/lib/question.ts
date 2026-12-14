import type { Category, QuestionSort, QuestionSummary } from "../types/question";

export const DEFAULT_QUESTION_PAGE_SIZE = 20;

export const QUESTION_STATUS_LABELS = {
  open: "受付中",
  closed: "クローズ済み",
} satisfies Record<QuestionSummary["status"], string>;

export const QUESTION_SORTS = [
  { value: "newest", label: "新着順" },
  { value: "interest", label: "気になる順" },
] satisfies { value: QuestionSort; label: string }[];

export function normalizeTag(input: string) {
  return input.trim().replace(/^#+/, "").trim();
}

export const QUESTION_CATEGORIES = [
  "algorithm",
  "CTF",
  "Game",
  "graphics",
  "Kaggle",
  "sound",
  "SysAd",
  "traP",
  "univ",
  "others",
] as const satisfies readonly Category[];

export function isCategory(value: unknown): value is Category {
  return QUESTION_CATEGORIES.some((category) => category === value);
}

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
