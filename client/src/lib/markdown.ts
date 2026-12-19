import { type EmbeddingOrUrl, traQMarkdownIt } from "@traptitech/traq-markdown-it";

import { stampByName, stampImageUrl } from "./stamps";

// traq-markdown-it の src/stamp.ts にある stampRegExp のうち、一覧取得が必要な通常スタンプと修飾記法に合わせる。
const STAMP_TOKEN_PATTERN = /:[a-zA-Z0-9+_-]{1,32}(?:\.[\w+-.]+)?:/;

// 添付ファイルは本文に `{このサービスのオリジン}/files/{id}` の形で書く。
export const embeddingOrigin = globalThis.location?.origin ?? "http://localhost";

export function fileEmbedUrl(fileId: string) {
  return `${embeddingOrigin}/files/${fileId}`;
}

// まだ OAuth 認証が実装されていないため、ユーザー・チャンネル・グループ情報の取得は undefined を返す。
const markdown = new traQMarkdownIt(
  {
    getUser: () => undefined,
    getChannel: () => undefined,
    getUserGroup: () => undefined,
    getMe: () => undefined,
    getStampByName: (name) => {
      const stamp = stampByName(name);
      return stamp ? { name: stamp.name, fileId: stamp.id } : undefined;
    },
    getUserByName: () => undefined,
    generateUserHref: (id) => `https://q.trap.jp/users/${encodeURIComponent(id)}`,
    generateUserGroupHref: (id) => `https://q.trap.jp/groups/${encodeURIComponent(id)}`,
    generateChannelHref: (id) => `https://q.trap.jp/channels/${encodeURIComponent(id)}`,
    generateStampHref: (id) => stampImageUrl(id),
  },
  [],
  embeddingOrigin,
);

export function hasStampSyntax(body: string): boolean {
  return STAMP_TOKEN_PATTERN.test(body);
}

/**
 * 本文を HTML にし、添付ファイルの ID を取り出す。
 * 末尾に並んだファイル URL は本文から取り除かれ、途中のファイル URL はリンクとして残る。
 */
export function renderMarkdown(body: string): { html: string; fileIds: string[] } {
  const { renderedText, embeddings } = markdown.render(body);
  return { html: renderedText, fileIds: fileIdsOf(embeddings) };
}

/** 本文に書かれた添付ファイルの ID を、重複を除いて出てきた順に返す。 */
export function attachedFileIds(body: string): string[] {
  return fileIdsOf(markdown.embeddingExtractor.extract(markdown.md.parse(body, {})));
}

function fileIdsOf(embeddings: readonly EmbeddingOrUrl[]) {
  return [...new Set(embeddings.flatMap((item) => (item.type === "file" ? [item.id] : [])))];
}
