import type { components } from "@/gen/api-types";
import { fileEmbedUrl } from "@/lib/markdown";
import type { StampReaction } from "@/types/question";
export const viewer = { displayName: "Ayuto", traqId: "Ayuto1123" };
const prime = { displayName: "prime", traqId: "prime3372" };
const aiueo = { displayName: "あいうえお", traqId: "aiueo" };
const newbie = { displayName: "新入部員", traqId: "traP_newbie" };

export type MockQuestionRecord = components["schemas"]["Question"] & {
  answers: components["schemas"]["Answer"][];
};

export function questionReactions(
  question: MockQuestionRecord,
): components["schemas"]["QuestionReactions"] {
  const { interested, interestCount, interestedMembers, unreadCount, stamps } = question;
  return { interested, interestCount, interestedMembers, unreadCount, stamps };
}

// 閲覧者が既読にした最後の回答 ID。API のレスポンスに混ざらないよう、質問とは別に持つ。
const lastReadAnswerIds = new Map<number, number>();

export function markAnswersRead(question: MockQuestionRecord) {
  lastReadAnswerIds.set(question.id, Math.max(0, ...question.answers.map((answer) => answer.id)));
}

// 「気になる」を付けている質問だけ、既読より新しい他者の回答を未読として数える。
function countUnread(question: MockQuestionRecord) {
  if (!question.interested) return 0;
  const lastRead = lastReadAnswerIds.get(question.id) ?? 0;
  return question.answers.filter(
    (answer) => answer.id > lastRead && answer.author.traqId !== viewer.traqId,
  ).length;
}

const createdAt = "2026-12-12T09:30:00.000000Z";

// 質問 42 に最初から添付しておくファイル。本体は mocks/data/files.ts に置く。
export const SEEDED_IMAGE_ID = "3f0b6a52-6f2e-4c1d-9a3b-2d5f7e8c9a10";
export const SEEDED_LOG_ID = "8d4e2c71-1b5a-4f3e-8c6d-7a9b0e1f2c34";

let nextAnswerId = 1;
export function mockAnswer(
  questionId: number,
  body: string,
  author = viewer,
  timestamp = new Date().toISOString(),
  updatedAt = timestamp,
  reactions: components["schemas"]["AnswerReactions"] = {
    hearted: false,
    stamps: [],
  },
): components["schemas"]["Answer"] {
  return {
    id: nextAnswerId++,
    questionId,
    body,
    author,
    createdAt: timestamp,
    updatedAt,
    reactions,
  };
}

function mockQuestion(
  data: Omit<
    MockQuestionRecord,
    | "createdAt"
    | "updatedAt"
    | "lastActivityAt"
    | "closedAt"
    | "answerCount"
    | "stamps"
    | "interestedMembers"
    | "unreadCount"
  > & {
    stamps?: StampReaction[];
    interestedMembers?: components["schemas"]["MemberProfile"][];
    // 閉じた質問のクローズ日時。省略時は投稿日時に閉じたものとする。
    closedAt?: string;
  },
  timestamp = createdAt,
): MockQuestionRecord {
  const closedAt = data.status === "closed" ? (data.closedAt ?? timestamp) : null;
  return {
    stamps: [],
    interestedMembers: [],
    ...data,
    createdAt: timestamp,
    // 閉じると updatedAt もクローズ日時になる。
    updatedAt: closedAt ?? timestamp,
    lastActivityAt: data.answers.reduce(
      (latest, answer) =>
        Date.parse(answer.updatedAt) > Date.parse(latest) ? answer.updatedAt : latest,
      timestamp,
    ),
    closedAt,
    get answerCount() {
      return this.answers.length;
    },
    get unreadCount() {
      return countUnread(this);
    },
  };
}

