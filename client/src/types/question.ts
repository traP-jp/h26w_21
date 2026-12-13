import type {
  QuestionCategory,
  QuestionCategoryFilter,
  QuestionLevelFilter,
  QuestionSort,
  QuestionStatus,
  QuestionStatusFilter,
  QuestionTab,
} from "../lib/question";

export type QuestionSummary = {
  id: number;
  title: string;
  status: QuestionStatus;
  category: QuestionCategory;
  author: string;
  answerCount: number;
  interestCount: number;
  interested: boolean;
};

export type QuestionFilters = {
  keyword: string;
  category: QuestionCategoryFilter;
  tab: QuestionTab;
  level: QuestionLevelFilter;
  status: QuestionStatusFilter;
  sort: QuestionSort;
};

export type GetQuestionsParams = QuestionFilters & {
  page: number;
  pageSize: number;
};

export type QuestionsResponse = {
  items: QuestionSummary[];
  total: number;
  page: number;
  pageSize: number;
  unansweredCount: number;
};

export type QuestionInterestResponse = Pick<QuestionSummary, "id" | "interested" | "interestCount">;
