import { afterEach, expect, test } from "vite-plus/test";

import { hasStampSyntax, renderMarkdown } from "./markdown";
import { catalog } from "./stamps";

afterEach(() => {
  catalog.value = [];
});

test("スタンプ一覧に登録されたスタンプを画像付きで展開する", () => {
  catalog.value = [{ id: "stamp-1", name: "thumbsup" }];

  const html = renderMarkdown("ありがとう :thumbsup: :thumbsup.large: :unknown:");
  expect(html).toContain("/api/stamps/stamp-1/image");
  expect(html).toContain('title=":thumbsup:"');
  expect(html).toContain("large");
  expect(html).toContain(":unknown:");
});

test("スタンプ記法の有無を判定できる", () => {
  expect(hasStampSyntax("hello :thumbsup:")).toBe(true);
  expect(hasStampSyntax(":thumbsup.large:")).toBe(true);
  expect(hasStampSyntax("https://example.com")).toBe(false);
  expect(hasStampSyntax("普通のテキスト")).toBe(false);
});

test("複数の修飾を付けたスタンプも一覧取得の対象となり、画像と効果が展開される", () => {
  const token = ":thumbsup.large.rotate-inv:";
  expect(hasStampSyntax(token)).toBe(true);
  expect(renderMarkdown(token)).toContain(token);
  catalog.value = [{ id: "stamp-2", name: "thumbsup" }];
  const html = renderMarkdown(token);
  expect(html).toContain("/api/stamps/stamp-2/image");
  expect(html).toContain("emoji-effect rotate-inv");
  expect(html).toContain("message-emoji large");
});

test("インラインコードとコードブロック内ではスタンプを展開しない", () => {
  catalog.value = [{ id: "stamp-1", name: "thumbsup" }];
  const html = renderMarkdown("`:thumbsup:`\n\n```\n:thumbsup.large:\n```");
  expect(html).toContain(":thumbsup:");
  expect(html).toContain(":thumbsup.large:");
  expect(html).not.toContain("/api/stamps/");
});
