import type { components, operations } from "@/gen/api-types";

type Schemas = components["schemas"];
export type Category = "creation" | "programming" | "study" | "life" | "relationship" | "other";
export type StampReaction = Schemas["StampReaction"];
// 現行の Go API では省略されるプレビュー用の情報。
export type QuestionExtras = { bodyPreview?: string; interestPreview?: MemberProfile[] };
export type QuestionSummary = Schemas["QuestionListItem"] & QuestionExtras;
export type QuestionDetail = Schemas["QuestionDetail"] & QuestionExtras;
export type AnswerDetail = Schemas["AnswerDetail"];
export type QuestionChanges = Schemas["UpdateQuestionRequest"];
export type SavedPost = Schemas["Question"] | Schemas["Answer"];
export type MemberProfile = Schemas["MemberProfile"];

export type TagsQuery = NonNullable<operations["listTags"]["parameters"]["query"]>;
export type AuthorsQuery = NonNullable<operations["listAuthors"]["parameters"]["query"]>;
export type QuestionsQuery = NonNullable<operations["listQuestions"]["parameters"]["query"]>;
export type SearchMode = "lexical" | "vector";
export type QuestionFilters = Omit<
  QuestionsQuery,
  "page" | "pageSize" | "fullText" | "vectorQuery"
> & {
  query?: string;
  mode: SearchMode;
};
export type QuestionSort = NonNullable<QuestionsQuery["sort"]>;

export type SavedQuestion = Schemas["Question"];
export type NewQuestion = Schemas["CreateQuestionRequest"];
export type QuestionDraft = Pick<SavedQuestion, "title" | "tags"> & { category?: Category };
