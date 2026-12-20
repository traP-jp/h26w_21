import { HttpResponse, http } from "msw/http";
import { setupServer } from "msw/node";
import { afterAll, beforeAll, beforeEach, expect, test, vi } from "vite-plus/test";

const server = setupServer();
let api: typeof import("./api");
const signal = new AbortController().signal;
// モックの閲覧者（質問 42 の質問者）。
const viewerProfile = { displayName: "Ayuto", traqId: "Ayuto1123" };

async function expectApiError(promise: Promise<unknown>, status: number) {
  await expect(promise).rejects.toMatchObject({ name: "ApiError", status });
}

beforeAll(() => {
  vi.stubEnv("VITE_API_BASE", "http://localhost:8080/");
  server.listen({ onUnhandledFrame: "error" });
});

beforeEach(async () => {
  // openapi-fetch は生成時の fetch を使う。MSW 起動後に読み込み、各テストのデータも初期化する。
  vi.resetModules();
  api = await import("./api");
  const { questionHandlers } = await import("@/mocks/handlers/questions");
  const { questionDetailHandlers } = await import("@/mocks/handlers/questionDetail");
  const { fileHandlers } = await import("@/mocks/handlers/files");
  server.resetHandlers(...questionHandlers, ...questionDetailHandlers, ...fileHandlers);
});

afterAll(() => {
  server.close();
  vi.unstubAllEnvs();
});

test("カテゴリとタグを組み合わせて完全一致で絞り込み、未回答数は全体から集計する", async () => {
  const category = "study";
  expect(await api.getTags({}, signal)).toContain("C++");
  const page = await api.getQuestions({ category, tag: ["C++"] }, signal);
  expect(page.total).toBe(1);
  expect(page.items[0].category).toEqual(category);
  expect(page.items[0]).toHaveProperty("body");
  expect(page.items[0]).toHaveProperty("stamps");
  expect(page.unansweredCount).toBe(1);
  expect((await api.getQuestions({ tag: ["C"] }, signal)).items).toEqual([]);
});

test("複数のタグはすべてを持つ質問だけに絞り込み、重複は 1 つとして扱う", async () => {
  expect((await api.getQuestions({ tag: ["Go"] }, signal)).total).toBe(2);
  const both = await api.getQuestions({ tag: ["NeoShowcase", "Go"] }, signal);
  expect(both.items.map((q) => q.tags)).toEqual([["Go", "NeoShowcase"]]);
  expect((await api.getQuestions({ tag: ["Go", "Go"] }, signal)).total).toBe(2);
  expect((await api.getQuestions({ tag: ["Go", "C++"] }, signal)).items).toEqual([]);
  const tooMany = Array.from({ length: 51 }, (_, i) => `t${i}`);
  await expectApiError(api.getQuestions({ tag: tooMany }, signal), 400);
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
      stamps: [],
      interested,
      interestCount: interested ? 1 : 0,
      interestedMembers: interested ? [viewerProfile] : [],
      unreadCount: 0,
    });
  }
});

test("質問者には自動で「気になる」が付き、未読は他者の新しい回答だけを数える", async () => {
  const created = await api.createQuestion({ title: "質問", body: "本文", category: "other" });
  expect(created).toMatchObject({
    interested: true,
    interestCount: 1,
    interestedMembers: [viewerProfile],
    unreadCount: 0,
  });

  // 質問 1 は「気になる」を付けたまま、他者の回答 2 件が未読になっている。
  expect((await api.getQuestionDetail(1, signal)).unreadCount).toBe(2);
  await api.createAnswer(1, "自分の回答");
  expect((await api.getQuestionDetail(1, signal)).unreadCount).toBe(2);
  expect((await api.markQuestionRead(1)).unreadCount).toBe(0);
  expect((await api.getQuestionDetail(1, signal)).unreadCount).toBe(0);

  // 新しく付けた時点までの回答は既読。付けていない質問の既読化は何も変えない。
  expect((await api.markQuestionRead(4)).unreadCount).toBe(0);
  expect((await api.setQuestionInterest(4, true)).unreadCount).toBe(0);
  await expectApiError(api.markQuestionRead(999), 404);
});

