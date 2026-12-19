import { describe, expect, test } from "vite-plus/test";
import { parseQuery, stringifyQuery, type LocationQuery } from "vue-router";

import { MAX_SEARCH_LENGTH, MAX_TAG_COUNT, MAX_TAG_LENGTH } from "./question";
import {
  migrateQuestionSearch,
  parseQuestionSearchQuery,
  updateQuestionSearch,
  withQuestionTags,
} from "./questionRoutes";

describe("parseQuestionSearchQuery", () => {
  test("有効なクエリを正規化して返す", () => {
    expect(
      parseQuestionSearchQuery({
        category: "study",
        tag: " #C++ ",
        author: " @alice_1 ",
        query: "  グラフ探索 について  ",
      }),
    ).toEqual({
      mode: "lexical",
      sort: "relevance",
      category: "study",
      tags: ["C++"],
      author: "alice_1",
      query: "グラフ探索 について",
    });

    expect(
      parseQuestionSearchQuery({
        query: "  コンテナの構築方法  ",
        mode: "vector",
        sort: "relevance",
      }),
    ).toEqual({
      mode: "vector",
      sort: "relevance",
      category: undefined,
      tags: [],
      author: undefined,
      query: "コンテナの構築方法",
    });
  });

  test("不正または空のクエリを除外する", () => {
    expect(
      parseQuestionSearchQuery({
        category: "unknown",
        tag: "###",
        author: "alice!",
        query: "   ",
      }),
    ).toEqual({
      mode: "lexical",
      sort: "updated",
      category: undefined,
      tags: [],
      author: undefined,
      query: undefined,
    });

    expect(
      parseQuestionSearchQuery({
        category: ["study", "other"],
        tag: ["a", "b"],
        author: ["alice"],
        query: ["hello"],
      }),
    ).toEqual({
      mode: "lexical",
      sort: "updated",
      category: undefined,
      tags: ["a", "b"],
      author: undefined,
      query: undefined,
    });
  });

  test("長さ上限と改行の境界を検証する", () => {
    expect(
      parseQuestionSearchQuery({
        tag: "a\nb",
        author: "a".repeat(33),
        query: "あ".repeat(MAX_SEARCH_LENGTH + 1),
      }),
    ).toEqual({
      mode: "lexical",
      sort: "updated",
      category: undefined,
      tags: [],
      author: undefined,
      query: undefined,
    });

    expect(
      parseQuestionSearchQuery({
        tag: "a".repeat(MAX_TAG_LENGTH + 1),
        query: "あ".repeat(MAX_SEARCH_LENGTH),
      }),
    ).toEqual({
      mode: "lexical",
      sort: "relevance",
      category: undefined,
      tags: [],
      author: undefined,
      query: "あ".repeat(MAX_SEARCH_LENGTH),
    });
  });
});

test("タグは複数を正規化して受け取り、不正なものと重複を除いて上限までにする", () => {
  const tag = [
    " #Go ",
    "Go",
    "###",
    "a\nb",
    "#C++",
    ...Array.from({ length: 60 }, (_, i) => `t${i}`),
  ];
  const { tags } = parseQuestionSearchQuery({ tag });
  expect(tags.slice(0, 3)).toEqual(["Go", "C++", "t0"]);
  expect(tags).toHaveLength(MAX_TAG_COUNT);
  expect(withQuestionTags({ tag: "Go", sort: "newest" }, [])).toEqual({
    sort: "newest",
    tag: undefined,
  });
  expect(stringifyQuery(withQuestionTags({}, ["Go", "C++"]))).toBe("tag=Go&tag=C%2B%2B");
});

describe("updateQuestionSearch", () => {
  const filters = { tag: "Go", author: "alice", category: "programming", tab: "open" };
  function url(current: LocationQuery, changes: Parameters<typeof updateQuestionSearch>[1]) {
    return parseQuery(stringifyQuery(updateQuestionSearch(current, changes)));
  }

  test.each(["updated", "newest", "interest", "answers"] as const)(
    "%s と検索語と絞り込みを維持して方式だけを切り替える",
    (sort) => {
      const lexical = url(filters, { query: "C++ 入門", sort });
      const vector = url(lexical, { mode: "vector" });
      expect(lexical).toMatchObject({ ...filters, query: "C++ 入門", mode: "lexical" });
      expect(vector).toEqual({ ...lexical, mode: "vector" });
      expect(parseQuestionSearchQuery(vector).sort).toBe(sort);
      expect(url(vector, { mode: "lexical" })).toEqual(lexical);
    },
  );

  test("入力前に選んだ方式を維持し、検索順序にかかわらず同じ URL になる", () => {
    const first = url({}, { mode: "vector" });
    expect(first).toEqual({ mode: "vector" });
    const vector = url(first, { query: "Vue" });
    expect(stringifyQuery(vector)).toBe("query=Vue&mode=vector");
    expect(url(url({}, { query: "Vue" }), { mode: "vector" })).toEqual(vector);
    expect(parseQuestionSearchQuery(vector).sort).toBe("relevance");
  });

  test("検索語があれば方式によらず関連度順を既定にし、検索語がなければ最終更新順に戻す", () => {
    const lexical = url({}, { query: "abc" });
    expect(lexical).toEqual({ mode: "lexical", query: "abc" });
    expect(parseQuestionSearchQuery(lexical).sort).toBe("relevance");
    expect(url(lexical, { mode: "vector" })).toEqual({ mode: "vector", query: "abc" });
    expect(url(lexical, { sort: "updated" })).toEqual({ ...lexical, sort: "updated" });
    expect(url(lexical, { query: "  " })).toEqual({ mode: "lexical" });
    expect(url({ sort: "relevance" }, { query: "  " })).toEqual({ mode: "lexical" });
    expect(parseQuestionSearchQuery({ mode: "invalid", sort: "relevance" })).toMatchObject({
      mode: "lexical",
      sort: "updated",
    });
  });
});

describe("migrateQuestionSearch", () => {
  test.each([
    ["fullText=Vue&tag=Go", "query=Vue&mode=lexical&tag=Go"],
    ["vectorQuery=Vue", "query=Vue&mode=vector"],
    ["vectorQuery=Vue&sort=updated", "query=Vue&mode=vector&sort=updated"],
    ["vectorQuery=Vue&sort=answers", "query=Vue&mode=vector&sort=answers"],
    ["fullText=Vue&vectorQuery=Go", "query=Vue&mode=lexical"],
    ["query=Vue&mode=vector&fullText=Go", "query=Vue&mode=vector"],
    ["vectorQuery=%20", ""],
  ])("旧URL %s を一度だけ変換する", (from, to) => {
    const migrated = migrateQuestionSearch(parseQuery(from));
    expect(migrated).toBeDefined();
    const result = parseQuery(stringifyQuery(migrated ?? {}));
    expect(result).toEqual(parseQuery(to));
    expect(migrateQuestionSearch(result)).toBeUndefined();
  });
});
