import { HttpResponse, http } from "msw/http";

import { apiBase } from "@/lib/api";
import { validPostText } from "@/lib/post";
import {
  DEFAULT_QUESTION_PAGE_SIZE,
  isCategory,
  isValidTag,
  MAX_TAG_COUNT,
  MAX_TAG_LENGTH,
  normalizeForSearch,
  MAX_SEARCH_LENGTH,
  QUESTION_SORTS,
} from "@/lib/question";
import {
  type MockQuestionRecord,
  markAnswersRead,
  mockQuestions,
  questionReactions,
  viewer,
} from "@/mocks/data/questions";
import type { QuestionSummary, QuestionsQuery } from "@/types/question";

import {
  type Schemas,
  findQuestion,
  invalid,
  parseRawSearchParams,
  positiveInt,
  trimUnicodeWhitespace,
} from "./common";

const DEFAULT_SUGGESTION_LIMIT = 10;
const MAX_SUGGESTION_LIMIT = 50;
const MAX_SUGGESTION_QUERY_LENGTH = MAX_TAG_LENGTH;
const TRAQ_ID_PATTERN = /^[A-Za-z0-9_-]{1,32}$/;

function compareCodePoints(a: string, b: string) {
  const aPoints = Array.from(a, (char) => char.codePointAt(0) ?? 0);
  const bPoints = Array.from(b, (char) => char.codePointAt(0) ?? 0);
  const length = Math.min(aPoints.length, bPoints.length);
  for (let i = 0; i < length; i++) {
    if (aPoints[i] !== bPoints[i]) return aPoints[i] - bPoints[i];
  }
  return aPoints.length - bPoints.length;
}

function parseSuggestionQuery(params: URLSearchParams, requireQuery = false) {
  for (const key of params.keys()) {
    if ((key !== "query" && key !== "limit") || params.getAll(key).length > 1) return;
  }

  const rawQuery = params.get("query");
  if (requireQuery && rawQuery === null) return;
  if (rawQuery !== null && !validPostText(rawQuery, MAX_SUGGESTION_QUERY_LENGTH)) return;

  const rawLimit = params.get("limit");
  const limit = rawLimit !== null ? positiveInt(rawLimit, MAX_SUGGESTION_LIMIT) : undefined;
  if (rawLimit !== null && !limit) return;

  return {
    query: rawQuery !== null ? normalizeForSearch(trimUnicodeWhitespace(rawQuery)) : undefined,
    limit: limit ?? (rawQuery !== null ? DEFAULT_SUGGESTION_LIMIT : undefined),
  };
}

function toQuestionSummary({ answers: _answers, ...summary }: MockQuestionRecord): QuestionSummary {
  return summary;
}

function updateQuestionInterest(rawId: unknown, interested: boolean) {
  const question = findQuestion(rawId);
  if (question instanceof Response) return question;

  if (question.interested !== interested) {
    question.interested = interested;
    question.interestCount += interested ? 1 : -1;
    question.interestedMembers = interested
      ? [...question.interestedMembers, viewer]
      : question.interestedMembers.filter((member) => member.traqId !== viewer.traqId);
    // 新しく付けた時点までの回答は既読として扱う。
    if (interested) markAnswersRead(question);
  }
  return HttpResponse.json<Schemas["QuestionReactions"]>(questionReactions(question));
}

function bigrams(text: string): Set<string> {
  const grams = new Set<string>();
  for (const token of normalizeForSearch(text).split(/\p{White_Space}+/u)) {
    const chars = Array.from(token);
    if (chars.length === 1) {
      grams.add(chars[0]!);
    } else {
      for (let i = 0; i < chars.length - 1; i++) {
        grams.add(chars[i]! + chars[i + 1]!);
      }
    }
  }
  return grams;
}

function vectorScore(queryText: string, question: MockQuestionRecord): number {
  const normalizedQuery = normalizeForSearch(trimUnicodeWhitespace(queryText));
  const queryGrams = bigrams(normalizedQuery);
  if (queryGrams.size === 0) return 0;

  const docs = [`${question.title}\n${question.body}`, ...question.answers.map((a) => a.body)];
  let best = 0;
  for (const doc of docs) {
    const normalizedDoc = normalizeForSearch(doc);
    if (normalizedDoc.includes(normalizedQuery)) {
      best = Math.max(best, 1);
      continue;
    }
    const docGrams = bigrams(normalizedDoc);
    let overlap = 0;
    for (const gram of queryGrams) {
      if (docGrams.has(gram)) overlap++;
    }
    if (overlap > 0) {
      best = Math.max(best, overlap / queryGrams.size);
    }
  }
  return best;
}