test("気になる一覧は未読のある質問を先に並べ、未読の合計はページをまたいで数える", async () => {
  const ids = (page: { items: { id: number }[] }) => page.items.map((q) => q.id);
  const first = await api.getMyInterests({ pageSize: 1 }, signal);
  expect(ids(first)).toEqual([1]);
  expect(first).toMatchObject({ page: 1, pageSize: 1, total: 2, totalUnreadCount: 2 });
  expect(ids(await api.getMyInterests({ page: 2, pageSize: 1 }, signal))).toEqual([3]);
  expect((await api.getMyInterests({ page: 3 }, signal)).items).toEqual([]);

  // 作成した質問は自動で加わり、既読にした質問は未読のある質問より後ろに回る。
  const created = await api.createQuestion({ title: "質問", body: "本文", category: "other" });
  await api.markQuestionRead(1);
  const all = await api.getMyInterests({}, signal);
  expect(ids(all)).toEqual([created.id, 1, 3]);
  expect(all.totalUnreadCount).toBe(0);
  await api.createAnswer(3, "自分の回答");
  await api.setQuestionInterest(1, false);
  expect(ids(await api.getMyInterests({}, signal))).toEqual([3, created.id]);

  await expectApiError(api.getMyInterests({ pageSize: 101 }, signal), 400);
});

test("質問の変更は指定項目のみ。クローズ後に権限を再取得できる", async () => {
  const original = await api.getQuestionDetail(42, signal);
  expect(original.closedAt).toBeNull();
  const initiallyClosed = await api.getQuestionDetail(3, signal);
  expect(initiallyClosed.status).toBe("closed");
  expect(initiallyClosed.closedAt).toBeTypeOf("string");
  const edited = await api.updateQuestion(42, { category: "creation" });
  expect(edited.category).toBe("creation");
  expect(edited.body).toBe(original.body);
  expect(edited.tags).toEqual(original.tags);
  expect(edited.lastActivityAt).toBe(original.lastActivityAt);
  expect(edited.closedAt).toBeNull();
  const retitled = await api.updateQuestion(42, { title: "更新タイトル" });
  expect(retitled.updatedAt).toBe(retitled.lastActivityAt);
  expect(original.permissions.canClose).toBe(true);
  const closed = await api.closeQuestion(42);
  expect(closed.status).toBe("closed");
  expect(closed.closedAt).toBe(closed.updatedAt);
  expect(await api.closeQuestion(42)).toEqual(closed);
  const detail = await api.getQuestionDetail(42, signal);
  expect(detail.permissions.canClose).toBe(false);
  expect(detail.closedAt).toBe(closed.closedAt);
  expect(closed.permissions).toEqual({ isAuthor: true, canClose: false });
  const answer = await api.createAnswer(42, "test");
  expect(answer.body).toBe("test");
  const afterAnswer = await api.getQuestionDetail(42, signal);
  expect(afterAnswer.status).toBe("closed");
  expect(afterAnswer.closedAt).toBe(closed.closedAt);
});

test("回答を投稿・編集すると詳細と未回答件数に反映される", async () => {
  const created = await api.createAnswer(2, "回答");
  const edited = await api.updateAnswer(created.id, "変更");
  const detail = await api.getQuestionDetail(2, signal);
  expect(detail.answers[0]).toMatchObject({ ...edited, permissions: { isAuthor: true } });
  expect(detail.answerCount).toBe(1);
  expect((await api.getQuestions({ pageSize: 1 }, signal)).unansweredCount).toBe(0);
});

