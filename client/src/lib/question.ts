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

const TAG_LINE_BREAK_PATTERN = /[\r\n\u0085\u2028\u2029]/;

export function normalizeTag(input: string) {
  return input.replace(/^[#\s\u0085]+/, "").replace(/[\s\u0085]+$/, "");
}

export function isValidTag(value: unknown): value is string {
  return (
    typeof value === "string" &&
    value.length > 0 &&
    postTextLength(value) <= MAX_TAG_LENGTH &&
    value === normalizeTag(value) &&
    !TAG_LINE_BREAK_PATTERN.test(value)
  );
}

export function tagValidationError(tag: string) {
  if (isValidTag(tag)) return "";
  if (!tag) return "タグを入力してください。";
  if (postTextLength(tag) > MAX_TAG_LENGTH) {
    return `タグは${MAX_TAG_LENGTH}文字以内で入力してください。`;
  }
  if (TAG_LINE_BREAK_PATTERN.test(tag)) {
    return "タグに改行は使えません。";
  }
  return "タグの形式が不正です。";
}

export function questionTagsError(tags: readonly string[]) {
  if (tags.length > MAX_TAG_COUNT) {
    return `タグは${MAX_TAG_COUNT}個以内で指定してください。`;
  }
  if (new Set(tags).size !== tags.length) {
    return "同じタグは重複して指定できません。";
  }
  for (const tag of tags) {
    const error = tagValidationError(tag);
    if (error) return error;
  }
  return "";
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

export const QUESTION_CATEGORY_OPTIONS: readonly {
  value: Category | undefined;
  label: string;
}[] = [
  { value: undefined, label: "すべて" },
  ...QUESTION_CATEGORIES.map((value) => ({ value, label: value })),
];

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
export const TRAQ_ID_PATTERN = /^[A-Za-z0-9_-]{1,32}$/;

export function normalizeAuthor(input: string) {
  return input.trim().replace(/^@+/, "");
}

export function isValidAuthor(value: unknown): value is string {
  return typeof value === "string" && TRAQ_ID_PATTERN.test(value);
}

export function authorValidationError(author: string) {
  if (!author) return "";
  return isValidAuthor(author)
    ? ""
    : "traQ ID は半角英数字・ハイフン・アンダースコアの1〜32文字で入力してください。";
}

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