// 全文検索の関連度。バックエンドと同じく、一致した語の種類数、次にタイトル・本文・回答ごとの重ならない出現回数の合計で比べる。
function fullTextScore(terms: string[], texts: string[]) {
  let matchedTerms = 0;
  let occurrences = 0;
  for (const term of terms) {
    const count = texts.reduce((sum, text) => sum + text.split(term).length - 1, 0);
    if (count > 0) matchedTerms++;
    occurrences += count;
  }
  return { matchedTerms, occurrences };
}

function parseQuery(params: URLSearchParams) {
  const author = params.get("author") ?? undefined;
  const category = params.get("category") ?? "all";
  const tags = params.getAll("tag");
  const fullText = params.get("fullText") ?? undefined;
  const vectorQuery = params.get("vectorQuery") ?? undefined;
  const status = params.get("status") ?? undefined;
  const unanswered = params.get("unanswered");
  if (fullText !== undefined && vectorQuery !== undefined) return;
  if (author !== undefined && !TRAQ_ID_PATTERN.test(author)) return;
  if (fullText !== undefined && !validPostText(fullText, MAX_SEARCH_LENGTH)) return;
  if (vectorQuery !== undefined && !validPostText(vectorQuery, MAX_SEARCH_LENGTH)) return;
  const searching = fullText !== undefined || vectorQuery !== undefined;
  const rawSort = params.get("sort") ?? (searching ? "relevance" : "newest");
  if (rawSort === "relevance" && !searching) return;
  const sort = QUESTION_SORTS.find((item) => item.value === rawSort)?.value;
  if (status !== undefined && status !== "open" && status !== "closed") return;
  if (unanswered !== null && unanswered !== "true" && unanswered !== "false") return;
  const page = positiveInt(params.get("page") ?? "1");
  const pageSize = positiveInt(params.get("pageSize") ?? String(DEFAULT_QUESTION_PAGE_SIZE), 100);
  if (!page || !pageSize || !sort) return;
  if (category !== "all" && !isCategory(category)) return;
  if (tags.length > MAX_TAG_COUNT || !tags.every(isValidTag)) return;

  const query = {
    author,
    category,
    fullText,
    vectorQuery,
    status,
    unanswered: unanswered === null ? undefined : unanswered === "true",
    tag: tags.length > 0 ? [...new Set(tags)] : undefined,
    sort,
    page,
    pageSize,
  } satisfies QuestionsQuery;
  for (const key of params.keys()) {
    if (!Object.hasOwn(query, key)) return;
    if (key !== "tag" && params.getAll(key).length > 1) return;
  }
  return query;
}