export const mockQuestions = [
  mockQuestion({
    id: 42,
    title: "NeoShowcase で Go サーバーのヘルスチェックが 502 になる",
    status: "open",
    category: "programming",
    tags: ["Go", "NeoShowcase"],
    author: viewer,
    body: [
      "NeoShowcase に Go サーバーをデプロイしたところ、ヘルスチェックが 502 になります。",
      "ローカルの Docker では /healthz が 200 を返します。どこから確認するとよいでしょうか？",
      "```text",
      "$ curl -i https://example.trap.jp/healthz",
      "HTTP/2 502",
      "```",
      fileEmbedUrl(SEEDED_IMAGE_ID),
      fileEmbedUrl(SEEDED_LOG_ID),
    ].join("\n"),
    answers: [
      mockAnswer(
        42,
        'Go サーバーが localhost にだけバインドしていないか確認してください。\n```text\nhttp.ListenAndServe("0.0.0.0:8080", mux)\n```',
        prime,
        "2026-12-12T09:45:00.000000Z",
        "2026-12-12T09:45:00.000000Z",
        {
          hearted: true,
          stamps: [
            {
              stampId: "56bc4c03-1650-4c1a-8db3-879cf11c14be",
              count: 3,
              members: [
                { member: viewer, count: 1 },
                { member: prime, count: 1 },
                { member: aiueo, count: 1 },
              ],
              stamped: true,
            },
            {
              stampId: "c502c794-b5d3-4816-a5a1-1584a32c2102",
              count: 1,
              members: [{ member: prime, count: 1 }],
              stamped: false,
            },
          ],
        },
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
  }),
  mockQuestion({
    id: 1,
    title: "Go サーバーのヘルスチェック",
    status: "open",
    category: "programming",
    tags: ["Go"],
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
    stamps: [
      {
        stampId: "56bc4c03-1650-4c1a-8db3-879cf11c14be",
        count: 4,
        stamped: false,
        members: [
          { member: prime, count: 3 },
          { member: aiueo, count: 1 },
        ],
      },
    ],
    interestedMembers: [prime, aiueo, viewer],
    interestCount: 12,
    interested: true,
  }),
  mockQuestion({
    id: 2,
    title: "シェーダーのバッファについて",
    status: "open",
    category: "creation",
    tags: ["シェーダー", "C++"],
    author: { displayName: "きつね", traqId: "kitsne" },
    body: "複数のシェーダーで同じ行列を共有するとき、どのバッファを使うのがよいでしょうか？",
    answers: [],
    interestCount: 6,
    interested: false,
  }),
  mockQuestion({
    id: 3,
    title: "traQ の送信設定",
    status: "closed",
    category: "relationship",
    tags: ["traQ"],
    author: newbie,
    body: "Enter キーで改行するように変更できますか？",
    // 回答一覧に閉じた位置の区切り線が出るよう、閉じる前後の両方に回答を置く。
    answers: [
      mockAnswer(
        3,
        "設定の「メッセージ」から送信キーを変更できます。",
        viewer,
        "2026-12-12T10:03:00Z",
      ),
      mockAnswer(
        3,
        "変更すると、Enter で改行・Ctrl + Enter で送信になります。",
        aiueo,
        "2026-12-12T10:10:00Z",
      ),
      mockAnswer(
        3,
        "ありがとうございます！設定から変更できました。",
        newbie,
        "2026-12-12T10:20:00Z",
      ),
      mockAnswer(
        3,
        "閉じたあとにすみません、スマホアプリでは別に設定が必要なので気をつけてください。",
        prime,
        "2026-12-12T10:40:00Z",
      ),
    ],
    closedAt: "2026-12-12T10:21:00Z",
    interestedMembers: [viewer],
    interestCount: 24,
    interested: true,
  }),
  mockQuestion({
    id: 4,
    title: "木DP のマージ方法",
    status: "open",
    category: "study",
    tags: ["DP", "C++"],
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
  }),
];

// 質問 3 は「気になる」を付けたまま、回答をすべて読んだ状態にしておく。
markAnswersRead(mockQuestions.find((question) => question.id === 3)!);

export function addMockQuestion(data: components["schemas"]["CreateQuestionRequest"]) {
  const record = mockQuestion(
    {
      ...data,
      tags: data.tags ?? [],
      id: Math.max(0, ...mockQuestions.map((q) => q.id)) + 1,
      author: viewer,
      answers: [],
      status: "open",
      // 質問者には自動で「気になる」が付く。
      interestCount: 1,
      interested: true,
      interestedMembers: [viewer],
    },
    new Date().toISOString(),
  );
  mockQuestions.push(record);
  return record;
}
