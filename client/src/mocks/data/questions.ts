import type { components } from "../../gen/api-types";
import { bodyPreview } from "../../lib/question";
import type { StampReaction } from "../../types/question";
export const viewer = { displayName: "Ayuto", traqId: "Ayuto1123" };
const prime = { displayName: "prime", traqId: "prime3372" };
const aiueo = { displayName: "あいうえお", traqId: "aiueo" };

export type MockQuestionRecord = components["schemas"]["Question"] & {
  interestPreview?: components["schemas"]["MemberProfile"][];
  bodyPreview: string;
  stamps: components["schemas"]["QuestionStamps"];
  answers: components["schemas"]["Answer"][];
};

const createdAt = "2026-12-12T09:30:00.000000Z";

let nextAnswerId = 1;
export function mockAnswer(
  questionId: number,
  body: string,
  author = viewer,
  timestamp = new Date().toISOString(),
  updatedAt = timestamp,
  reactions: components["schemas"]["AnswerReactions"] & { stamps: StampReaction[] } = {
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
    "createdAt" | "updatedAt" | "lastActivityAt" | "answerCount" | "bodyPreview" | "stamps"
  > & { stamps?: StampReaction[] },
  timestamp = createdAt,
): MockQuestionRecord {
  return {
    stamps: [],
    ...data,
    get bodyPreview() {
      return bodyPreview(this.body);
    },
    createdAt: timestamp,
    updatedAt: timestamp,
    lastActivityAt: data.answers.reduce(
      (latest, answer) =>
        Date.parse(answer.updatedAt) > Date.parse(latest) ? answer.updatedAt : latest,
      timestamp,
    ),
    get answerCount() {
      return this.answers.length;
    },
  };
}

export const mockQuestions = [
  mockQuestion({
    id: 42,
    title: "NeoShowcase で Go サーバーのヘルスチェックが 502 になる",
    status: "open",
    category: "SysAd",
    tags: ["Go", "NeoShowcase"],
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
        "2026-12-12T09:45:00.000000Z",
        {
          hearted: true,
          stamps: [
            {
              stampId: "56bc4c03-1650-4c1a-8db3-879cf11c14be",
              count: 3,
              memberPreview: [prime, aiueo],
              stamped: true,
              createdAt: "2026-12-12T09:46:00.000000Z",
            },
            {
              stampId: "c502c794-b5d3-4816-a5a1-1584a32c2102",
              count: 1,
              memberPreview: [prime],
              stamped: false,
              createdAt: "2026-12-12T09:47:00.000000Z",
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
    category: "SysAd",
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
        memberPreview: [prime, aiueo],
        createdAt: "2026-12-12T10:10:00Z",
      },
    ],
    interestPreview: [prime, aiueo],
    interestCount: 12,
    interested: true,
  }),
  mockQuestion({
    id: 2,
    title: "シェーダーのバッファについて",
    status: "open",
    category: "graphics",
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
    category: "traP",
    tags: ["traQ"],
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
  }),
  mockQuestion({
    id: 4,
    title: "木DP のマージ方法",
    status: "open",
    category: "algorithm",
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

export function addMockQuestion(data: components["schemas"]["CreateQuestionRequest"]) {
  const record = mockQuestion(
    {
      ...data,
      tags: data.tags ?? [],
      id: Math.max(0, ...mockQuestions.map((q) => q.id)) + 1,
      author: viewer,
      answers: [],
      status: "open",
      interestCount: 0,
      interested: false,
    },
    new Date().toISOString(),
  );
  mockQuestions.push(record);
  return record;
}