test("API の入力エラー、権限エラー、未存在のステータスとエラーメッセージを伝える", async () => {
  await expectApiError(api.updateQuestion(42, {}), 400);
  await expectApiError(api.updateQuestion(42, { title: "" }), 400);
  await expectApiError(api.getQuestions({ tag: ["a".repeat(33)] }, signal), 400);
  await expectApiError(api.getQuestions({ tag: ["foo\u0085bar"] }, signal), 400);
  await expectApiError(api.closeQuestion(2), 403);
  await expectApiError(api.getQuestionDetail(999, signal), 404);
});

test("API エラーはステータスとサーバーが返した message をそのまま伝える", async () => {
  server.use(
    http.get(`${api.apiBase}/api/questions`, () =>
      HttpResponse.json({ message: "Invalid query string" }, { status: 400 }),
    ),
  );
  await expect(api.getQuestions({}, signal)).rejects.toMatchObject({
    name: "ApiError",
    status: 400,
    message: "Invalid query string",
  });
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
    category: "relationship",
    body: "本文",
    tags: ["Vue"],
  });
  const updated = await api.replaceQuestionTags(created.id, ["TypeScript"]);
  expect(updated.lastActivityAt).toBe(created.lastActivityAt);
  expect((await api.getQuestionDetail(created.id, signal)).tags).toEqual(["TypeScript"]);
});

test("タグ補完は query の部分一致（大文字小文字・かな・全角半角無視）と limit を適用する", async () => {
  expect(await api.getTags({ query: "go" }, signal)).toEqual(["Go"]);
  expect(await api.getTags({ query: "Ｇｏ" }, signal)).toEqual(["Go"]);
  expect(await api.getTags({ query: "しぇーだー" }, signal)).toEqual(["シェーダー"]);
  expect(await api.getTags({ query: "  neo  " }, signal)).toEqual(["NeoShowcase"]);
  expect(await api.getTags({ query: "#Go" }, signal)).toEqual([]);
  expect(await api.getTags({ limit: 2 }, signal)).toHaveLength(2);
  await expectApiError(api.getTags({ query: "   " }, signal), 400);
  await expectApiError(api.getTags({ query: "a".repeat(33) }, signal), 400);
  await expectApiError(api.getTags({ limit: 51 }, signal), 400);
});

test("全文検索はいずれかの語を含む質問を返し、省略時は一致した語の種類数と出現回数で並べる", async () => {
  const ids = async (query: Parameters<typeof api.getQuestions>[0]) =>
    (await api.getQuestions(query, signal)).items.map((q) => q.id);
  // 42 は「ヘルスチェック」の出現回数が多いが、1 は 2 語とも含むので先に並ぶ。
  expect(await ids({ fullText: "エンドポイント ヘルスチェック" })).toEqual([1, 42]);
  // 語の種類数が同じなら、新着順では後になる 1 も出現回数の多さで 4 より先に並ぶ。
  expect(await ids({ fullText: "ヘルスチェック 木DP" })).toEqual([42, 1, 4]);
  expect(await ids({ fullText: "ヘルスチェック 木DP", sort: "newest" })).toEqual([42, 4, 1]);
});

test("全文検索は質問と複数の回答を横断し、タグと併用して質問単位で集計する", async () => {
  const query = { fullText: "neoshowcase　LOCALHOST  待受ポート", tag: ["Go"], pageSize: 1 };
  const result = await api.getQuestions(query, signal);
  expect(result.total).toBe(1);
  expect(result.items[0].id).toBe(42);
  expect(
    (await api.getQuestions({ fullText: "しぇーだー" }, signal)).items.map((q) => q.id),
  ).toEqual([2]);
  expect((await api.getQuestions({ ...query, tag: ["C++"] }, signal)).total).toBe(0);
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
  const { mockQuestions } = await import("@/mocks/data/questions");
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
  await expectApiError(api.getQuestions({ author: "@Ayuto1123" }, signal), 400);
  await expectApiError(api.getQuestions({ author: "" }, signal), 400);
  await expectApiError(api.getQuestions({ author: "a".repeat(33) }, signal), 400);
});

