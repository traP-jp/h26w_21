import type { LocationQuery } from "vue-router";

import type { Category } from "@/types/question";

import { validPostText } from "./post";
import {
  isCategory,
  isValidAuthor,
  isValidTag,
  MAX_SEARCH_LENGTH,
  normalizeAuthor,
  normalizeTag,
} from "./question";

export type QuestionSearchQuery = {
  fullText?: string;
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

  let fullText: string | undefined;
  if (typeof query.fullText === "string") {
    const trimmed = query.fullText.trim();
    if (validPostText(trimmed, MAX_SEARCH_LENGTH)) fullText = trimmed;
  }

  return { fullText, category, tag, author };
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
