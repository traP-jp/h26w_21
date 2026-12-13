import { HttpResponse, http } from "msw/http";

import { apiBase } from "../../lib/api";
import { DEFAULT_QUESTION_PAGE_SIZE, getDisplayStatus } from "../../lib/question";
import type {
  QuestionInterestResponse,
  QuestionSummary,
  QuestionsResponse,
} from "../../types/question";
import { type MockQuestionRecord, mockQuestions } from "../data/questions";

function isUnanswered(question: QuestionSummary) {
  return getDisplayStatus(question) === "unanswered";
}

function toQuestionSummary(record: MockQuestionRecord): QuestionSummary {
  return {
    id: record.id,
    title: record.title,
    status: record.status,
    category: record.category,
    author: record.author,
    answerCount: record.answerCount,
    interestCount: record.interestCount,
    interested: record.interested,
  };
}

function updateQuestionInterest(
  rawId: string | readonly string[] | undefined,
  interested: boolean,
) {
  const questionId = Number(rawId);
  const question = mockQuestions.find((item) => item.id === questionId);
  if (!question) {
    return HttpResponse.json({ message: "Question not found" }, { status: 404 });
  }

  if (question.interested !== interested) {
    question.interested = interested;
    question.interestCount = Math.max(0, question.interestCount + (interested ? 1 : -1));
  }

  const body: QuestionInterestResponse = {
    id: question.id,
    interested: question.interested,
    interestCount: question.interestCount,
  };
  return HttpResponse.json(body);
}

export const questionHandlers = [
  http.get(`${apiBase}/api/questions`, ({ request }) => {
    const params = new URL(request.url).searchParams;
    const keyword = (params.get("keyword") ?? "").trim().toLowerCase();
    const category = params.get("category") ?? "all";
    const tab = params.get("tab") ?? "timeline";
    const level = params.get("level") ?? "all";
    const status = params.get("status") ?? "all";
    const sort = params.get("sort") ?? "updated";
    const page = Math.max(1, Number.parseInt(params.get("page") ?? "", 10) || 1);
    const pageSize = Math.max(
      1,
      Number.parseInt(params.get("pageSize") ?? "", 10) || DEFAULT_QUESTION_PAGE_SIZE,
    );

    const filtered = mockQuestions.filter((item) => {
      if (category !== "all" && item.category !== category) return false;
      if (level !== "all" && item.level !== level) return false;
      if (status !== "all" && getDisplayStatus(item) !== status) return false;
      if (tab === "unanswered" && !isUnanswered(item)) return false;
      if (tab === "unresolved" && item.status !== "open") return false;
      if (tab === "assigned" && !item.assignedToMe) return false;

      return (
        !keyword || `${item.title} ${item.category} ${item.author}`.toLowerCase().includes(keyword)
      );
    });

    if (tab === "trending") {
      filtered.sort((a, b) => b.interestCount - a.interestCount || b.answerCount - a.answerCount);
    } else {
      switch (sort) {
        case "newest":
          filtered.sort((a, b) => b.id - a.id);
          break;
        case "interest":
          filtered.sort((a, b) => b.interestCount - a.interestCount);
          break;
        case "answers":
          filtered.sort((a, b) => b.answerCount - a.answerCount);
          break;
        case "updated":
        default:
          filtered.sort((a, b) => b.updateSequence - a.updateSequence);
          break;
      }
    }

    const paged = filtered.slice((page - 1) * pageSize, page * pageSize);
    const body: QuestionsResponse = {
      items: paged.map(toQuestionSummary),
      total: filtered.length,
      page,
      pageSize,
      unansweredCount: mockQuestions.filter(isUnanswered).length,
    };

    return HttpResponse.json(body);
  }),

  http.post(`${apiBase}/api/questions/:id/interest`, ({ params }) => {
    return updateQuestionInterest(params.id, true);
  }),

  http.delete(`${apiBase}/api/questions/:id/interest`, ({ params }) => {
    return updateQuestionInterest(params.id, false);
  }),
];
