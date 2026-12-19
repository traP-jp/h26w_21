import type { LocationQuery } from "vue-router";

import type { Category, QuestionSort, SearchMode } from "@/types/question";

import { validPostText } from "./post";
import {
  QUESTION_SORTS,
  isCategory,
  isValidAuthor,
  isValidTag,
  MAX_SEARCH_LENGTH,
  MAX_TAG_COUNT,
  normalizeAuthor,
  normalizeTag,
} from "./question";

export type QuestionSearchQuery = {
  mode: SearchMode;
  sort: QuestionSort;
  query?: string;
  category?: Category;
  /** すべてを持つ質問に絞り込むタグ（AND）。 */
  tags: string[];
  author?: string;
};

export function parseQuestionSearchQuery(query: LocationQuery): QuestionSearchQuery {
  const category = isCategory(query.category) ? query.category : undefined;

  const rawTags = Array.isArray(query.tag) ? query.tag : [query.tag];
  const tags = [
    ...new Set(
      rawTags
        .filter((value) => typeof value === "string")
        .map(normalizeTag)
        .filter(isValidTag),
    ),
  ].slice(0, MAX_TAG_COUNT);

  let author: string | undefined;
  if (typeof query.author === "string") {
    const normalized = normalizeAuthor(query.author);
    if (isValidAuthor(normalized)) author = normalized;
  }

  const text = searchText(query.query);
  const mode = query.mode === "vector" ? "vector" : "lexical";
  const sort = QUESTION_SORTS.find((item) => item.value === query.sort)?.value ?? defaultSort(text);
  return {
    mode,
    query: text,
    sort: sort === "relevance" && !text ? "updated" : sort,
    category,
    tags,
    author,
  };
}

// バックエンドと同じく、検索語があるときは関連度順を既定にする。関連度順は検索語がないと選べない。
function defaultSort(text: string | undefined): QuestionSort {
  return text ? "relevance" : "updated";
}

function searchText(value: LocationQuery[string]) {
  const text = typeof value === "string" ? value.trim() : "";
  return validPostText(text, MAX_SEARCH_LENGTH) ? text : undefined;
}

export function updateQuestionSearch(
  current: LocationQuery,
  changes: Partial<Pick<QuestionSearchQuery, "query" | "mode" | "sort">>,
) {
  const { query, mode, sort } = parseQuestionSearchQuery({ ...current, ...changes });
  const { query: _query, mode: _mode, sort: _sort, ...params } = current;
  return { query, mode, sort: sort === defaultSort(query) ? undefined : sort, ...params };
}

// 旧URLは画面に入るときだけ変換する。
export function migrateQuestionSearch(params: LocationQuery) {
  const { fullText, vectorQuery, ...rest } = params;
  if (fullText === undefined && vectorQuery === undefined) return;
  if (rest.query !== undefined) return rest;
  const lexical = searchText(fullText);
  const vector = searchText(vectorQuery);
  if (lexical) return updateQuestionSearch(rest, { query: lexical, mode: "lexical" });
  if (vector) return updateQuestionSearch(rest, { query: vector, mode: "vector" });
  return rest;
}

export function questionCategoryLocation(category?: Category, query: LocationQuery = {}) {
  return { name: "home", query: { ...query, category } };
}

/** URL のタグを tags に入れ替える。空なら tag を消す。 */
export function withQuestionTags(query: LocationQuery, tags: readonly string[]) {
  return { ...query, tag: tags.length > 0 ? [...tags] : undefined };
}

export function questionTagLocation(tag: string, query: LocationQuery = {}) {
  return { name: "home", query: { ...query, tag: tag || undefined } };
}

export function questionAuthorLocation(author?: string, query: LocationQuery = {}) {
  return { name: "home", query: { ...query, author: author || undefined } };
}
