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
  author: PostDetail["author"];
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

export type PostDetail = {
  id: number;
  body: string;
  author: { displayName: string; traqId: string };
  createdAt: string;
  updatedAt: string;
};

export type AnswerDetail = PostDetail & { questionId: number; permissions: { canEdit: boolean } };

export type QuestionDetail = PostDetail & {
  title: string;
  status: QuestionStatus;
  category?: QuestionCategory;
  tags?: string[];
  permissions: { canEdit: boolean; canChangeStatus: boolean };
  answers: AnswerDetail[];
};

export type NewQuestion = Required<Pick<QuestionDetail, "title" | "body" | "category" | "tags">>;
export type QuestionChanges = Partial<NewQuestion>;
export type QuestionDraft = Pick<NewQuestion, "title" | "tags"> & { category?: QuestionCategory };
export type SavedQuestion = Omit<QuestionDetail, "permissions" | "answers">;
export type SavedAnswer = Omit<AnswerDetail, "permissions">;
export type SavedPost = SavedQuestion | SavedAnswer;
