import type { LocationQuery } from "vue-router";

import type { Category } from "../types/question";

export function questionCategoryLocation(category?: Category, query: LocationQuery = {}) {
  return { name: "home", query: { ...query, category } };
}

export function questionTagLocation(tag: string, query: LocationQuery = {}) {
  return { name: "home", query: { ...query, tag: tag || undefined } };
}
