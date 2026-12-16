import type { components, operations } from "../gen/api-types";

type Schemas = components["schemas"];
export type Category = Schemas["Category"];
export type QuestionSummary = Schemas["QuestionListItem"];
export type QuestionDetail = Schemas["QuestionDetail"];
export type AnswerDetail = Schemas["AnswerDetail"];
export type QuestionChanges = Schemas["UpdateQuestionRequest"];
export type SavedPost = Schemas["Question"] | Schemas["Answer"];
export type QuestionInterestResponse = Schemas["QuestionInterest"];
export type MemberProfile = Schemas["MemberProfile"];

export type TagsQuery = NonNullable<operations["listTags"]["parameters"]["query"]>;
export type AuthorsQuery = NonNullable<operations["listAuthors"]["parameters"]["query"]>;
export type QuestionsQuery = NonNullable<operations["listQuestions"]["parameters"]["query"]>;
export type QuestionFilters = Omit<QuestionsQuery, "page" | "pageSize">;
export type QuestionSort = NonNullable<QuestionsQuery["sort"]>;

export type SavedQuestion = Schemas["Question"];
export type NewQuestion = Schemas["CreateQuestionRequest"];
export type QuestionDraft = Pick<SavedQuestion, "title" | "tags"> & { category?: Category };
