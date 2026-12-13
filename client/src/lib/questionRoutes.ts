import type { LocationQuery } from "vue-router";

import type { QuestionCategoryFilter, QuestionTab } from "./question";

export function questionTabLocation(tab: QuestionTab, query: LocationQuery = {}) {
  return { name: "home", query: { ...query, tab: tab === "timeline" ? undefined : tab } };
}

export function questionCategoryLocation(
  category: QuestionCategoryFilter,
  query: LocationQuery = {},
) {
  return { name: "home", query: { ...query, category: category === "all" ? undefined : category } };
}

export function questionSearchLocation(keyword: string, query: LocationQuery = {}) {
  return { name: "home", query: { ...query, keyword: keyword.trim() || undefined } };
}
