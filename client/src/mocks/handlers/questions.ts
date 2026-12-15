import { HttpResponse, http } from "msw/http";

import { apiBase } from "../../lib/api";
import { validPostText } from "../../lib/post";
import {
  DEFAULT_QUESTION_PAGE_SIZE,
  isCategory,
  isValidTag,
  MAX_TAG_LENGTH,
} from "../../lib/question";
import type { QuestionSummary, QuestionsQuery } from "../../types/question";
import { type MockQuestionRecord, mockQuestions } from "../data/questions";
import { type Schemas, findQuestion, invalid, positiveInt } from "./common";

const DEFAULT_SUGGESTION_LIMIT = 10;
const MAX_SUGGESTION_LIMIT = 50;
const MAX_SUGGESTION_QUERY_LENGTH = MAX_TAG_LENGTH;

function compareCodePoints(a: string, b: string) {
  const aPoints = Array.from(a, (char) => char.codePointAt(0) ?? 0);
  const bPoints = Array.from(b, (char) => char.codePointAt(0) ?? 0);
  const length = Math.min(aPoints.length, bPoints.length);
  for (let i = 0; i < length; i++) {
    if (aPoints[i] !== bPoints[i]) return aPoints[i] - bPoints[i];
  }
  return aPoints.length - bPoints.length;
}

function parseSuggestionQuery(params: URLSearchParams) {
  for (const key of params.keys()) {
    if ((key !== "query" && key !== "limit") || params.getAll(key).length > 1) return;
  }

  const rawQuery = params.get("query");
  if (rawQuery !== null && !validPostText(rawQuery, MAX_SUGGESTION_QUERY_LENGTH)) return;

  const rawLimit = params.get("limit");
  const limit = rawLimit !== null ? positiveInt(rawLimit, MAX_SUGGESTION_LIMIT) : undefined;
  if (rawLimit !== null && !limit) return;

  return {
    query: rawQuery !== null ? rawQuery.trim().toLowerCase() : undefined,
    limit: limit ?? (rawQuery !== null ? DEFAULT_SUGGESTION_LIMIT : undefined),
  };
}

function toQuestionSummary({
  body: _body,
  answers: _answers,
  ...summary
}: MockQuestionRecord): QuestionSummary {
  return summary;
}

function updateQuestionInterest(rawId: unknown, interested: boolean) {
  const question = findQuestion(rawId);
  if (question instanceof Response) return question;

  if (question.interested !== interested) {
    question.interested = interested;
    question.interestCount += interested ? 1 : -1;
  }
  return HttpResponse.json<Schemas["QuestionInterest"]>({
    id: question.id,
    interested,
    interestCount: question.interestCount,
  });
}

function parseQuery(params: URLSearchParams) {
  const category = params.get("category") ?? "all";
  const tag = params.get("tag");
  const sort = params.get("sort") ?? "newest";
  const page = positiveInt(params.get("page") ?? "1");
  const pageSize = positiveInt(params.get("pageSize") ?? String(DEFAULT_QUESTION_PAGE_SIZE), 100);
  if (!page || !pageSize || (sort !== "newest" && sort !== "interest")) return;
  if (category !== "all" && !isCategory(category)) return;
  if (tag !== null && !isValidTag(tag)) return;

  const query = {
    category,
    tag: tag ?? undefined,
    sort,
    page,
    pageSize,
  } satisfies QuestionsQuery;
  for (const key of params.keys()) {
    if (!Object.hasOwn(query, key) || params.getAll(key).length > 1) return;
  }
  return query;
}

export const questionHandlers = [
  http.get(`${apiBase}/api/tags`, ({ request }) => {
    const query = parseSuggestionQuery(new URL(request.url).searchParams);
    if (!query) return invalid();

    const uniqueTags = [...new Set(mockQuestions.flatMap((q) => q.tags))];
    const needle = query.query;
    const matched =
      needle !== undefined
        ? uniqueTags.filter((tag) => tag.toLowerCase().includes(needle))
        : uniqueTags;
    matched.sort(compareCodePoints);

    return HttpResponse.json<Schemas["TagList"]>({
      items: query.limit !== undefined ? matched.slice(0, query.limit) : matched,
    });
  }),
  http.get(`${apiBase}/api/questions`, ({ request }) => {
    const query = parseQuery(new URL(request.url).searchParams);
    if (!query) return invalid();
    const { category, tag, sort, page, pageSize } = query;
    const filtered = mockQuestions.filter(
      (q) => (category === "all" || q.category === category) && (!tag || q.tags.includes(tag)),
    );
    filtered.sort((a, b) => {
      if (sort === "interest" && a.interestCount !== b.interestCount)
        return b.interestCount - a.interestCount;
      return Date.parse(b.createdAt) - Date.parse(a.createdAt) || b.id - a.id;
    });

    return HttpResponse.json<Schemas["QuestionPage"]>({
      items: filtered.slice((page - 1) * pageSize, page * pageSize).map(toQuestionSummary),
      total: filtered.length,
      page,
      pageSize,
      unansweredCount: mockQuestions.filter((q) => q.status === "open" && q.answerCount === 0)
        .length,
    });
  }),

  http.post(`${apiBase}/api/questions/:id/interest`, ({ params }) =>
    updateQuestionInterest(params.id, true),
  ),
  http.delete(`${apiBase}/api/questions/:id/interest`, ({ params }) =>
    updateQuestionInterest(params.id, false),
  ),
];
