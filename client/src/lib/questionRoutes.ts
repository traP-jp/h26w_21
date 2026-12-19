import type { LocationQuery } from "vue-router";

import type { Category, QuestionSort, SearchMode } from "@/types/question";

import { validPostText } from "./post";
import {
  QUESTION_SORTS,
  isCategory,
  isValidAuthor,
  isValidTag,
  MAX_SEARCH_LENGTH,
  normalizeAuthor,
  normalizeTag,
} from "./question";

export type QuestionSearchQuery = {
  mode: SearchMode;
  sort: QuestionSort;
  query?: string;
  category?: Category;
  tag?: string;
  author?: string;
};

export function parseQuestionSearchQuery(query: LocationQuery): QuestionSearchQuery {
  const category = isCategory(query.category) ? query.category : undefined;

  let tag: string | undefined;
  if (typeof query.tag === "string") {
    const normalized = normalizeTag(query.tag);
    if (isValidTag(normalized)) tag = normalized;
  }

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
    tag,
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

export function questionTagLocation(tag: string, query: LocationQuery = {}) {
  return { name: "home", query: { ...query, tag: tag || undefined } };
}

export function questionAuthorLocation(author?: string, query: LocationQuery = {}) {
  return { name: "home", query: { ...query, author: author || undefined } };
}
