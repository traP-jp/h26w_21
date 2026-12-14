import type {
  GetQuestionsParams,
  NewQuestion,
  QuestionChanges,
  QuestionDetail,
  QuestionInterestResponse,
  QuestionsResponse,
  SavedAnswer,
  SavedQuestion,
} from "../types/question";

export const apiBase = (import.meta.env.VITE_API_BASE ?? "").replace(/\/+$/, "");

async function request<T>(path: string, options: RequestInit): Promise<T> {
  const response = await fetch(`${apiBase}${path}`, options);
  if (!response.ok) {
    const error = await response.json().catch(() => null);
    throw new Error(
      typeof error?.message === "string" && error.message.trim()
        ? error.message
        : `通信に失敗しました（${response.status}）。`,
    );
  }
  return response.json();
}

function savePost<T>(path: string, method: "POST" | "PATCH", data: object) {
  return request<T>(path, {
    method,
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
}

export function getQuestions(params: GetQuestionsParams, signal: AbortSignal) {
  const searchParams = new URLSearchParams({
    category: params.category,
    tab: params.tab,
    level: params.level,
    status: params.status,
    sort: params.sort,
    page: String(params.page),
    pageSize: String(params.pageSize),
  });
  if (params.keyword) searchParams.set("keyword", params.keyword);
  return request<QuestionsResponse>(`/api/questions?${searchParams}`, { signal });
}

export async function getUnansweredCount(signal: AbortSignal) {
  // 一覧 API の集計値だけを使うので、取得する質問は最小件数にする。
  const result = await request<Pick<QuestionsResponse, "unansweredCount">>(
    "/api/questions?pageSize=1",
    { signal },
  );
  return result.unansweredCount ?? null;
}

export function setQuestionInterest(questionId: number, interested: boolean) {
  return request<QuestionInterestResponse>(`/api/questions/${questionId}/interest`, {
    method: interested ? "POST" : "DELETE",
  });
}

export function getQuestionDetail(id: number, signal: AbortSignal) {
  return request<QuestionDetail>(`/api/questions/${id}`, { signal });
}

export function createQuestion(data: NewQuestion) {
  return savePost<SavedQuestion>("/api/questions", "POST", data);
}

export function updateQuestion(id: number, changes: QuestionChanges) {
  return savePost<SavedQuestion>(`/api/questions/${id}`, "PATCH", changes);
}

export function updateQuestionStatus(id: number, status: "open" | "closed") {
  return savePost<SavedQuestion>(`/api/questions/${id}/status`, "PATCH", { status });
}

export function createAnswer(questionId: number, body: string) {
  return savePost<SavedAnswer>(`/api/questions/${questionId}/answers`, "POST", { body });
}

export function updateAnswer(answerId: number, body: string) {
  return savePost<SavedAnswer>(`/api/answers/${answerId}`, "PATCH", { body });
}
