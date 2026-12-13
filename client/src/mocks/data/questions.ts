import type { QuestionLevelFilter } from "../../lib/question";
import type { QuestionSummary } from "../../types/question";

export type MockQuestionRecord = QuestionSummary & {
  level: Exclude<QuestionLevelFilter, "all">;
  updateSequence: number;
  assignedToMe?: boolean;
};

export const mockQuestions: MockQuestionRecord[] = [
  {
    id: 1,
    title: "Go サーバーのヘルスチェック",
    status: "open",
    category: "SysAd",
    author: "@Ayuto1123",
    answerCount: 2,
    interestCount: 12,
    interested: true,
    level: "intermediate",
    updateSequence: 4,
    assignedToMe: true,
  },
  {
    id: 2,
    title: "シェーダーのバッファについて",
    status: "open",
    category: "graphics",
    author: "@kitsne",
    answerCount: 0,
    interestCount: 6,
    interested: false,
    level: "advanced",
    updateSequence: 3,
  },
  {
    id: 3,
    title: "traQ の送信設定",
    status: "solved",
    category: "日常",
    author: "@traP_newbie",
    answerCount: 1,
    interestCount: 24,
    interested: false,
    level: "beginner",
    updateSequence: 2,
  },
  {
    id: 4,
    title: "木DP のマージ方法",
    status: "open",
    category: "algorithm",
    author: "@algo_lover",
    answerCount: 1,
    interestCount: 9,
    interested: false,
    level: "intermediate",
    updateSequence: 1,
  },
];
