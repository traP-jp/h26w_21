import { HttpResponse, http } from "msw/http";
import { setupServer } from "msw/node";
import { afterAll, beforeAll, beforeEach, expect, test, vi } from "vite-plus/test";

const server = setupServer();
let api: typeof import("./api");
const signal = new AbortController().signal;

beforeAll(() => {
  vi.stubEnv("VITE_API_BASE", "http://localhost:8080/");
  server.listen({ onUnhandledFrame: "error" });
});

beforeEach(async () => {
  // openapi-fetch は生成時の fetch を使う。MSW 起動後に読み込み、各テストのデータも初期化する。
  vi.resetModules();
  api = await import("./api");
  const { questionHandlers } = await import("../mocks/handlers/questions");
  const { questionDetailHandlers } = await import("../mocks/handlers/questionDetail");
  server.resetHandlers(...questionHandlers, ...questionDetailHandlers);
});

afterAll(() => {
  server.close();
  vi.unstubAllEnvs();
});

test("カテゴリとタグを組み合わせて完全一致で絞り込み、未回答数は全体から集計する", async () => {
  const category = "algorithm";
  expect(await api.getTags({}, signal)).toContain("C++");
  const page = await api.getQuestions({ category, tag: "C++" }, signal);
  expect(page.total).toBe(1);
  expect(page.items[0].category).toEqual(category);
  expect(page.items[0]).not.toHaveProperty("body");
  expect(page.unansweredCount).toBe(1);
  expect((await api.getQuestions({ tag: "C" }, signal)).items).toEqual([]);
});

test("気になる順でページ分割し、付与・解除の再送で人数が変わらない", async () => {
  const query = { sort: "interest", pageSize: 2 } as const;
  const first = await api.getQuestions(query, signal);
  const second = await api.getQuestions({ ...query, page: 2 }, signal);
  expect(first.total).toBe(5);
  expect(first.items.map((q) => q.id)).toEqual([3, 1]);
  expect(second.items.map((q) => q.id)).toEqual([4, 2]);
  for (const interested of [true, true, false, false]) {
    expect(await api.setQuestionInterest(42, interested)).toEqual({
      id: 42,
      interested,
      interestCount: interested ? 1 : 0,
    });
  }
});

test("質問の変更は指定項目のみ。クローズ後に権限を再取得できる", async () => {
  const original = await api.getQuestionDetail(42, signal);
  const edited = await api.updateQuestion(42, { category: "graphics" });
  expect(edited.category).toBe("graphics");
  expect(edited.body).toBe(original.body);
  expect(edited.tags).toEqual(original.tags);
  expect(edited.lastActivityAt).toBe(original.lastActivityAt);
  const retitled = await api.updateQuestion(42, { title: "更新タイトル" });
  expect(retitled.updatedAt).toBe(retitled.lastActivityAt);
  expect(original.permissions.canClose).toBe(true);
  const closed = await api.closeQuestion(42);
  expect(closed.status).toBe("closed");
  expect(await api.closeQuestion(42)).toEqual(closed);
  const detail = await api.getQuestionDetail(42, signal);
  expect(detail.permissions.canClose).toBe(false);
  expect(closed.permissions).toEqual({ isAuthor: true, canClose: false });
  const answer = await api.createAnswer(42, "test");
  expect(answer.body).toBe("test");
  expect((await api.getQuestionDetail(42, signal)).status).toBe("closed");
});

test("回答を投稿・編集すると詳細と未回答件数に反映される", async () => {
  const created = await api.createAnswer(2, "回答");
  const edited = await api.updateAnswer(created.id, "変更");
  const detail = await api.getQuestionDetail(2, signal);
  expect(detail.answers[0]).toMatchObject({ ...edited, permissions: { isAuthor: true } });
  expect(detail.answerCount).toBe(1);
  expect(await api.getUnansweredCount(signal)).toBe(0);
});

test("API の入力エラー、権限エラー、未存在のメッセージを伝える", async () => {
  await expect(api.updateQuestion(42, {})).rejects.toThrow("入力内容");
  await expect(api.updateQuestion(42, { title: "" })).rejects.toThrow("入力内容");
  await expect(api.getQuestions({ tag: "a".repeat(33) }, signal)).rejects.toThrow("入力内容");
  await expect(api.getQuestions({ tag: "foo\u0085bar" }, signal)).rejects.toThrow("入力内容");
  await expect(api.closeQuestion(2)).rejects.toThrow("操作権限");
  await expect(api.getQuestionDetail(999, signal)).rejects.toThrow("投稿が見つかりません");
});

