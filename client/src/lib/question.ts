import type { Category, QuestionSort, QuestionSummary } from "../types/question";
import { postTextLength } from "./post";

export const DEFAULT_QUESTION_PAGE_SIZE = 20;
export const MAX_TAG_LENGTH = 32;
export const MAX_TAG_COUNT = 50;

export const QUESTION_STATUS_LABELS = {
  open: "受付中",
  closed: "クローズ済み",
} satisfies Record<QuestionSummary["status"], string>;

export const QUESTION_SORTS = [
  { value: "updated", label: "更新順" },
  { value: "answers", label: "回答数順" },
  { value: "newest", label: "新着順" },
  { value: "interest", label: "気になる順" },
] satisfies { value: QuestionSort; label: string }[];

export function normalizeTag(input: string) {
  return input.trim().replace(/^#+/, "").trim();
}

export function isValidTag(value: unknown): value is string {
  return (
    typeof value === "string" &&
    value.length > 0 &&
    postTextLength(value) <= MAX_TAG_LENGTH &&
    value === normalizeTag(value) &&
    !/[\r\n\u0085\u2028\u2029]/.test(value)
  );
}

const CATEGORIES = {
  algorithm: "algorithm",
  CTF: "CTF",
  Game: "Game",
  graphics: "graphics",
  Kaggle: "Kaggle",
  sound: "sound",
  SysAd: "SysAd",
  traP: "traP",
  univ: "univ",
  others: "others",
} satisfies { [K in Category]: K };

export const QUESTION_CATEGORIES: readonly Category[] = Object.values(CATEGORIES);

export function isCategory(value: unknown): value is Category {
  return QUESTION_CATEGORIES.some((category) => category === value);
}

export function sameTags(a: readonly string[], b: readonly string[]) {
  return a.length === b.length && a.every((tag, i) => tag === b[i]);
}

export function updateTags(current: readonly string[], values: readonly string[]) {
  const next = new Set(values.map(normalizeTag).filter(Boolean));
  // VCombobox は既存のタグを再入力すると末尾に移すため、残すタグは元の順序を保つ。
  const retained = current.filter((tag) => next.delete(tag));
  return [...retained, ...next];
}

export const MAX_SEARCH_LENGTH = 120;
export const QUESTION_TABS = [
  { value: "timeline", label: "タイムライン" },
  { value: "unresolved", label: "未解決" },
] as const;
export type QuestionTab = (typeof QUESTION_TABS)[number]["value"];

export const QUESTION_STATUS_FILTERS = [
  { value: "all", label: "すべてのステータス" },
  { value: "open", label: QUESTION_STATUS_LABELS.open },
  { value: "closed", label: QUESTION_STATUS_LABELS.closed },
  { value: "unanswered", label: "未回答" },
  { value: "answered", label: "回答あり" },
] as const;
export type QuestionStatusFilter = (typeof QUESTION_STATUS_FILTERS)[number]["value"];