test("質問者補完は質問投稿者のみから traqId・displayName に部分一致し、かな・全角半角を吸収し濁点は区別する", async () => {
  const byId = await api.getAuthors({ query: "ayuto" }, signal);
  expect(byId).toEqual([{ traqId: "Ayuto1123", displayName: "Ayuto" }]);
  expect(await api.getAuthors({ query: "Ａｙｕｔｏ" }, signal)).toEqual([
    { traqId: "Ayuto1123", displayName: "Ayuto" },
  ]);
  expect(await api.getAuthors({ query: "\u0085Ayuto" }, signal)).toEqual([
    { traqId: "Ayuto1123", displayName: "Ayuto" },
  ]);
  const unicodeSpaceRes = await fetch(`${api.apiBase}/api/authors?query=%C2%85Ayuto`);
  expect(unicodeSpaceRes.status).toBe(200);
  expect(await unicodeSpaceRes.json()).toEqual({
    items: [{ traqId: "Ayuto1123", displayName: "Ayuto" }],
  });
  const byName = await api.getAuthors({ query: "きつね" }, signal);
  expect(byName).toEqual([{ traqId: "kitsne", displayName: "きつね" }]);
  expect(await api.getAuthors({ query: "キツネ" }, signal)).toEqual([
    { traqId: "kitsne", displayName: "きつね" },
  ]);
  // 濁点は区別する（あるご は あるこ でヒットしない）
  expect(await api.getAuthors({ query: "あるこ" }, signal)).toEqual([]);
  // 回答のみのユーザー prime3372 は含まれない
  expect(await api.getAuthors({ query: "prime" }, signal)).toEqual([]);
  await expectApiError(api.getAuthors({ query: "   " }, signal), 400);

  const badQueryRes = await fetch(`${api.apiBase}/api/authors?query=%FF`);
  expect(badQueryRes.status).toBe(400);
});

test("自分のプロフィールを取得し、表示名を更新すると過去の投稿にも反映される", async () => {
  expect(await api.getMe(signal)).toEqual({ traqId: "Ayuto1123", displayName: "Ayuto" });
  const updated = await api.updateMe("あゆと");
  expect(updated).toEqual({ traqId: "Ayuto1123", displayName: "あゆと" });
  expect(await api.getMe(signal)).toEqual({ traqId: "Ayuto1123", displayName: "あゆと" });
  const detail = await api.getQuestionDetail(42, signal);
  expect(detail.author.displayName).toBe("あゆと");
  await expectApiError(api.updateMe("   "), 400);
  await expectApiError(api.updateMe("a".repeat(33)), 400);

  const oversized = `${" ".repeat(1 << 20)}{"displayName":"Ayuto"}`;
  const oversizedRes = await fetch(`${api.apiBase}/api/me`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: oversized,
  });
  expect(oversizedRes.status).toBe(413);
});

test("質問者本人のみ回答にハートを付与・取消でき、同じスタンプを複数回付与できる", async () => {
  // 質問42は viewer が質問者
  const q42 = await api.getQuestionDetail(42, signal);
  const answerId = q42.answers[1].id;
  expect(await api.setAnswerHeart(answerId, true)).toMatchObject({ hearted: true });
  expect(await api.setAnswerHeart(answerId, true)).toMatchObject({ hearted: true });
  expect(await api.setAnswerHeart(answerId, false)).toMatchObject({ hearted: false });

  // 質問3は他人が質問者なのでハートは 403
  const q3 = await api.getQuestionDetail(3, signal);
  await expectApiError(api.setAnswerHeart(q3.answers[0].id, true), 403);

  // スタンプ付与・連続付与・取消・不正UUID・未存在回答
  const stampId = "A1B2C3D4-E5F6-4A7B-8C9D-0E1F2A3B4C5D";
  const added = await api.setAnswerStamp(answerId, stampId, true);
  expect(added.stamps).toHaveLength(1);
  expect(added.stamps[0]).toMatchObject({
    stampId: stampId.toLowerCase(),
    count: 1,
    stamped: true,
  });
  const dup = await api.setAnswerStamp(answerId, stampId, true);
  expect(dup.stamps[0]).toMatchObject({
    count: 2,
    members: [{ member: added.stamps[0].members[0].member, count: 2 }],
  });
  const removed = await api.setAnswerStamp(answerId, stampId, false);
  expect(removed.stamps).toEqual([]);
  await expectApiError(api.setAnswerStamp(answerId, "invalid-uuid", true), 400);
  await expectApiError(api.setAnswerStamp(999, "invalid-uuid", true), 400);
  await expectApiError(api.setAnswerStamp(999, "invalid-uuid", false), 400);
  await expectApiError(api.setAnswerStamp(999, stampId, true), 404);
  await expectApiError(api.setAnswerStamp(999, stampId, false), 404);
});

