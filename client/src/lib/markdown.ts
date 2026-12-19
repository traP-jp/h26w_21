import { traQMarkdownIt } from "@traptitech/traq-markdown-it";

import { stampByName, stampImageUrl } from "./stamps";

// traq-markdown-it の src/stamp.ts にある stampRegExp のうち、一覧取得が必要な通常スタンプと修飾記法に合わせる。
const STAMP_TOKEN_PATTERN = /:[a-zA-Z0-9+_-]{1,32}(?:\.[\w+-.]+)?:/;

// まだ OAuth 認証が実装されていないため、ユーザー・チャンネル・グループ情報の取得は undefined を返す。
const { md } = new traQMarkdownIt(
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
  "https://q.trap.jp",
);

export function hasStampSyntax(body: string): boolean {
  return STAMP_TOKEN_PATTERN.test(body);
}

// 埋め込み用に末尾の URL を取り除かず、本文内のリンクとして残す。
export function renderMarkdown(body: string): string {
  return md.render(body);
}
