import { HttpResponse, http } from "msw/http";
import { setupServer } from "msw/node";
import { afterAll, beforeAll, beforeEach, describe, expect, test, vi } from "vite-plus/test";
import { effectScope, nextTick, ref } from "vue";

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
  const { questionHandlers } = await import("../mocks/handlers/questions");
  const { questionDetailHandlers } = await import("../mocks/handlers/questionDetail");
  server.resetHandlers(...questionHandlers, ...questionDetailHandlers);
});

afterAll(() => {
  server.close();
  vi.unstubAllEnvs();
});

describe("useQuestionDetail", () => {
  test("質問スタンプの連打をまとめ、回答のリアクションには影響しない", async () => {
    const scope = effectScope();
    try {
      const detail = scope.run(() => useQuestionDetail(() => 42))!;
      await vi.waitFor(() => expect(detail.question.value?.stamps).toEqual([]));
      const question = detail.question.value!;
      const reactions = question.answers.map((a) => a.reactions);
      const id = "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d";
      const post = vi.fn(() =>
        HttpResponse.json({
          interested: false,
          interestCount: 0,
          stamps: [{ stampId: id, stamped: true, count: 1, createdAt: new Date().toISOString() }],
        }),
      );
      server.use(http.post(`${API_BASE}/api/questions/42/stamps/:id`, post));
      await Promise.all([detail.toggleStamp(null, id), detail.toggleStamp(null, id.toUpperCase())]);
      expect(post).toHaveBeenCalledTimes(1);
      expect(question.stamps).toMatchObject([{ stampId: id, stamped: true, count: 1 }]);
      await detail.toggleStamp(null, id);
      expect(question.stamps).toEqual([]);
      expect(question.answers.map((a) => a.reactions)).toEqual(reactions);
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
      await detail.toggleStamp(null, "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d");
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
    const stamps: Array<{ stampId: string; count: number; stamped: boolean; createdAt: string }> =
      [];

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
            stamped: true,
            createdAt: "2026-12-16T00:00:00.000000Z",
          });
          return HttpResponse.json({ hearted, stamps: [...stamps] });
        }),
      );

      const heartPromise = detail.toggleHeart(answerId);
      await vi.waitFor(() => {
        expect(heartStarted).toBe(true);
      });

      const stampPromise = detail.toggleStamp(answerId, stampId);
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
    const stamps: Array<{ stampId: string; count: number; stamped: boolean; createdAt: string }> =
      [];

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
            stamped: true,
            createdAt: "2026-12-16T00:00:00.000000Z",
          });
          return HttpResponse.json({ hearted: false, stamps: [...stamps] });
        }),
        http.post(`${API_BASE}/api/answers/${answerId}/stamps/${stamp2}`, () => {
          secondRequested = true;
          stamps.push({
            stampId: stamp2,
            count: 1,
            stamped: true,
            createdAt: "2026-12-16T00:00:01.000000Z",
          });
          return HttpResponse.json({ hearted: false, stamps: [...stamps] });
        }),
      );

      const p1 = detail.toggleStamp(answerId, stamp1);
      await vi.waitFor(() => {
        expect(firstRequested).toBe(true);
      });

      const p2 = detail.toggleStamp(answerId, stamp2);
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
      const stampPromise = detail.toggleStamp(answerId, stampId);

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

      const stampPromise = detail.toggleStamp(answerId, stampId);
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
});