export const questionHandlers = [
  http.get(`${apiBase}/api/tags`, ({ request }) => {
    const params = parseRawSearchParams(request.url);
    if (!params) return invalid();
    const query = parseSuggestionQuery(params);
    if (!query) return invalid();

    const uniqueTags = [...new Set(mockQuestions.flatMap((q) => q.tags))];
    const needle = query.query;
    const matched =
      needle !== undefined
        ? uniqueTags.filter((tag) => normalizeForSearch(tag).includes(needle))
        : uniqueTags;
    matched.sort(compareCodePoints);

    return HttpResponse.json<Schemas["TagList"]>({
      items: query.limit !== undefined ? matched.slice(0, query.limit) : matched,
    });
  }),
  http.get(`${apiBase}/api/authors`, ({ request }) => {
    const params = parseRawSearchParams(request.url);
    if (!params) return invalid();
    const query = parseSuggestionQuery(params, true);
    if (!query || query.query === undefined) return invalid();

    const byId = new Map<string, Schemas["MemberProfile"]>();
    for (const q of mockQuestions) {
      if (!byId.has(q.author.traqId)) byId.set(q.author.traqId, q.author);
    }
    const needle = query.query;
    const matched = [...byId.values()]
      .filter(
        (author) =>
          normalizeForSearch(author.traqId).includes(needle) ||
          normalizeForSearch(author.displayName).includes(needle),
      )
      .sort((a, b) => compareCodePoints(a.traqId, b.traqId));

    return HttpResponse.json<Schemas["AuthorList"]>({
      items: query.limit !== undefined ? matched.slice(0, query.limit) : matched,
    });
  }),
  http.get(`${apiBase}/api/questions`, ({ request }) => {
    const params = parseRawSearchParams(request.url);
    if (!params) return invalid();
    const query = parseQuery(params);
    if (!query) return invalid();
    const { author, category, tag, sort, page, pageSize } = query;
    const terms = query.fullText
      ? trimUnicodeWhitespace(query.fullText)
          .split(/\p{White_Space}+/u)
          .filter(Boolean)
          .map(normalizeForSearch)
      : undefined;
    const uniqueTerms = terms && [...new Set(terms)];
    const vectorScores = new Map<number, number>();
    const fullTextScores = new Map<number, ReturnType<typeof fullTextScore>>();
    const filtered = mockQuestions.filter((q) => {
      if (author && q.author.traqId !== author) return false;
      if (category !== "all" && q.category !== category) return false;
      if (tag && !tag.every((t) => q.tags.includes(t))) return false;
      if (query.status && q.status !== query.status) return false;
      if (query.unanswered !== undefined && query.unanswered !== (q.answerCount === 0))
        return false;
      if (query.vectorQuery) {
        const score = vectorScore(query.vectorQuery, q);
        if (score <= 0) return false;
        vectorScores.set(q.id, score);
        return true;
      }
      if (!uniqueTerms) return true;
      const texts = [q.title, q.body, ...q.answers.map((answer) => answer.body)].map(
        normalizeForSearch,
      );
      // バックエンドと同じく、いずれかの語を含めば一致とする（OR 検索）。
      const score = fullTextScore(uniqueTerms, texts);
      if (score.matchedTerms === 0) return false;
      fullTextScores.set(q.id, score);
      return true;
    });
    filtered.sort((a, b) => {
      if (sort === "relevance") {
        const diff = (vectorScores.get(b.id) ?? 0) - (vectorScores.get(a.id) ?? 0);
        if (diff) return diff;
        const scoreA = fullTextScores.get(a.id);
        const scoreB = fullTextScores.get(b.id);
        if (scoreA && scoreB) {
          const diff =
            scoreB.matchedTerms - scoreA.matchedTerms || scoreB.occurrences - scoreA.occurrences;
          if (diff) return diff;
        }
      }
      if (sort === "updated" && a.lastActivityAt !== b.lastActivityAt) {
        const diff = Date.parse(b.lastActivityAt) - Date.parse(a.lastActivityAt);
        if (diff) return diff;
      }
      if (sort === "answers" && a.answerCount !== b.answerCount)
        return b.answerCount - a.answerCount;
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

  http.get(`${apiBase}/api/me/interests`, ({ request }) => {
    const params = parseRawSearchParams(request.url);
    if (!params) return invalid();
    for (const key of params.keys()) {
      if ((key !== "page" && key !== "pageSize") || params.getAll(key).length > 1) return invalid();
    }
    const page = positiveInt(params.get("page") ?? "1");
    const pageSize = positiveInt(params.get("pageSize") ?? String(DEFAULT_QUESTION_PAGE_SIZE), 100);
    if (!page || !pageSize) return invalid();

    // 未読がある質問を先に、それぞれの中では最終活動の新しい順に並べる。
    const interests = mockQuestions
      .filter((q) => q.interested)
      .sort(
        (a, b) =>
          Number(b.unreadCount > 0) - Number(a.unreadCount > 0) ||
          Date.parse(b.lastActivityAt) - Date.parse(a.lastActivityAt) ||
          Date.parse(b.createdAt) - Date.parse(a.createdAt) ||
          b.id - a.id,
      );
    return HttpResponse.json<Schemas["InterestedQuestionPage"]>({
      items: interests.slice((page - 1) * pageSize, page * pageSize).map(toQuestionSummary),
      page,
      pageSize,
      total: interests.length,
      totalUnreadCount: interests.reduce((sum, q) => sum + q.unreadCount, 0),
    });
  }),

  http.post(`${apiBase}/api/questions/:id/read`, ({ params }) => {
    const question = findQuestion(params.id);
    if (question instanceof Response) return question;
    if (question.interested) markAnswersRead(question);
    return HttpResponse.json<Schemas["QuestionReactions"]>(questionReactions(question));
  }),
];
