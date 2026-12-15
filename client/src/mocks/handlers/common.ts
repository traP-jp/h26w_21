import { HttpResponse } from "msw/http";

import type { components } from "../../gen/api-types";
import { mockQuestions } from "../data/questions";

export type Schemas = components["schemas"];

function apiError(status: number, message: string): Response {
  return HttpResponse.json<Schemas["ApiError"]>({ message }, { status });
}

export const invalid = () => apiError(400, "入力内容を確認してください。");
export const forbidden = () => apiError(403, "操作権限がありません。");
export const missing = () => apiError(404, "投稿が見つかりません。");

export function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

export function positiveInt(value: unknown, max = 2147483647) {
  if (typeof value !== "string" || !/^\d+$/.test(value)) return undefined;
  const n = Number(value);
  return n > 0 && n <= max ? n : undefined;
}

export function findQuestion(value: unknown) {
  const id = positiveInt(value);
  if (!id) return invalid();
  return mockQuestions.find((q) => q.id === id) ?? missing();
}
