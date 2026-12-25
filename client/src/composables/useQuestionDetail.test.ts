import { HttpResponse, http } from "msw/http";
import { setupServer } from "msw/node";
import { afterAll, beforeAll, beforeEach, describe, expect, test, vi } from "vite-plus/test";
import { effectScope, nextTick, ref } from "vue";

import { viewer } from "@/mocks/data/questions";
import type { StampReaction } from "@/types/question";

const API_BASE = "http://localhost:8080";
const server = setupServer();

let useQuestionDetail: typeof import("./useQuestionDetail").useQuestionDetail;
let useMe: typeof import("./useMe").useMe;

function createDeferred() {
  let resolve!: () => void;
  const promise = new Promise<void>((res) => {
    resolve = res;
  });
  return { promise, resolve };
}

beforeAll(() => {
  vi.stubEnv("VITE_API_BASE", `${API_BASE}/`);
  server.listen({ onUnhandledFrame: "error" });
});

beforeEach(async () => {
  vi.resetModules();
  ({ useQuestionDetail } = await import("./useQuestionDetail"));
  ({ useMe } = await import("./useMe"));
  const { questionHandlers } = await import("@/mocks/handlers/questions");
  const { questionDetailHandlers } = await import("@/mocks/handlers/questionDetail");
  server.resetHandlers(...questionHandlers, ...questionDetailHandlers);
});

afterAll(() => {
  server.close();
  vi.unstubAllEnvs();
});