test("非 JSON のエラーはステータスを表示し、通信の中止も伝播する", async () => {
  server.use(
    http.get(`${api.apiBase}/api/questions`, () =>
      HttpResponse.text("bad gateway", { status: 502 }),
    ),
  );
  await expect(api.getQuestions({}, signal)).rejects.toThrow("502");
  await expect(api.getQuestions({}, AbortSignal.abort())).rejects.toMatchObject({
    name: "AbortError",
  });
});

test("質問を作成し、タグを独立して更新できる", async () => {
  const created = await api.createQuestion({
    title: "新規",
    category: "traP",
    body: "本文",
    tags: ["Vue"],
  });
  const updated = await api.replaceQuestionTags(created.id, ["TypeScript"]);
  expect(updated.lastActivityAt).toBe(created.lastActivityAt);
  expect((await api.getQuestionDetail(created.id, signal)).tags).toEqual(["TypeScript"]);
});

test("タグ補完は query の部分一致（大文字小文字無視）と limit を適用する", async () => {
  expect(await api.getTags({ query: "go" }, signal)).toEqual(["Go"]);
  expect(await api.getTags({ query: "  neo  " }, signal)).toEqual(["NeoShowcase"]);
  expect(await api.getTags({ query: "#Go" }, signal)).toEqual([]);
  expect(await api.getTags({ limit: 2 }, signal)).toHaveLength(2);
  await expect(api.getTags({ query: "   " }, signal)).rejects.toThrow("入力内容");
  await expect(api.getTags({ query: "a".repeat(33) }, signal)).rejects.toThrow("入力内容");
  await expect(api.getTags({ limit: 51 }, signal)).rejects.toThrow("入力内容");
});

test("全文検索は質問と複数の回答を横断し、タグと併用して質問単位で集計する", async () => {
  const query = { fullText: "neoshowcase　LOCALHOST  待受ポート", tag: "Go", pageSize: 1 };
  const result = await api.getQuestions(query, signal);
  expect(result.total).toBe(1);
  expect(result.items[0].id).toBe(42);
  expect((await api.getQuestions({ ...query, tag: "C++" }, signal)).total).toBe(0);
  expect((await api.getQuestions({ ...query, page: 2 }, signal)).items).toEqual([]);
});

test("受付中かつ未回答の件数は全体のバッジと一致し、回答ありの条件と独立する", async () => {
  const open = await api.getQuestions({ status: "open" }, signal);
  const unanswered = await api.getQuestions({ status: "open", unanswered: true }, signal);
  const answered = await api.getQuestions({ status: "open", unanswered: false }, signal);
  expect(unanswered.total).toBe(open.unansweredCount);
  expect(unanswered.items.every((q) => q.status === "open" && !q.answerCount)).toBe(true);
  expect(answered.total).toBe(open.total - unanswered.total);
  expect(answered.items.every((q) => q.status === "open" && q.answerCount > 0)).toBe(true);
});

test("更新順と回答数順はそれぞれ最終活動日時と回答数の降順になる", async () => {
  const { mockQuestions } = await import("../mocks/data/questions");
  mockQuestions[1].lastActivityAt = "2030-01-01T00:00:00Z";
  const updated = await api.getQuestions({ sort: "updated" }, signal);
  expect(updated.items[0].id).toBe(mockQuestions[1].id);
  const answers = await api.getQuestions({ sort: "answers" }, signal);
  const counts = answers.items.map((q) => q.answerCount);
  expect(counts).toEqual([...counts].sort((a, b) => b - a));
});

test("質問者（author）は traQ ID の完全一致で絞り込み、表示名や回答者のみは除外する", async () => {
  const matched = await api.getQuestions({ author: "Ayuto1123" }, signal);
  expect(matched.total).toBe(2);
  expect(matched.items.every((q) => q.author.traqId === "Ayuto1123")).toBe(true);
  expect((await api.getQuestions({ author: "ayuto1123" }, signal)).total).toBe(0);
  expect((await api.getQuestions({ author: "Ayuto" }, signal)).total).toBe(0);
  expect((await api.getQuestions({ author: "prime3372" }, signal)).total).toBe(0);
  await expect(api.getQuestions({ author: "@Ayuto1123" }, signal)).rejects.toThrow("入力内容");
  await expect(api.getQuestions({ author: "" }, signal)).rejects.toThrow("入力内容");
  await expect(api.getQuestions({ author: "a".repeat(33) }, signal)).rejects.toThrow("入力内容");
});
