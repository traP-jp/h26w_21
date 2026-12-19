import createClient from "openapi-fetch";

import type { paths, components } from "@/gen/api-types";
import type {
  AuthorsQuery,
  QuestionSummary,
  QuestionDetail,
  NewQuestion,
  QuestionChanges,
  QuestionsQuery,
  TagsQuery,
} from "@/types/question";

export const apiBase = (import.meta.env.VITE_API_BASE ?? "").replace(/\/+$/, "");
export type Stamp = components["schemas"]["Stamp"];
const api = createClient<paths>({ baseUrl: apiBase });

export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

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
    throw new ApiError(response.status, message || `通信に失敗しました（${response.status}）。`);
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

export async function getAuthors(query: AuthorsQuery, signal: AbortSignal) {
  return unwrap(await api.GET("/api/authors", { params: { query }, signal })).items;
}

export async function getMe(signal?: AbortSignal) {
  return unwrap(await api.GET("/api/me", { signal }));
}

export async function updateMe(displayName: string) {
  return unwrap(await api.PATCH("/api/me", { body: { displayName } }));
}

export async function getQuestions(
  query: QuestionsQuery,
  signal: AbortSignal,
): Promise<Omit<components["schemas"]["QuestionPage"], "items"> & { items: QuestionSummary[] }> {
  return unwrap(await api.GET("/api/questions", { params: { query }, signal }));
}

export async function getMyInterests(
  query: NonNullable<paths["/api/me/interests"]["get"]["parameters"]["query"]>,
  signal?: AbortSignal,
) {
  return unwrap(await api.GET("/api/me/interests", { params: { query }, signal }));
}

export async function setQuestionInterest(questionId: number, interested: boolean) {
  const params = { path: { questionId } };
  return unwrap(
    interested
      ? await api.POST("/api/questions/{questionId}/interest", { params })
      : await api.DELETE("/api/questions/{questionId}/interest", { params }),
  );
}

export async function markQuestionRead(questionId: number) {
  return unwrap(
    await api.POST("/api/questions/{questionId}/read", { params: { path: { questionId } } }),
  );
}

export async function getQuestionDetail(
  questionId: number,
  signal: AbortSignal,
): Promise<QuestionDetail> {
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

export async function setAnswerHeart(answerId: number, hearted: boolean) {
  const params = { path: { answerId } };
  return unwrap(
    hearted
      ? await api.POST("/api/answers/{answerId}/heart", { params })
      : await api.DELETE("/api/answers/{answerId}/heart", { params }),
  );
}

export async function setAnswerStamp(answerId: number, stampId: string, stamped: boolean) {
  const params = { path: { answerId, stampId } };
  return unwrap(
    stamped
      ? await api.POST("/api/answers/{answerId}/stamps/{stampId}", { params })
      : await api.DELETE("/api/answers/{answerId}/stamps/{stampId}", { params }),
  );
}

export async function getStamps() {
  return unwrap(await api.GET("/api/stamps")).items;
}

export async function setQuestionStamp(questionId: number, stampId: string, stamped: boolean) {
  const params = { path: { questionId, stampId } };
  return unwrap(
    stamped
      ? await api.POST("/api/questions/{questionId}/stamps/{stampId}", { params })
      : await api.DELETE("/api/questions/{questionId}/stamps/{stampId}", { params }),
  );
}

export type FileMeta = components["schemas"]["FileMeta"];

/** ファイル本体の URL。`Content-Disposition: attachment` なので、開くとダウンロードになる。 */
export function fileContentUrl(fileId: string) {
  return `${apiBase}/api/files/${encodeURIComponent(fileId)}`;
}

export async function uploadFile(file: File) {
  const body = new FormData();
  body.append("file", file);
  return unwrap(
    await api.POST("/api/files", {
      // openapi-fetch の型は file を string として扱うため、FormData をそのまま送る。
      body: body as unknown as { file: string },
      bodySerializer: (value) => value as unknown as FormData,
    }),
  );
}

export async function getFileMeta(fileId: string, signal?: AbortSignal) {
  return unwrap(
    await api.GET("/api/files/{fileId}/meta", { params: { path: { fileId } }, signal }),
  );
}

export async function deleteFile(fileId: string) {
  const { response, error } = await api.DELETE("/api/files/{fileId}", {
    params: { path: { fileId } },
  });
  // 成功時は 204 で本文がないため、unwrap は使わない。
  if (!response.ok) unwrap({ error, response });
}