describe("useQuestionDetail", () => {
  test("質問のパレットで連続付与してから一括で取り消しても、回答のリアクションには影響しない", async () => {
    const scope = effectScope();
    try {
      const detail = scope.run(() => useQuestionDetail(() => 42))!;
      await vi.waitFor(() => expect(detail.question.value?.stamps).toEqual([]));
      const question = detail.question.value!;
      const reactions = question.answers.map((a) => a.reactions);
      const id = "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d";
      await Promise.all([
        detail.updateStamp(null, id, "add"),
        detail.updateStamp(null, id.toUpperCase(), "add"),
      ]);
      expect(question.stamps).toMatchObject([
        { stampId: id, stamped: true, count: 2, members: [{ member: viewer, count: 2 }] },
      ]);
      await Promise.all([
        detail.updateStamp(null, id, "add"),
        detail.updateStamp(null, id, "toggle"),
      ]);
      expect(question.stamps).toEqual([]);
      expect(question.answers.map((a) => a.reactions)).toEqual(reactions);
    } finally {
      scope.stop();
    }
  });

  test("回答のスタンプを押すと自分の分だけ一括で取り消し、次のクリックで1回追加する", async () => {
    const scope = effectScope();
    try {
      const detail = scope.run(() => useQuestionDetail(() => 42))!;
      await vi.waitFor(() => expect(detail.question.value?.answers.length).toBe(3));
      const answer = detail.question.value!.answers[0];
      const id = answer.reactions.stamps[0].stampId;
      const other = answer.reactions.stamps[1];
      const others = answer.reactions.stamps[0].members.filter(
        ({ member }) => member.traqId !== viewer.traqId,
      );
      await detail.updateStamp(answer.id, id, "add");
      expect(answer.reactions.stamps[0]).toMatchObject({
        count: 4,
        members: [{ member: viewer, count: 2 }, ...others],
      });
      await detail.updateStamp(answer.id, id, "toggle");
      expect(answer.reactions.stamps[0]).toMatchObject({
        count: 2,
        members: others,
        stamped: false,
      });
      await detail.updateStamp(answer.id, id, "toggle");
      expect(answer.reactions.stamps[0]).toMatchObject({
        count: 3,
        members: [...others, { member: viewer, count: 1 }],
        stamped: true,
      });
      expect(answer.reactions.stamps[1]).toEqual(other);
    } finally {
      scope.stop();
    }
  });

  test("パレットで初めて付けた直後のクリックは先行する追加を待って取り消す", async () => {
    const scope = effectScope();
    try {
      const detail = scope.run(() => useQuestionDetail(() => 42))!;
      await vi.waitFor(() => expect(detail.question.value?.stamps).toEqual([]));
      const id = "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d";
      await Promise.all([
        detail.updateStamp(null, id, "add"),
        detail.updateStamp(null, id, "toggle"),
      ]);
      expect(detail.question.value?.stamps).toEqual([]);
    } finally {
      scope.stop();
    }
  });

  test("stamps が省略された質問にはスタンプを送信しない", async () => {
    const scope = effectScope();
    try {
      const detail = scope.run(() => useQuestionDetail(() => 42))!;
      await vi.waitFor(() => expect(detail.question.value).toBeDefined());
      Reflect.deleteProperty(detail.question.value!, "stamps");
      const post = vi.fn(() => HttpResponse.json([]));
      server.use(http.post(`${API_BASE}/api/questions/42/stamps/:id`, post));
      await detail.updateStamp(null, "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d", "add");
      expect(post).not.toHaveBeenCalled();
    } finally {
      scope.stop();
    }
  });

  test("ハートとスタンプを連続操作しても回答単位で直列化され競合しない", async () => {
    const heartGate = createDeferred();
    let heartStarted = false;
    let stampRequested = false;
    let hearted = false;
    const stamps: StampReaction[] = [];

    const scope = effectScope();
    try {
      const detail = scope.run(() => useQuestionDetail(() => 42))!;
      await vi.waitFor(() => {
        expect(detail.question.value?.answers.length).toBe(3);
      });

      const answerId = detail.question.value!.answers[1].id;
      const stampId = "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d";

      server.use(
        http.post(`${API_BASE}/api/answers/${answerId}/heart`, async () => {
          heartStarted = true;
          await heartGate.promise;
          hearted = true;
          return HttpResponse.json({ hearted, stamps: [...stamps] });
        }),
        http.post(`${API_BASE}/api/answers/${answerId}/stamps/${stampId}`, () => {
          stampRequested = true;
          stamps.push({
            stampId,
            count: 1,
            members: [{ member: viewer, count: 1 }],
            stamped: true,
          });
          return HttpResponse.json({ hearted, stamps: [...stamps] });
        }),
      );

      const heartPromise = detail.toggleHeart(answerId);
      await vi.waitFor(() => {
        expect(heartStarted).toBe(true);
      });

      const stampPromise = detail.updateStamp(answerId, stampId, "add");
      await new Promise((resolve) => setTimeout(resolve, 20));
      expect(stampRequested).toBe(false);

      heartGate.resolve();
      await Promise.all([heartPromise, stampPromise]);

      const updated = detail.question.value!.answers[1].reactions;
      expect(updated.hearted).toBe(true);
      expect(updated.stamps.map((s) => s.stampId)).toEqual([stampId]);
    } finally {
      heartGate.resolve();
      scope.stop();
    }
  });

  test("異なる 2 種類のスタンプを連続操作しても直列化されて両方が反映される", async () => {
    const firstStampGate = createDeferred();
    let firstRequested = false;
    let secondRequested = false;
    const stamps: StampReaction[] = [];

    const scope = effectScope();
    try {
      const detail = scope.run(() => useQuestionDetail(() => 42))!;
      await vi.waitFor(() => {
        expect(detail.question.value?.answers.length).toBe(3);
      });

      const answerId = detail.question.value!.answers[1].id;
      const stamp1 = "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d";
      const stamp2 = "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e";

      server.use(
        http.post(`${API_BASE}/api/answers/${answerId}/stamps/${stamp1}`, async () => {
          firstRequested = true;
          await firstStampGate.promise;
          stamps.push({
            stampId: stamp1,
            count: 1,
            members: [{ member: viewer, count: 1 }],
            stamped: true,
          });
          return HttpResponse.json({ hearted: false, stamps: [...stamps] });
        }),
        http.post(`${API_BASE}/api/answers/${answerId}/stamps/${stamp2}`, () => {
          secondRequested = true;
          stamps.push({
            stampId: stamp2,
            count: 1,
            members: [{ member: viewer, count: 1 }],
            stamped: true,
          });
          return HttpResponse.json({ hearted: false, stamps: [...stamps] });
        }),
      );

      const p1 = detail.updateStamp(answerId, stamp1, "add");
      await vi.waitFor(() => {
        expect(firstRequested).toBe(true);
      });

      const p2 = detail.updateStamp(answerId, stamp2, "add");
      await new Promise((resolve) => setTimeout(resolve, 20));
      expect(secondRequested).toBe(false);

      firstStampGate.resolve();
      await Promise.all([p1, p2]);

      const updated = detail.question.value!.answers[1].reactions;
      expect(updated.stamps.map((s) => s.stampId)).toEqual([stamp1, stamp2]);
    } finally {
      firstStampGate.resolve();
      scope.stop();
    }
  });

  test("先行するリアクションが失敗しても後続のリアクションが実行される", async () => {
    const heartGate = createDeferred();
    let heartStarted = false;

    const scope = effectScope();
    try {
      const detail = scope.run(() => useQuestionDetail(() => 42))!;
      await vi.waitFor(() => {
        expect(detail.question.value?.answers.length).toBe(3);
      });

      const answerId = detail.question.value!.answers[1].id;
      const stampId = "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d";

      server.use(
        http.post(`${API_BASE}/api/answers/${answerId}/heart`, async () => {
          heartStarted = true;
          await heartGate.promise;
          return HttpResponse.json({ message: "Internal Server Error" }, { status: 500 });
        }),
      );

      const heartPromise = detail.toggleHeart(answerId);
      await vi.waitFor(() => {
        expect(heartStarted).toBe(true);
      });
      const stampPromise = detail.updateStamp(answerId, stampId, "add");

      heartGate.resolve();
      await Promise.all([heartPromise, stampPromise]);

      const updated = detail.question.value!.answers[1].reactions;
      expect(updated.hearted).toBe(false);
      expect(updated.stamps.map((s) => s.stampId)).toEqual([stampId]);
      expect(detail.actionError.value).toBe("Internal Server Error");
    } finally {
      heartGate.resolve();
      scope.stop();
    }
  });

  test("表示名を変更すると再取得なしで表示中の自分の質問・回答に即座に反映される", async () => {
    let detailFetchCount = 0;
    server.use(
      http.get(`${API_BASE}/api/questions/42`, () => {
        detailFetchCount += 1;
      }),
    );

    const scope = effectScope();
    try {
      const meStore = useMe();
      await meStore.loadMe();
      const detail = scope.run(() => useQuestionDetail(() => 42))!;

      await vi.waitFor(() => {
        expect(detail.question.value?.answers.length).toBe(3);
      });
      expect(detailFetchCount).toBe(1);
      expect(detail.question.value?.author.displayName).toBe("Ayuto");
      expect(detail.question.value?.answers[2].author.displayName).toBe("Ayuto");
      expect(detail.question.value?.answers[0].author.displayName).toBe("prime");

      await meStore.updateDisplayName("あゆと");
      await nextTick();

      expect(detailFetchCount).toBe(1);
      expect(detail.question.value?.author.displayName).toBe("あゆと");
      expect(detail.question.value?.answers[2].author.displayName).toBe("あゆと");
      expect(detail.question.value?.answers[0].author.displayName).toBe("prime");
    } finally {
      scope.stop();
    }
  });

  test("画面遷移しても待機中のリアクションリクエストは取り消されず送信される", async () => {
    const heartGate = createDeferred();
    let heartStarted = false;
    let stampRequested = false;

    const scope = effectScope();
    try {
      const currentId = ref(42);
      const detail = scope.run(() => useQuestionDetail(() => currentId.value))!;
      await vi.waitFor(() => {
        expect(detail.question.value?.id).toBe(42);
        expect(detail.question.value?.answers.length).toBe(3);
      });

      const answerId = detail.question.value!.answers[1].id;
      const stampId = "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d";

      server.use(
        http.post(`${API_BASE}/api/answers/${answerId}/heart`, async () => {
          heartStarted = true;
          await heartGate.promise;
        }),
        http.post(`${API_BASE}/api/answers/${answerId}/stamps/${stampId}`, () => {
          stampRequested = true;
        }),
      );

      const heartPromise = detail.toggleHeart(answerId);
      await vi.waitFor(() => {
        expect(heartStarted).toBe(true);
      });

      const stampPromise = detail.updateStamp(answerId, stampId, "add");
      currentId.value = 1;
      await vi.waitFor(() => {
        expect(detail.question.value?.id).toBe(1);
      });
      expect(stampRequested).toBe(false);

      heartGate.resolve();
      await Promise.all([heartPromise, stampPromise]);

      expect(stampRequested).toBe(true);
      expect(detail.question.value?.id).toBe(1);
      expect(detail.actionError.value).toBe("");

      currentId.value = 42;
      await vi.waitFor(() => {
        expect(detail.question.value?.id).toBe(42);
      });
      const updated = detail.question.value!.answers[1].reactions;
      expect(updated.hearted).toBe(true);
      expect(updated.stamps.map((s) => s.stampId)).toEqual([stampId]);
    } finally {
      heartGate.resolve();
      scope.stop();
    }
  });

  test("別タブ等で表示名が更新された場合、キャッシュ済み me で最新の詳細レスポンスを上書きしない", async () => {
    const scope = effectScope();
    try {
      const meStore = useMe();
      await meStore.loadMe();
      expect(meStore.me.value?.displayName).toBe("Ayuto");

      const patchRes = await fetch(`${API_BASE}/api/me`, {
        method: "PATCH",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ displayName: "別タブで更新" }),
      });
      expect(patchRes.status).toBe(200);

      const detail = scope.run(() => useQuestionDetail(() => 42))!;
      await vi.waitFor(() => {
        expect(detail.question.value?.answers.length).toBe(3);
      });

      expect(detail.question.value?.author.displayName).toBe("別タブで更新");
      expect(detail.question.value?.answers[2].author.displayName).toBe("別タブで更新");
    } finally {
      scope.stop();
    }
  });

  test("未読がある質問を開くと既読にし、未読がなければ既読化を送らない", async () => {
    const readIds: string[] = [];
    server.events.on("request:start", ({ request }) => {
      const match = new URL(request.url).pathname.match(/^\/api\/questions\/(\d+)\/read$/);
      if (request.method === "POST" && match) readIds.push(match[1]);
    });
    const scope = effectScope();
    try {
      // 質問 1 は「気になる」を付けたまま、他者の回答 2 件が未読になっている。
      const unread = scope.run(() => useQuestionDetail(() => 1))!;
      await vi.waitFor(() => expect(unread.question.value?.unreadCount).toBe(0));
      expect(readIds).toEqual(["1"]);

      const read = scope.run(() => useQuestionDetail(() => 42))!;
      await vi.waitFor(() => expect(read.question.value).toBeDefined());
      expect(readIds).toEqual(["1"]);
    } finally {
      scope.stop();
      server.events.removeAllListeners();
    }
  });

  test("お礼のコメントを回答として投稿してから閉じ、閉じるのに失敗しても再試行でコメントを二重に投稿しない", async () => {
    let failClose = true;
    let answerPosts = 0;
    server.events.on("request:start", ({ request }) => {
      if (request.method === "POST" && request.url.endsWith("/api/questions/42/answers"))
        answerPosts++;
    });
    server.use(
      http.post(`${API_BASE}/api/questions/42/close`, () =>
        failClose ? HttpResponse.json({ message: "一時的なエラー" }, { status: 500 }) : undefined,
      ),
    );
    const scope = effectScope();
    try {
      const detail = scope.run(() => useQuestionDetail(() => 42))!;
      await vi.waitFor(() => expect(detail.question.value?.answers).toHaveLength(3));

      expect(await detail.close("ありがとうございました！")).toBe(false);
      expect(detail.closeError.value).toContain("お礼のコメントは投稿しましたが");
      await vi.waitFor(() => expect(detail.isLoading.value).toBe(false));

      failClose = false;
      expect(await detail.close("ありがとうございました！")).toBe(true);
      const question = detail.question.value!;
      expect(question.status).toBe("closed");
      expect(question.permissions.canClose).toBe(false);
      await vi.waitFor(() =>
        expect(question.answers.at(-1)?.body).toBe("ありがとうございました！"),
      );
      expect(answerPosts).toBe(1);
    } finally {
      scope.stop();
      server.events.removeAllListeners();
    }
  });

  test.each([
    ["空文字列", ""],
    ["空白のみ", "   \n\t "],
  ])("お礼のコメントが%sのときは回答を投稿せずに質問を閉じる", async (_label, thanks) => {
    let answerPosts = 0;
    server.events.on("request:start", ({ request }) => {
      if (request.method === "POST" && request.url.endsWith("/api/questions/42/answers"))
        answerPosts++;
    });
    const scope = effectScope();
    try {
      const detail = scope.run(() => useQuestionDetail(() => 42))!;
      await vi.waitFor(() => expect(detail.question.value?.answers).toHaveLength(3));

      expect(await detail.close(thanks)).toBe(true);
      const question = detail.question.value!;
      expect(question.status).toBe("closed");
      expect(question.permissions.canClose).toBe(false);
      expect(question.answers).toHaveLength(3);
      expect(answerPosts).toBe(0);
    } finally {
      scope.stop();
      server.events.removeAllListeners();
    }
  });

  test("お礼のコメントなしで閉じるのに失敗しても投稿済みメッセージを出さない", async () => {
    server.use(
      http.post(`${API_BASE}/api/questions/42/close`, () =>
        HttpResponse.json({ message: "一時的なエラー" }, { status: 500 }),
      ),
    );
    const scope = effectScope();
    try {
      const detail = scope.run(() => useQuestionDetail(() => 42))!;
      await vi.waitFor(() => expect(detail.question.value?.answers).toHaveLength(3));

      expect(await detail.close("")).toBe(false);
      expect(detail.closeError.value).toBe("一時的なエラー");
      expect(detail.closeError.value).not.toContain("お礼のコメントは投稿しましたが");
    } finally {
      scope.stop();
    }
  });
});
