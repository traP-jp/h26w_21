import { afterEach, expect, test } from "vite-plus/test";

import { attachedFileIds, fileEmbedUrl, hasStampSyntax, renderMarkdown } from "./markdown";
import { catalog } from "./stamps";

afterEach(() => {
  catalog.value = [];
});

test("スタンプ一覧に登録されたスタンプを画像付きで展開する", () => {
  catalog.value = [{ id: "stamp-1", name: "thumbsup" }];

  const { html } = renderMarkdown("ありがとう :thumbsup: :thumbsup.large: :unknown:");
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
  expect(renderMarkdown(token).html).toContain(token);
  catalog.value = [{ id: "stamp-2", name: "thumbsup" }];
  const { html } = renderMarkdown(token);
  expect(html).toContain("/api/stamps/stamp-2/image");
  expect(html).toContain("emoji-effect rotate-inv");
  expect(html).toContain("message-emoji large");
});

test("インラインコードとコードブロック内ではスタンプを展開しない", () => {
  catalog.value = [{ id: "stamp-1", name: "thumbsup" }];
  const { html } = renderMarkdown("`:thumbsup:`\n\n```\n:thumbsup.large:\n```");
  expect(html).toContain(":thumbsup:");
  expect(html).toContain(":thumbsup.large:");
  expect(html).not.toContain("/api/stamps/");
});

test("末尾のファイル URL は本文から外して添付として返し、途中のものはリンクのまま残す", () => {
  const a = "56bc4c03-1650-4c1a-8db3-879cf11c14be";
  const b = "c502c794-b5d3-4816-a5a1-1584a32c2102";
  const tail = renderMarkdown(
    `ログです\n${fileEmbedUrl(a)}\n${fileEmbedUrl(b)}\n${fileEmbedUrl(a)}`,
  );
  expect(tail.fileIds).toEqual([a, b]);
  expect(tail.html).toContain("ログです");
  expect(tail.html).not.toContain("/files/");

  const middle = renderMarkdown(`ここ ${fileEmbedUrl(a)} を見て\n\n以上`);
  expect(middle.fileIds).toEqual([a]);
  expect(middle.html).toContain(`href="${fileEmbedUrl(a)}"`);

  expect(attachedFileIds(`${fileEmbedUrl(b)}\nhttps://example.com/files/${a}`)).toEqual([b]);
});
