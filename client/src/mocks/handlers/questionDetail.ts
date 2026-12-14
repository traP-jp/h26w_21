import { HttpResponse, http } from "msw/http";

import { apiBase } from "../../lib/api";
import { MAX_BODY_LENGTH, MAX_TITLE_LENGTH, validPostText } from "../../lib/post";
import { QUESTION_CATEGORIES, type QuestionCategory, sameTags } from "../../lib/question";
import type {
  AnswerDetail,
  NewQuestion,
  SavedAnswer,
  QuestionChanges,
  QuestionDetail,
  SavedQuestion,
} from "../../types/question";
import {
  addMockQuestion,
  type MockQuestionRecord,
  mockAnswer,
  mockQuestions,
  nextUpdateSequence,
  viewer,
} from "../data/questions";

const questionPath = `${apiBase}/api/questions/:id`;
const findQuestion = (id: unknown) => mockQuestions.find((item) => item.id === Number(id));
const missing = () => HttpResponse.json({ message: "投稿が見つかりません。" }, { status: 404 });
const forbidden = () => HttpResponse.json({ message: "操作権限がありません。" }, { status: 403 });
const invalid = () =>
  HttpResponse.json({ message: "入力内容を確認してください。" }, { status: 400 });

function questionData(record: MockQuestionRecord): SavedQuestion {
  const { id, title, author, body, createdAt, updatedAt, status, category } = record;
  return {
    id,
    title,
    author,
    body,
    createdAt,
    updatedAt,
    status,
    category,
    tags: record.tags,
  };
}

function answerData({ permissions: _permissions, ...data }: AnswerDetail): SavedAnswer {
  return data;
}

function markUpdated(record: MockQuestionRecord) {
  record.updateSequence = nextUpdateSequence();
}

function isValid(value: unknown, max: number): value is string {
  return typeof value === "string" && validPostText(value, max);
}

function isValidCategory(value: unknown): value is QuestionCategory {
  return typeof value === "string" && (QUESTION_CATEGORIES as readonly string[]).includes(value);
}

function isValidTags(value: unknown): value is string[] {
  return (
    Array.isArray(value) &&
    value.every((tag) => typeof tag === "string" && tag.trim()) &&
    new Set(value).size === value.length
  );
}

export const questionDetailHandlers = [
  http.post(`${apiBase}/api/questions`, async ({ request }) => {
    const data = (await request.json().catch(() => null)) as NewQuestion | null;
    if (!data) return invalid();
    const { title, body, category, tags = [] } = data;
    if (
      !isValid(title, MAX_TITLE_LENGTH) ||
      !isValid(body, MAX_BODY_LENGTH) ||
      !isValidCategory(category) ||
      !isValidTags(tags)
    ) {
      return invalid();
    }

    const question = addMockQuestion({ title, body, category, tags });
    return HttpResponse.json(questionData(question), { status: 201 });
  }),

  http.get(questionPath, ({ params }) => {
    const record = findQuestion(params.id);
    if (!record) return missing();
    const owner = record.author.traqId === viewer.traqId;
    const detail: QuestionDetail = {
      ...questionData(record),
      answers: record.answers,
      permissions: { canEdit: owner, canChangeStatus: owner },
    };
    return HttpResponse.json(detail);
  }),

  http.patch(questionPath, async ({ params, request }) => {
    const record = findQuestion(params.id);
    if (!record) return missing();
    if (record.author.traqId !== viewer.traqId) return forbidden();
    const data = (await request.json().catch(() => null)) as QuestionChanges | null;
    if (!data) return invalid();
    const { title, body, category, tags } = data;
    if (title === undefined && body === undefined && category === undefined && tags === undefined)
      return invalid();
    if (title !== undefined && !isValid(title, MAX_TITLE_LENGTH)) return invalid();
    if (body !== undefined && !isValid(body, MAX_BODY_LENGTH)) return invalid();
    if (category !== undefined && !isValidCategory(category)) return invalid();
    if (tags !== undefined && !isValidTags(tags)) return invalid();
    if (
      (title ?? record.title) !== record.title ||
      (body ?? record.body) !== record.body ||
      (category ?? record.category) !== record.category ||
      (tags !== undefined && !sameTags(tags, record.tags ?? []))
    ) {
      record.title = title ?? record.title;
      record.body = body ?? record.body;
      record.category = category ?? record.category;
      record.tags = tags ?? record.tags;
      record.updatedAt = new Date().toISOString();
      markUpdated(record);
    }
    return HttpResponse.json(questionData(record));
  }),

  http.patch(`${questionPath}/status`, async ({ params, request }) => {
    const record = findQuestion(params.id);
    if (!record) return missing();
    if (record.author.traqId !== viewer.traqId) return forbidden();
    const { status } = (await request.json()) as { status: string };
    if (status !== "open" && status !== "closed") return invalid();
    if (record.status !== status) {
      record.status = status;
      record.updatedAt = new Date().toISOString();
      markUpdated(record);
    }
    return HttpResponse.json(questionData(record));
  }),

  http.post(`${questionPath}/answers`, async ({ params, request }) => {
    const record = findQuestion(params.id);
    if (!record) return missing();
    const { body } = (await request.json()) as { body: string };
    if (!isValid(body, MAX_BODY_LENGTH)) return invalid();
    const answer = mockAnswer(record.id, body);
    record.answers.push(answer);
    markUpdated(record);
    return HttpResponse.json(answerData(answer), { status: 201 });
  }),

  http.patch(`${apiBase}/api/answers/:id`, async ({ params, request }) => {
    const answer = mockQuestions
      .flatMap((record) => record.answers)
      .find((item) => item.id === Number(params.id));
    if (!answer) return missing();
    if (!answer.permissions.canEdit) return forbidden();
    const { body } = (await request.json()) as { body: string };
    if (!isValid(body, MAX_BODY_LENGTH)) return invalid();
    if (body !== answer.body) {
      answer.body = body;
      answer.updatedAt = new Date().toISOString();
      markUpdated(findQuestion(answer.questionId)!);
    }
    return HttpResponse.json(answerData(answer));
  }),
];
