import { HttpResponse, http } from "msw/http";

import { apiBase } from "@/lib/api";
import {
  MAX_BIO_LENGTH,
  MAX_BODY_LENGTH,
  MAX_DISPLAY_NAME_LENGTH,
  MAX_TITLE_LENGTH,
  postTextLength,
  validPostText,
} from "@/lib/post";
import { isCategory, isValidTag, MAX_TAG_COUNT, sameTags } from "@/lib/question";
import {
  type MockQuestionRecord,
  mockAnswer,
  addMockQuestion,
  mockQuestions,
  questionReactions,
  viewer,
} from "@/mocks/data/questions";
import { stampData } from "@/mocks/data/stamps";
import type { QuestionChanges, QuestionDetail } from "@/types/question";

import {
  type Schemas,
  findQuestion,
  forbidden,
  invalid,
  isRecord,
  missing,
  positiveInt,
  readJsonBody,
} from "./common";

const questionPath = `${apiBase}/api/questions/:id`;
const UUID_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

function findAnswerRecord(rawId: unknown) {
  const id = positiveInt(rawId);
  if (!id) return invalid();
  for (const question of mockQuestions) {
    const answer = question.answers.find((item) => item.id === id);
    if (answer) return { question, answer };
  }
  return missing();
}

function updateAnswerHeart(rawId: unknown, hearted: boolean) {
  const found = findAnswerRecord(rawId);
  if (found instanceof Response) return found;
  if (found.question.author.traqId !== viewer.traqId) return forbidden();
  found.answer.reactions.hearted = hearted;
  return HttpResponse.json<Schemas["AnswerReactions"]>(found.answer.reactions);
}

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
    tags.length <= MAX_TAG_COUNT &&
    new Set(tags).size === tags.length &&
    tags.every(isValidTag)
  );
}

// 閲覧者の自己紹介。投稿の author に混ざらないよう、viewer とは別に持つ。
let viewerBio = "";

function isValid(value: unknown, max: number): value is string {
  return typeof value === "string" && validPostText(value, max);
}

function isQuestionChanges(value: unknown): value is QuestionChanges {
  if (!isRecord(value)) return false;
  const keys = Object.keys(value);
  return (
    keys.length > 0 &&
    keys.every((key) => ["title", "body", "category"].includes(key)) &&
    (!("title" in value) || isValid(value.title, MAX_TITLE_LENGTH)) &&
    (!("body" in value) || isValid(value.body, MAX_BODY_LENGTH)) &&
    (!("category" in value) || isCategory(value.category))
  );
}

async function readAnswer(request: Request): Promise<string | Response | undefined> {
  const data = await readJsonBody(request);
  if (data instanceof Response) return data;
  if (
    !isRecord(data) ||
    Object.keys(data).length !== 1 ||
    !("body" in data) ||
    !isValid(data.body, MAX_BODY_LENGTH)
  )
    return;
  return data.body;
}

