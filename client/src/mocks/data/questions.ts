import type { QuestionLevelFilter } from "../../lib/question";
import type { AnswerDetail, NewQuestion, QuestionSummary } from "../../types/question";

export const viewer = { displayName: "Ayuto", traqId: "Ayuto1123" };
const prime = { displayName: "prime", traqId: "prime3372" };
const aiueo = { displayName: "あいうえお", traqId: "aiueo" };

export type MockQuestionRecord = Omit<QuestionSummary, "answerCount"> & {
  level?: Exclude<QuestionLevelFilter, "all">;
  tags?: string[];
  updateSequence: number;
  assignedToMe?: boolean;
  body: string;
  createdAt: string;
  updatedAt: string;
  answers: AnswerDetail[];
  readonly answerCount: number;
};

const createdAt = "2026-12-12T09:30:00.000000Z";

let nextAnswerId = 1;
export function mockAnswer(
  questionId: number,
  body: string,
  author = viewer,
  timestamp = new Date().toISOString(),
  updatedAt = timestamp,
): AnswerDetail {
  return {
    id: nextAnswerId++,
    questionId,
    body,
    author,
    createdAt: timestamp,
    updatedAt,
    permissions: { canEdit: author.traqId === viewer.traqId },
  };
}

function mockQuestion(
  data: Omit<MockQuestionRecord, "createdAt" | "updatedAt" | "answerCount">,
  timestamp = createdAt,
): MockQuestionRecord {
  return {
    ...data,
    createdAt: timestamp,
    updatedAt: timestamp,
    get answerCount() {
      return this.answers.length;
    },
  };
}

export function nextUpdateSequence() {
  return Math.max(0, ...mockQuestions.map((item) => item.updateSequence)) + 1;
}

export function addMockQuestion(data: NewQuestion) {
  const question = mockQuestion(
    {
      ...data,
      id: Math.max(0, ...mockQuestions.map((item) => item.id)) + 1,
      author: viewer,
      answers: [],
      status: "open",
      interestCount: 0,
      interested: false,
      updateSequence: nextUpdateSequence(),
    },
    new Date().toISOString(),
  );
  mockQuestions.push(question);
  return question;
}

export const mockQuestions = [
  mockQuestion({
    id: 42,
    title: "NeoShowcase で Go サーバーのヘルスチェックが 502 になる",
    status: "open",
    category: "SysAd",
    author: viewer,
    body: [
      "NeoShowcase に Go サーバーをデプロイしたところ、ヘルスチェックが 502 になります。",
      "ローカルの Docker では /healthz が 200 を返します。どこから確認するとよいでしょうか？",
      "```text",
      "$ curl -i https://example.trap.jp/healthz",
      "HTTP/2 502",
      "```",
    ].join("\n"),
    answers: [
      mockAnswer(
        42,
        'Go サーバーが localhost にだけバインドしていないか確認してください。\n```text\nhttp.ListenAndServe("0.0.0.0:8080", mux)\n```',
        prime,
        "2026-12-12T09:45:00.000000Z",
      ),
      mockAnswer(
        42,
        "待受ポートに加えて、ヘルスチェックのパスが /healthz と一致するかも確認できます。\n```text\ncurl -i http://127.0.0.1:8080/healthz\n```",
        aiueo,
        "2026-12-12T10:02:00.000000Z",
      ),
      mockAnswer(
        42,
        "待受アドレスを 0.0.0.0 に変更して再デプロイしたところ、/healthz が 200 を返すようになりました。ありがとうございます！",
        viewer,
        "2026-12-12T10:20:00.000000Z",
        "2026-12-12T10:21:00.000000Z",
      ),
    ],
    interestCount: 0,
    interested: false,
    level: "intermediate",
    updateSequence: 5,
  }),
  mockQuestion({
    id: 1,
    title: "Go サーバーのヘルスチェック",
    status: "open",
    category: "SysAd",
    author: viewer,
    body: "Go のサーバーにヘルスチェック用のエンドポイントを追加したいです。何を返せばよいですか？",
    answers: [
      mockAnswer(
        1,
        "まずは HTTP ステータス 200 を返すだけで十分です。",
        prime,
        "2026-12-12T10:00:00Z",
      ),
      mockAnswer(
        1,
        "サービスの準備状態を知りたいなら、DB への接続確認も別のエンドポイントに分けると便利です。",
        aiueo,
        "2026-12-12T11:00:00Z",
      ),
    ],
    interestCount: 12,
    interested: true,
    level: "intermediate",
    updateSequence: 4,
    assignedToMe: true,
  }),
  mockQuestion({
    id: 2,
    title: "シェーダーのバッファについて",
    status: "open",
    category: "graphics",
    author: { displayName: "きつね", traqId: "kitsne" },
    body: "複数のシェーダーで同じ行列を共有するとき、どのバッファを使うのがよいでしょうか？",
    answers: [],
    interestCount: 6,
    interested: false,
    level: "advanced",
    updateSequence: 3,
  }),
  mockQuestion({
    id: 3,
    title: "traQ の送信設定",
    status: "solved",
    category: "日常",
    author: { displayName: "新入部員", traqId: "traP_newbie" },
    body: "Enter キーで改行するように変更できますか？",
    answers: [
      mockAnswer(
        3,
        "設定の「メッセージ」から送信キーを変更できます。",
        viewer,
        "2026-12-12T10:03:00Z",
      ),
    ],
    interestCount: 24,
    interested: false,
    level: "beginner",
    updateSequence: 2,
  }),
  mockQuestion({
    id: 4,
    title: "木DP のマージ方法",
    status: "open",
    category: "algorithm",
    author: { displayName: "あるご", traqId: "algo_lover" },
    body: "部分木の集合を親にマージするときの計算量を削減したいです。",
    answers: [
      mockAnswer(
        4,
        "サイズの小さい集合を大きい集合にマージする方法を試してみてください。",
        aiueo,
        "2026-12-12T10:04:00Z",
      ),
    ],
    interestCount: 9,
    interested: false,
    level: "intermediate",
    updateSequence: 1,
  }),
];
