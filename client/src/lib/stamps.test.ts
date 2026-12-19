import { afterEach, describe, expect, test } from "vite-plus/test";

import { catalog, splitStamps } from "./stamps";

const thanks = { id: "11111111-1111-4111-8111-111111111111", name: "thanks-nya" };

afterEach(() => {
  catalog.value = [];
});

describe("splitStamps", () => {
  test("一覧にあるスタンプだけを切り出し、無い名前は文字のまま残す", () => {
    catalog.value = [thanks];
    expect(splitStamps("ありがとう :thanks-nya: と :unknown: です")).toEqual([
      { text: "ありがとう " },
      { stamp: thanks },
      { text: " と :unknown: です" },
    ]);
  });

  test("一覧が空なら全体を1つの文字列として返す", () => {
    expect(splitStamps("自己解決しました :itsumo-sumanai-nya:")).toEqual([
      { text: "自己解決しました :itsumo-sumanai-nya:" },
    ]);
  });
});