test("formatRelativeOrDate は24時間未満を相対時間、24時間以上を日付で返す", async () => {
  const { formatRelativeOrDate } = await import("./post");
  const base = Date.parse("2026-12-16T00:00:00Z");
  expect(formatRelativeOrDate("2026-12-15T23:59:40Z", base)).toBe("たった今");
  expect(formatRelativeOrDate("2026-12-15T23:15:00Z", base)).toBe("45分前");
  expect(formatRelativeOrDate("2026-12-15T22:00:00Z", base)).toBe("2時間前");
  expect(formatRelativeOrDate("2026-12-15T00:00:00Z", base)).toBe("2026/12/15");
});

test("一覧取得の失敗後は再試行でき、同時取得とキャッシュの通信をまとめる", async () => {
  let requests = 0;
  server.use(
    http.get("http://localhost:8080/api/stamps", () => {
      requests++;
      if (requests === 1) return new HttpResponse(null, { status: 404 });
      return HttpResponse.json({
        items: [{ id: "56bc4c03-1650-4c1a-8db3-879cf11c14be", name: "thumbsup" }],
      });
    }),
  );
  const { loadCatalog, catalog } = await import("./stamps");
  await expectApiError(loadCatalog(), 404);
  expect(catalog.value).toEqual([]);
  await Promise.all([loadCatalog(), loadCatalog()]);
  await loadCatalog();
  expect(requests).toBe(2);
  expect(catalog.value.map((s) => s.name)).toEqual(["thumbsup"]);
});

test("質問スタンプを連続付与しても部員の順序を保ち、取り消しで他の人の分を保持する", async () => {
  const before = (await api.getQuestionDetail(1, signal)).stamps![0];
  const id = before.stampId;
  const viewer = await api.getMe();
  await api.setQuestionStamp(1, id, true);
  const added = await api.setQuestionStamp(1, id, true);
  expect(added.stamps[0]).toMatchObject({
    count: before.count + 2,
    members: [...before.members, { member: viewer, count: 2 }],
    stamped: true,
  });
  const removed = await api.setQuestionStamp(1, id, false);
  expect(removed.stamps[0]).toEqual(before);
});

test("質問スタンプを詳細と一覧に反映し、連続付与と一括取り消しを処理する", async () => {
  const stamps = await api.getStamps();
  const id = stamps.find((s) => s.name === "heart")!.id;
  const before = await api.getQuestionDetail(42, signal);
  for (const [index, value] of [id.toUpperCase(), id].entries()) {
    const added = await api.setQuestionStamp(42, value, true);
    expect(added).toMatchObject({
      interested: before.interested,
      interestCount: before.interestCount,
      stamps: [{ stampId: id, count: index + 1, members: [{ count: index + 1 }], stamped: true }],
    });
  }
  const after = await api.getQuestionDetail(42, signal);
  expect(after.answers).toEqual(before.answers);
  expect(after.lastActivityAt).toEqual(before.lastActivityAt);
  const page = await api.getQuestions({}, signal);
  expect(page.items.find((q) => q.id === 42)?.stamps).toEqual(after.stamps);
  expect(after.stamps).toMatchObject([
    { stampId: id, count: 2, members: [{ count: 2 }], stamped: true },
  ]);
  expect((await api.setQuestionInterest(42, true)).stamps).toEqual(after.stamps);
  expect(await api.setQuestionStamp(42, id, false)).toEqual({
    interested: true,
    interestCount: 1,
    interestedMembers: [viewerProfile],
    unreadCount: 0,
    stamps: [],
  });
  expect(await api.setQuestionStamp(42, id, false)).toEqual({
    interested: true,
    interestCount: 1,
    interestedMembers: [viewerProfile],
    unreadCount: 0,
    stamps: [],
  });
  await expectApiError(api.setQuestionStamp(42, "invalid", true), 400);
  await expectApiError(api.setQuestionStamp(42, "ffffffff-ffff-ffff-ffff-ffffffffffff", true), 404);
});

