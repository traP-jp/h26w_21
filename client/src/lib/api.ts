import createClient from "openapi-fetch";

import type { paths } from "../gen/api-types";
import type { NewQuestion, QuestionChanges, QuestionsQuery, TagsQuery } from "../types/question";

export const apiBase = (import.meta.env.VITE_API_BASE ?? "").replace(/\/+$/, "");
const api = createClient<paths>({ baseUrl: apiBase });

function unwrap<T>({
  data,
  error,
  response,
}: {
  data?: T;
  error?: unknown;
  response: Response;
}): T {
  if (!response.ok || data == null) {
    const message =
      error && typeof error === "object" && "message" in error && typeof error.message === "string"
        ? error.message.trim()
        : "";
    throw new Error(message || `通信に失敗しました（${response.status}）。`);
  }
  return data;
}

export async function createQuestion(body: NewQuestion) {
  return unwrap(await api.POST("/api/questions", { body }));
}

export async function replaceQuestionTags(questionId: number, tags: string[]) {
  return unwrap(
    await api.PUT("/api/questions/{questionId}/tags", {
      params: { path: { questionId } },
      body: { tags },
    }),
  );
}

export async function getTags(query: TagsQuery, signal: AbortSignal) {
  return unwrap(await api.GET("/api/tags", { params: { query }, signal })).items;
}

export async function getQuestions(query: QuestionsQuery, signal: AbortSignal) {
  return unwrap(await api.GET("/api/questions", { params: { query }, signal }));
}

export async function getUnansweredCount(signal: AbortSignal) {
  return (await getQuestions({ pageSize: 1 }, signal)).unansweredCount;
}

export async function setQuestionInterest(questionId: number, interested: boolean) {
  const params = { path: { questionId } };
  return unwrap(
    interested
      ? await api.POST("/api/questions/{questionId}/interest", { params })
      : await api.DELETE("/api/questions/{questionId}/interest", { params }),
  );
}

export async function getQuestionDetail(questionId: number, signal: AbortSignal) {
  return unwrap(
    await api.GET("/api/questions/{questionId}", { params: { path: { questionId } }, signal }),
  );
}

export async function updateQuestion(questionId: number, body: QuestionChanges) {
  return unwrap(
    await api.PATCH("/api/questions/{questionId}", { params: { path: { questionId } }, body }),
  );
}

export async function closeQuestion(questionId: number) {
  return unwrap(
    await api.POST("/api/questions/{questionId}/close", { params: { path: { questionId } } }),
  );
}

export async function createAnswer(questionId: number, body: string) {
  return unwrap(
    await api.POST("/api/questions/{questionId}/answers", {
      params: { path: { questionId } },
      body: { body },
    }),
  );
}

export async function updateAnswer(answerId: number, body: string) {
  return unwrap(
    await api.PATCH("/api/answers/{answerId}", { params: { path: { answerId } }, body: { body } }),
  );
}
