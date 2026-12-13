import type {
  QuestionInterestResponse,
  GetQuestionsParams,
  QuestionsResponse,
} from "../types/question";

export const apiBase = (import.meta.env.VITE_API_BASE ?? "http://localhost:8080").replace(
  /\/+$/,
  "",
);

function buildApiUrl(path: string, searchParams?: URLSearchParams): string {
  const query = searchParams?.toString();
  return `${apiBase}${path}${query ? `?${query}` : ""}`;
}

export async function getQuestions(
  params: GetQuestionsParams,
  signal?: AbortSignal,
): Promise<QuestionsResponse> {
  const searchParams = new URLSearchParams({
    category: params.category,
    tab: params.tab,
    level: params.level,
    status: params.status,
    sort: params.sort,
    page: String(params.page),
    pageSize: String(params.pageSize),
  });
  if (params.keyword) {
    searchParams.set("keyword", params.keyword);
  }

  const response = await fetch(buildApiUrl("/api/questions", searchParams), {
    signal,
  });
  if (!response.ok) {
    throw new Error(`failed to fetch questions (${response.status})`);
  }
  return (await response.json()) as QuestionsResponse;
}

export async function setQuestionInterest(
  questionId: number,
  interested: boolean,
): Promise<QuestionInterestResponse> {
  const response = await fetch(buildApiUrl(`/api/questions/${questionId}/interest`), {
    method: interested ? "POST" : "DELETE",
  });
  if (!response.ok) {
    throw new Error(`failed to update question interest (${response.status})`);
  }
  return (await response.json()) as QuestionInterestResponse;
}
