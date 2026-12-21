import { mdiAccount, mdiFlag, mdiMapMarker, mdiPalette, mdiSchool, mdiWrench } from "@mdi/js";

import type { Category, QuestionSort } from "@/types/question";

import { postTextLength } from "./post";

// 添付ファイルの URL（`{オリジン}/files/{UUID}`）。一覧の抜粋には出さない。
const FILE_URL_PATTERN =
  /https?:\/\/[^\s/]+\/files\/[\da-f]{8}-[\da-f]{4}-[\da-f]{4}-[\da-f]{4}-[\da-f]{12}/giu;

export function bodyPreview(body: string) {
  const text = body.replace(FILE_URL_PATTERN, "");
  const chars = Array.from(text.trim().replace(/\s+/gu, " "));
  return chars.slice(0, 30).join("") + (chars.length > 30 ? "..." : "");
}

export const DEFAULT_QUESTION_PAGE_SIZE = 20;
export const MAX_TAG_LENGTH = 32;
export const MAX_TAG_COUNT = 50;

export const QUESTION_SORTS = [
  { value: "updated", label: "最終更新順" },
  { value: "newest", label: "新着順" },
  { value: "interest", label: "気になる順" },
  { value: "answers", label: "回答数順" },
  { value: "relevance", label: "関連度順" },
] satisfies { value: QuestionSort; label: string }[];

const TAG_LINE_BREAK_PATTERN = /[\r\n\u0085\u2028\u2029]/;

/** MySQL の utf8mb4_0900_as_ci 相当の照合向けに全角半角・ひらがなカタカナ・大小文字を正規化する。 */
export function normalizeForSearch(text: string): string {
  return text
    .normalize("NFKC")
    .replace(/[\u30A1-\u30F6]/g, (char) => String.fromCharCode(char.charCodeAt(0) - 0x60))
    .toLowerCase();
}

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

export function tagChoices(
  suggestions: readonly string[],
  selected: readonly string[],
  query: string,
) {
  const items = suggestions.filter((tag) => !selected.includes(tag));
  if (!query || selected.includes(query) || items.includes(query)) return { items };
  return { items: [...items, query], creation: query };
}

export function moveTagSelection(key: string, shift: boolean, index: number, count: number) {
  if (count < 2 || !["Tab", "ArrowUp", "ArrowDown"].includes(key)) return;
  const step = key === "ArrowUp" || (key === "Tab" && shift) ? -1 : 1;
  return (index + step + count) % count;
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

export const CATEGORIES = [
  {
    slug: "creation",
    icon: mdiPalette,
    label: "創作・アイデア",
    color: "#fe9a00",
    textColor: "#ff7b00",
  },
  {
    slug: "programming",
    icon: mdiWrench,
    label: "プログラミング",
    color: "#00bc7d",
    textColor: "#00897e",
  },
  {
    slug: "study",
    icon: mdiSchool,
    label: "学業・研究",
    color: "#615fff",
    textColor: "#615fff",
  },
  {
    slug: "life",
    icon: mdiMapMarker,
    label: "趣味・生活",
    color: "#f6339a",
    textColor: "#f6339a",
  },
  {
    slug: "relationship",
    icon: mdiAccount,
    label: "交流・traP",
    color: "#00a6f4",
    textColor: "#0087c5",
  },
  {
    slug: "other",
    icon: mdiFlag,
    label: "その他",
    color: "#737373",
    textColor: "#737373",
  },
] satisfies readonly {
  slug: Category;
  icon: string;
  label: string;
  /** 淡い背景などに混ぜて使う、鮮やかな色 */
  color: string;
  /** 文字色として白背景で読めるよう、彩度を保ったまま暗くした色 */
  textColor: string;
}[];

export type CategoryInfo = (typeof CATEGORIES)[number];

export function categoryInfo(slug: Category): CategoryInfo {
  return CATEGORIES.find((item) => item.slug === slug)!;
}

export const QUESTION_CATEGORY_OPTIONS: readonly {
  value: Category | undefined;
  label: string;
}[] = CATEGORIES.map((item) => ({ value: item.slug, label: item.label }));

export function isCategory(value: unknown): value is Category {
  return CATEGORIES.some((category) => category.slug === value);
}

export function sameTags(a: readonly string[], b: readonly string[]) {
  return a.length === b.length && a.every((tag, i) => tag === b[i]);
}

export function updateTags(current: readonly string[], values: readonly string[]) {
  const next = new Set(values.map(normalizeTag).filter(Boolean));
  // 再入力したタグも含め、残すタグは元の順序を保つ。
  const retained = current.filter((tag) => next.delete(tag));
  return [...retained, ...next];
}

export const MAX_SEARCH_LENGTH = 500;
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
  { value: "all", label: "すべて" },
  { value: "unanswered", label: "未回答" },
  { value: "open", label: "受付中" },
  { value: "closed", label: "解決済み" },
] as const;
export type QuestionTab = (typeof QUESTION_TABS)[number]["value"];
/** URL に tab が無いときに選ぶタブ。既定値のときは URL から tab を省く。 */
export const DEFAULT_QUESTION_TAB: QuestionTab = "open";

export function parseQuestionTab(value: unknown): QuestionTab {
  return QUESTION_TABS.find((item) => item.value === value)?.value ?? DEFAULT_QUESTION_TAB;
}