function updateStamp(kind: "questions" | "answers", id: unknown, raw: unknown, add: boolean) {
  if (typeof raw !== "string" || !UUID_PATTERN.test(raw)) return invalid();
  const stampId = raw.toLowerCase();
  if (add && !stampData.some((s) => s.id === stampId)) return missing();
  const found = kind === "questions" ? findQuestion(id) : findAnswerRecord(id);
  if (found instanceof Response) return found;
  const stamps = "answer" in found ? found.answer.reactions.stamps : found.stamps;
  const existing = stamps.find((s) => s.stampId === stampId);
  const mine = existing?.members.find((entry) => entry.member.traqId === viewer.traqId);
  if (add) {
    if (!existing) {
      stamps.push({ stampId, stamped: true, count: 1, members: [{ member: viewer, count: 1 }] });
    } else {
      if (mine) mine.count++;
      else existing.members.push({ member: viewer, count: 1 });
      existing.count++;
      existing.stamped = true;
    }
  } else if (existing && mine) {
    existing.members.splice(existing.members.indexOf(mine), 1);
    existing.count -= mine.count;
    existing.stamped = false;
    if (!existing.count) stamps.splice(stamps.indexOf(existing), 1);
  }
  return HttpResponse.json("answer" in found ? found.answer.reactions : questionReactions(found));
}
export const questionDetailHandlers = [
  http.post(`${apiBase}/api/questions`, async ({ request }) => {
    const data = await readJsonBody(request);
    if (data instanceof Response) return data;
    if (
      !isRecord(data) ||
      Object.keys(data).some((k) => !["title", "body", "category", "tags"].includes(k)) ||
      !isValid(data.title, MAX_TITLE_LENGTH) ||
      !isValid(data.body, MAX_BODY_LENGTH) ||
      !isCategory(data.category) ||
      (data.tags !== undefined && !validTags(data.tags))
    )
      return invalid();
    return HttpResponse.json(
      questionData(
        addMockQuestion({
          title: data.title,
          body: data.body,
          category: data.category,
          tags: data.tags,
        }),
      ),
      { status: 201 },
    );
  }),
  http.put(`${questionPath}/tags`, async ({ request, params }) => {
    if (!positiveInt(params.id)) return invalid();
    const data = await readJsonBody(request);
    if (data instanceof Response) return data;
    if (!isRecord(data) || Object.keys(data).length !== 1 || !validTags(data.tags))
      return invalid();
    const record = findQuestion(params.id);
    if (record instanceof Response) return record;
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
    if (!positiveInt(params.id)) return invalid();
    const changes = await readJsonBody(request);
    if (changes instanceof Response) return changes;
    if (!isQuestionChanges(changes)) return invalid();
    const record = findQuestion(params.id);
    if (record instanceof Response) return record;
    if (!permissions(record).isAuthor) return forbidden();
    const { title = record.title, body = record.body, category = record.category } = changes;
    if (title !== record.title || body !== record.body || category !== record.category) {
      const now = new Date().toISOString();
      if (title !== record.title || body !== record.body) record.lastActivityAt = now;
      Object.assign(record, { title, body, category, updatedAt: now });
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
    if (!positiveInt(params.id)) return invalid();
    const body = await readAnswer(request);
    if (body instanceof Response) return body;
    if (!body) return invalid();
    const record = findQuestion(params.id);
    if (record instanceof Response) return record;
    const answer = mockAnswer(record.id, body);
    record.answers.push(answer);
    record.lastActivityAt = answer.createdAt;
    return HttpResponse.json(answer, { status: 201 });
  }),

  http.patch(`${apiBase}/api/answers/:id`, async ({ params, request }) => {
    if (!positiveInt(params.id)) return invalid();
    const body = await readAnswer(request);
    if (body instanceof Response) return body;
    if (!body) return invalid();
    const found = findAnswerRecord(params.id);
    if (found instanceof Response) return found;
    if (found.answer.author.traqId !== viewer.traqId) return forbidden();
    if (found.answer.body !== body) {
      found.answer.body = body;
      found.answer.updatedAt = new Date().toISOString();
      found.question.lastActivityAt = found.answer.updatedAt;
    }
    return HttpResponse.json(found.answer);
  }),

  http.get(`${apiBase}/api/me`, () =>
    HttpResponse.json<Schemas["MemberProfileDetail"]>({ ...viewer, bio: viewerBio }),
  ),

  http.patch(`${apiBase}/api/me`, async ({ request }) => {
    const data = await readJsonBody(request);
    if (data instanceof Response) return data;
    if (
      !isRecord(data) ||
      Object.keys(data).length === 0 ||
      Object.keys(data).some((key) => key !== "displayName" && key !== "bio") ||
      ("displayName" in data && !isValid(data.displayName, MAX_DISPLAY_NAME_LENGTH)) ||
      ("bio" in data && (typeof data.bio !== "string" || postTextLength(data.bio) > MAX_BIO_LENGTH))
    ) {
      return invalid();
    }
    if (typeof data.displayName === "string") viewer.displayName = data.displayName;
    // 自己紹介は空文字列でクリアでき、空白や改行だけでもそのまま保存する。
    if (typeof data.bio === "string") viewerBio = data.bio;
    return HttpResponse.json<Schemas["MemberProfileDetail"]>({ ...viewer, bio: viewerBio });
  }),

  http.post(`${apiBase}/api/answers/:id/heart`, ({ params }) => updateAnswerHeart(params.id, true)),

  http.delete(`${apiBase}/api/answers/:id/heart`, ({ params }) =>
    updateAnswerHeart(params.id, false),
  ),

  http.get(`${apiBase}/api/stamps`, () =>
    HttpResponse.json({
      items: stampData
        .map(({ id, name }) => ({ id, name }))
        .sort((a, b) => a.name.localeCompare(b.name)),
    }),
  ),
  http.get(`${apiBase}/api/stamps/:id/image`, ({ params }) => {
    const stamp = stampData.find((s) => s.id === params.id);
    if (!stamp) return missing();
    return new HttpResponse(stamp.svg, { headers: { "Content-Type": "image/svg+xml" } });
  }),
  ...(["questions", "answers"] as const).flatMap((kind) => {
    const path = `${apiBase}/api/${kind}/:id/stamps/:stampId`;
    return [
      http.post(path, ({ params }) => updateStamp(kind, params.id, params.stampId, true)),
      http.delete(path, ({ params }) => updateStamp(kind, params.id, params.stampId, false)),
    ];
  }),
];
