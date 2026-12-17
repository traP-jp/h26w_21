import { HttpResponse, http } from "msw/http";
import { setupServer } from "msw/node";
import { afterAll, beforeAll, beforeEach, describe, expect, test, vi } from "vite-plus/test";
import { effectScope, nextTick, ref } from "vue";

const API_BASE = "http://localhost:8080";
const server = setupServer();

let useTagInputSuggestions: typeof import("./useTagSuggestions").useTagInputSuggestions;

beforeAll(() => {
  vi.stubEnv("VITE_API_BASE", `${API_BASE}/`);
  server.listen({ onUnhandledFrame: "error" });
});

beforeEach(async () => {
  vi.resetModules();
  ({ useTagInputSuggestions } = await import("./useTagSuggestions"));
  const { questionHandlers } = await import("../mocks/handlers/questions");
  server.resetHandlers(...questionHandlers);
});

afterAll(() => {
  server.close();
  vi.unstubAllEnvs();
});

describe("useTagInputSuggestions", () => {
  test("既存タグを返し、完全一致しない新規タグや大文字小文字違いを新規として判定する", async () => {
    const scope = effectScope();
    try {
      const search = ref("");
      const result = scope.run(() =>
        useTagInputSuggestions(() => search.value, { debounceMs: 0 }),
      )!;

      await vi.waitFor(() => {
        expect(result.existingTags.value).not.toBeNull();
      });

      expect(result.suggestions.value).toEqual(
        expect.arrayContaining(["C++", "Go", "NeoShowcase", "traQ", "DP", "シェーダー"]),
      );
      expect(result.isNewTag("C++")).toBe(false);
      expect(result.isNewTag("Go")).toBe(false);
      expect(result.isNewTag("Rust")).toBe(true);
      expect(result.isNewTag("go")).toBe(true);

      search.value = "go";
      await vi.waitFor(() => {
        expect(result.suggestions.value).toEqual(["Go"]);
      });

      expect(result.isNewTag("go")).toBe(true);
      expect(result.isNewTag("Go")).toBe(false);
    } finally {
      scope.stop();
    }
  });

  test("一覧取得後は入力直後に候補を返し、10件を超えても完全一致を優先する", async () => {
    const scope = effectScope();
    const items = [...Array.from({ length: 12 }, (_, i) => i + "Go"), "Go", "シェーダー"];
    server.use(http.get(`${API_BASE}/api/tags`, () => HttpResponse.json({ items })));
    try {
      const search = ref("");
      const result = scope.run(() => useTagInputSuggestions(() => search.value))!;
      await vi.waitFor(() => expect(result.existingTags.value).not.toBeNull());
      search.value = "#Go";
      expect(result.suggestions.value).toHaveLength(10);
      expect(result.suggestions.value[0]).toBe("Go");
      search.value = "しぇ";
      expect(result.suggestions.value).toEqual(["シェーダー"]);
    } finally {
      scope.stop();
    }
  });

  test("初期カタログの読み込み完了前は isNewTag が false を返す", async () => {
    let resolveFetch!: () => void;
    const gate = new Promise<void>((resolve) => {
      resolveFetch = resolve;
    });

    server.use(
      http.get(`${API_BASE}/api/tags`, async () => {
        await gate;
        return HttpResponse.json({ items: ["C++", "Go"] });
      }),
    );

    const scope = effectScope();
    try {
      const search = ref("");
      const result = scope.run(() => useTagInputSuggestions(() => search.value))!;

      expect(result.existingTags.value).toBeNull();
      expect(result.isNewTag("Rust")).toBe(false);
      expect(result.isNewTag("C++")).toBe(false);

      resolveFetch();
      await vi.waitFor(() => {
        expect(result.existingTags.value).not.toBeNull();
      });

      expect(result.isNewTag("Rust")).toBe(true);
      expect(result.isNewTag("C++")).toBe(false);
    } finally {
      resolveFetch();
      scope.stop();
    }
  });

  test("初期カタログ取得中に文字入力してもカタログ取得が中断されない", async () => {
    let resolveCatalog!: () => void;
    const catalogGate = new Promise<void>((resolve) => {
      resolveCatalog = resolve;
    });
    let catalogSignal: AbortSignal | undefined;
    let catalogRequested = false;

    server.use(
      http.get(`${API_BASE}/api/tags`, async ({ request }) => {
        const query = new URL(request.url).searchParams.get("query");
        if (query === null) {
          catalogRequested = true;
          catalogSignal = request.signal;
          await catalogGate;
          return HttpResponse.json({ items: ["C++", "Go"] });
        }
        return HttpResponse.json({ items: ["Go"] });
      }),
    );

    const scope = effectScope();
    try {
      const search = ref("");
      const result = scope.run(() =>
        useTagInputSuggestions(() => search.value, { debounceMs: 0 }),
      )!;

      await vi.waitFor(() => {
        expect(catalogRequested).toBe(true);
      });

      search.value = "go";
      await nextTick();
      await vi.waitFor(() => {
        expect(result.suggestions.value).toEqual(["Go"]);
      });

      expect(catalogSignal?.aborted).toBe(false);

      resolveCatalog();
      await vi.waitFor(() => {
        expect(result.existingTags.value).not.toBeNull();
      });

      expect(result.existingTags.value).toEqual(new Set(["C++", "Go"]));
      expect(result.isNewTag("C++")).toBe(false);
      expect(result.isNewTag("Rust")).toBe(true);
    } finally {
      resolveCatalog();
      scope.stop();
    }
  });

  test("enabled を false から true に切り替えるとカタログを再取得する", async () => {
    const serverTags = ["C++", "Go"];
    server.use(
      http.get(`${API_BASE}/api/tags`, () => {
        return HttpResponse.json({ items: [...serverTags] });
      }),
    );

    const scope = effectScope();
    try {
      const search = ref("");
      const enabled = ref(true);
      const result = scope.run(() =>
        useTagInputSuggestions(() => search.value, {
          enabled: () => enabled.value,
          debounceMs: 0,
        }),
      )!;

      await vi.waitFor(() => {
        expect(result.existingTags.value).not.toBeNull();
      });
      expect(result.isNewTag("Rust")).toBe(true);

      enabled.value = false;
      await nextTick();
      serverTags.push("Rust");
      enabled.value = true;

      await vi.waitFor(() => {
        expect(result.existingTags.value?.has("Rust")).toBe(true);
      });
      expect(result.isNewTag("Rust")).toBe(false);
    } finally {
      scope.stop();
    }
  });

  test("GET /api/tags がエラーを返した場合は安全のため isNewTag が false を返す", async () => {
    let failed = false;
    server.use(
      http.get(`${API_BASE}/api/tags`, () => {
        failed = true;
        return HttpResponse.json({ message: "Internal Server Error" }, { status: 500 });
      }),
    );

    const scope = effectScope();
    try {
      const search = ref("");
      const result = scope.run(() => useTagInputSuggestions(() => search.value))!;

      await vi.waitFor(() => {
        expect(failed).toBe(true);
      });
      await new Promise((resolve) => setTimeout(resolve, 20));

      expect(result.existingTags.value).toBeNull();
      expect(result.suggestions.value).toEqual([]);
      expect(result.isNewTag("Rust")).toBe(false);
    } finally {
      scope.stop();
    }
  });
});
