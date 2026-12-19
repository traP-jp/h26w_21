import { expect, test } from "vite-plus/test";

import { bodyPreview, moveTagSelection, tagChoices } from "./question";

test("既存の候補の後に新規追加を並べ、既に選択したタグは除く", () => {
  expect(tagChoices(["Vue", "Vue.js", "Vue Router"], ["Vue.js"], "vue")).toEqual({
    items: ["Vue", "Vue Router", "vue"],
    creation: "vue",
  });
  expect(tagChoices(["Vue"], [], "Vue")).toEqual({ items: ["Vue"] });
  expect(tagChoices(["Vue"], ["Vue"], "Vue")).toEqual({ items: [] });
  expect(tagChoices([], [], "Rust")).toEqual({ items: ["Rust"], creation: "Rust" });
});

test("Tab と矢印で新規追加行を含めて前後に移動し、端で折り返す", () => {
  expect(moveTagSelection("Tab", false, 0, 3)).toBe(1);
  expect(moveTagSelection("Tab", true, 0, 3)).toBe(2);
  expect(moveTagSelection("ArrowUp", false, 2, 3)).toBe(1);
  expect(moveTagSelection("ArrowDown", false, 2, 3)).toBe(0);
});

test("移動先がないときは Tab による通常のフォーカス移動を妨げない", () => {
  expect(moveTagSelection("Tab", false, 0, 1)).toBeUndefined();
  expect(moveTagSelection("Tab", true, 0, 0)).toBeUndefined();
});

test("一覧の抜粋には添付ファイルの URL を出さない", () => {
  const url = "http://localhost:5173/files/56bc4c03-1650-4c1a-8db3-879cf11c14be";
  expect(bodyPreview(`ログを添付します\n${url}`)).toBe("ログを添付します");
  expect(bodyPreview(`ここ ${url} を見て`)).toBe("ここ を見て");
});
