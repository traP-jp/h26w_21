import { HttpResponse } from "msw/http";

import type { components } from "../../gen/api-types";
import { mockQuestions } from "../data/questions";

export type Schemas = components["schemas"];

export const MAX_REQUEST_BYTES = 1 << 20;

function apiError(status: number, message: string): Response {
  return HttpResponse.json<Schemas["ApiError"]>({ message }, { status });
}

export const invalid = () => apiError(400, "入力内容を確認してください。");
export const forbidden = () => apiError(403, "操作権限がありません。");
export const missing = () => apiError(404, "投稿が見つかりません。");
export const payloadTooLarge = () => apiError(413, "リクエストボディが大きすぎます。");

export async function readJsonBody(request: Request): Promise<unknown> {
  const buffer = await request.arrayBuffer();
  if (buffer.byteLength > MAX_REQUEST_BYTES) {
    return payloadTooLarge();
  }
  try {
    const text = new TextDecoder("utf-8", { fatal: true }).decode(buffer);
    return JSON.parse(text) as unknown;
  } catch {
    return invalid();
  }
}

export function parseRawSearchParams(rawUrl: string): URLSearchParams | undefined {
  const queryStart = rawUrl.indexOf("?");
  if (queryStart === -1) return new URLSearchParams();
  const hashStart = rawUrl.indexOf("#", queryStart);
  const rawQuery =
    hashStart === -1 ? rawUrl.slice(queryStart + 1) : rawUrl.slice(queryStart + 1, hashStart);
  const params = new URLSearchParams();
  if (!rawQuery) return params;
  for (const part of rawQuery.split("&")) {
    if (!part) continue;
    const eqIndex = part.indexOf("=");
    const rawKey = eqIndex === -1 ? part : part.slice(0, eqIndex);
    const rawValue = eqIndex === -1 ? "" : part.slice(eqIndex + 1);
    try {
      const key = decodeURIComponent(rawKey.replace(/\+/g, " "));
      const value = decodeURIComponent(rawValue.replace(/\+/g, " "));
      params.append(key, value);
    } catch {
      return undefined;
    }
  }
  return params;
}

/** Go の strings.TrimSpace と同様に U+0085 等を含む Unicode 空白を前後から除く。 */
export function trimUnicodeWhitespace(text: string): string {
  return text.replace(/^\p{White_Space}+|\p{White_Space}+$/gu, "");
}

/** MySQL の utf8mb4_0900_as_ci 相当の照合向けに全角半角・ひらがなカタカナ・大小文字を正規化する。 */
export function normalizeForSearch(text: string): string {
  return text
    .normalize("NFKC")
    .replace(/[\u30A1-\u30F6]/g, (char) => String.fromCharCode(char.charCodeAt(0) - 0x60))
    .toLowerCase();
}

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