test("本文プレビューは改行をまとめ、30文字を超えた場合だけピリオド3つで省略する", async () => {
  const prefix = "あ".repeat(28) + " 😀";
  const { bodyPreview } = await import("./question");
  expect(bodyPreview("あ".repeat(28) + "\n  😀続き")).toBe(prefix + "...");
  expect(bodyPreview(prefix)).toBe(prefix);
});
test("スタンプ検索では完全一致、前方一致、部分一致の順に並べる", async () => {
  const { matchStamps } = await import("./stamps");
  const stamps = await api.getStamps();
  expect(
    matchStamps(stamps, " HEART ")
      .slice(0, 2)
      .map((s) => s.name),
  ).toEqual(["heart", "heart_eyes"]);
  expect(matchStamps(stamps, "missing")).toEqual([]);
});

test("ベクトル検索と関連度順ソート、不正な併用を検証する", async () => {
  const result = await api.getQuestions({ vectorQuery: "ヘルスチェック" }, signal);
  expect(result.items[0]?.id).toBe(42);

  const byRelevance = await api.getQuestions(
    { vectorQuery: "ヘルスチェック", sort: "relevance", category: "programming" },
    signal,
  );
  expect(byRelevance.items[0]?.id).toBe(42);
  expect(byRelevance.items.every((q) => q.category === "programming")).toBe(true);

  await expectApiError(
    api.getQuestions({ fullText: "ヘルスチェック", vectorQuery: "ヘルスチェック" }, signal),
    400,
  );
  await expectApiError(api.getQuestions({ sort: "relevance" }, signal), 400);
});

test("ファイルをアップロードしてメタデータと本体を取得し、削除すると見つからなくなる", async () => {
  const file = new File(["hello"], "dir/メモ.txt", { type: "text/plain" });
  const meta = await api.uploadFile(file);
  expect(meta).toMatchObject({
    name: "メモ.txt",
    mime: "text/plain",
    size: 5,
    uploader: viewerProfile,
    permissions: { canDelete: true },
  });
  expect(await api.getFileMeta(meta.id.toUpperCase(), signal)).toEqual(meta);
  const content = await fetch(api.fileContentUrl(meta.id));
  expect(content.headers.get("Content-Type")).toBe("text/plain");
  expect(content.headers.get("Content-Disposition")).toContain("attachment");
  expect(await content.text()).toBe("hello");

  await api.deleteFile(meta.id);
  await expectApiError(api.getFileMeta(meta.id, signal), 404);
  await expectApiError(api.deleteFile(meta.id), 404);
  await expectApiError(api.uploadFile(new File([], "empty.txt")), 400);
  await expectApiError(api.getFileMeta("not-a-uuid", signal), 400);
});

test("質問 42 には最初からファイルが添付されている", async () => {
  const { attachedFileIds } = await import("./markdown");
  const { body } = await api.getQuestionDetail(42, signal);
  const ids = attachedFileIds(body);
  expect(ids).toHaveLength(2);
  const metas = await Promise.all(ids.map((id) => api.getFileMeta(id, signal)));
  expect(metas.map((meta) => meta.mime)).toEqual(["image/svg+xml", "text/plain"]);
});
