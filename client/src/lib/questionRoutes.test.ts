import { describe, expect, test } from "vite-plus/test";

import { MAX_SEARCH_LENGTH, MAX_TAG_LENGTH } from "./question";
import { parseQuestionSearchQuery } from "./questionRoutes";

describe("parseQuestionSearchQuery", () => {
  test("有効なクエリを正規化して返す", () => {
    expect(
      parseQuestionSearchQuery({
        category: "algorithm",
        tag: " #C++ ",
        author: " @alice_1 ",
        fullText: "  グラフ探索 について  ",
      }),
    ).toEqual({
      category: "algorithm",
      tag: "C++",
      author: "alice_1",
      fullText: "グラフ探索 について",
    });
  });

  test("不正または空のクエリを除外する", () => {
    expect(
      parseQuestionSearchQuery({
        category: "unknown",
        tag: "###",
        author: "alice!",
        fullText: "   ",
      }),
    ).toEqual({
      category: undefined,
      tag: undefined,
      author: undefined,
      fullText: undefined,
    });

    expect(
      parseQuestionSearchQuery({
        category: ["algorithm", "CTF"],
        tag: ["a", "b"],
        author: ["alice"],
        fullText: ["hello"],
      }),
    ).toEqual({
      category: undefined,
      tag: undefined,
      author: undefined,
      fullText: undefined,
    });
  });

  test("長さ上限と改行の境界を検証する", () => {
    expect(
      parseQuestionSearchQuery({
        tag: "a\nb",
        author: "a".repeat(33),
        fullText: "あ".repeat(MAX_SEARCH_LENGTH + 1),
      }),
    ).toEqual({
      category: undefined,
      tag: undefined,
      author: undefined,
      fullText: undefined,
    });

    expect(
      parseQuestionSearchQuery({
        tag: "a".repeat(MAX_TAG_LENGTH + 1),
        fullText: "あ".repeat(MAX_SEARCH_LENGTH),
      }),
    ).toEqual({
      category: undefined,
      tag: undefined,
      author: undefined,
      fullText: "あ".repeat(MAX_SEARCH_LENGTH),
    });
  });
});
