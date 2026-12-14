import { HttpResponse, http } from "msw/http";

import type { components } from "../../gen/api-types";
import { apiBase } from "../../lib/api";
import { MAX_BODY_LENGTH, MAX_TITLE_LENGTH, validPostText } from "../../lib/post";
import { isCategory, sameTags } from "../../lib/question";
import type { QuestionChanges, QuestionDetail } from "../../types/question";
import {
  type MockQuestionRecord,
  mockAnswer,
  addMockQuestion,
  mockQuestions,
  viewer,
} from "../data/questions";
import { findQuestion, forbidden, invalid, missing, positiveInt } from "./common";

type Schemas = components["schemas"];
const questionPath = `${apiBase}/api/questions/:id`;

function questionData({ answers: _answers, ...question }: MockQuestionRecord): Schemas["Question"] {
  return question;
}

function permissions(record: MockQuestionRecord): Schemas["QuestionPermissions"] {
  const isAuthor = record.author.traqId === viewer.traqId;
  return { isAuthor, canClose: isAuthor && record.status === "open" };
}

function validTags(tags: unknown): tags is string[] {
  return (
    Array.isArray(tags) &&
    tags.length <= 50 &&
    new Set(tags).size === tags.length &&
    tags.every(
      (t) =>
        typeof t === "string" &&
        t.length > 0 &&
        [...t].length <= 32 &&
        t === t.trim() &&
        !t.startsWith("#") &&
        !/[\r\n\u0085\u2028\u2029]/.test(t),
    )
  );
}

function isValid(value: unknown, max: number): value is string {
  return typeof value === "string" && validPostText(value, max);
}

function isQuestionChanges(value: unknown): value is QuestionChanges {
  if (!value || typeof value !== "object") return false;
  const keys = Object.keys(value);
  return (
    keys.length > 0 &&
    keys.every((key) => ["title", "body", "category"].includes(key)) &&
    (!("title" in value) || isValid(value.title, MAX_TITLE_LENGTH)) &&
    (!("body" in value) || isValid(value.body, MAX_BODY_LENGTH)) &&
    (!("category" in value) || isCategory(value.category))
  );
}

async function readAnswer(request: Request) {
  const data: unknown = await request.json().catch(() => null);
  if (
    !data ||
    typeof data !== "object" ||
    Object.keys(data).length !== 1 ||
    !("body" in data) ||
    !isValid(data.body, MAX_BODY_LENGTH)
  )
    return;
  return data.body;
}

export const questionDetailHandlers = [
  http.post(`${apiBase}/api/questions`, async ({ request }) => {
    const data = (await request.json().catch(() => null)) as
      | Schemas["CreateQuestionRequest"]
      | null;
    if (
      !data ||
      Object.keys(data).some((k) => !["title", "body", "category", "tags"].includes(k)) ||
      !isValid(data.title, MAX_TITLE_LENGTH) ||
      !isValid(data.body, MAX_BODY_LENGTH) ||
      !isCategory(data.category) ||
      (data.tags !== undefined && !validTags(data.tags))
    )
      return invalid();
    return HttpResponse.json(questionData(addMockQuestion(data)), { status: 201 });
  }),
  http.put(`${questionPath}/tags`, async ({ request, params }) => {
    const record = findQuestion(params.id);
    if (record instanceof Response) return record;
    const data = (await request.json().catch(() => null)) as
      | Schemas["ReplaceQuestionTagsRequest"]
      | null;
    if (!data || Object.keys(data).length !== 1 || !validTags(data.tags)) return invalid();
    if (!sameTags(data.tags, record.tags)) {
      record.tags = data.tags;
      record.updatedAt = new Date().toISOString();
    }
    return HttpResponse.json(questionData(record));
  }),
  http.get(questionPath, ({ params }) => {
    const record = findQuestion(params.id);
    if (record instanceof Response) return record;
    return HttpResponse.json<QuestionDetail>({
      ...questionData(record),
      answers: record.answers.map((answer) => ({
        ...answer,
        permissions: {
          isAuthor: answer.author.traqId === viewer.traqId,
        },
      })),
      permissions: permissions(record),
    });
  }),

  http.patch(questionPath, async ({ params, request }) => {
    const changes: unknown = await request.json().catch(() => null);
    if (!isQuestionChanges(changes)) return invalid();
    const record = findQuestion(params.id);
    if (record instanceof Response) return record;
    if (!permissions(record).isAuthor) return forbidden();
    const { title = record.title, body = record.body, category = record.category } = changes;
    if (title !== record.title || body !== record.body)
      record.lastActivityAt = new Date().toISOString();
    if (title !== record.title || body !== record.body || category !== record.category) {
      Object.assign(record, { title, body, category, updatedAt: new Date().toISOString() });
    }
    return HttpResponse.json(questionData(record));
  }),

  http.post(`${questionPath}/close`, ({ params }) => {
    const record = findQuestion(params.id);
    if (record instanceof Response) return record;
    if (record.author.traqId !== viewer.traqId) return forbidden();
    if (record.status === "open") {
      record.status = "closed";
      record.updatedAt = new Date().toISOString();
    }
    return HttpResponse.json<Schemas["ClosedQuestion"]>({
      ...questionData(record),
      status: "closed",
      permissions: { isAuthor: true, canClose: false },
    });
  }),

  http.post(`${questionPath}/answers`, async ({ params, request }) => {
    const body = await readAnswer(request);
    if (!body) return invalid();
    const record = findQuestion(params.id);
    if (record instanceof Response) return record;
    const answer = mockAnswer(record.id, body);
    record.answers.push(answer);
    record.lastActivityAt = answer.createdAt;
    return HttpResponse.json(answer, { status: 201 });
  }),

  http.patch(`${apiBase}/api/answers/:id`, async ({ params, request }) => {
    const id = positiveInt(params.id);
    const body = await readAnswer(request);
    if (!id || !body) return invalid();
    const record = mockQuestions.find((q) => q.answers.some((a) => a.id === id));
    const answer = record?.answers.find((a) => a.id === id);
    if (!record || !answer) return missing();
    if (answer.author.traqId !== viewer.traqId) return forbidden();
    if (answer.body !== body) {
      answer.body = body;
      answer.updatedAt = new Date().toISOString();
      record.lastActivityAt = answer.updatedAt;
    }
    return HttpResponse.json(answer);
  }),
];
