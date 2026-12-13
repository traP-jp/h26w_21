import { traQMarkdownIt } from "@traptitech/traq-markdown-it";

// まだ OAuth 認証が実装されていないため、ユーザー情報の取得は妥協して undefined を返すようにする。
const { md } = new traQMarkdownIt(
  {
    getUser: () => undefined,
    getChannel: () => undefined,
    getUserGroup: () => undefined,
    getMe: () => undefined,
    getStampByName: () => undefined,
    getUserByName: () => undefined,
    generateUserHref: (id) => `https://q.trap.jp/users/${encodeURIComponent(id)}`,
    generateUserGroupHref: (id) => `https://q.trap.jp/groups/${encodeURIComponent(id)}`,
    generateChannelHref: (id) => `https://q.trap.jp/channels/${encodeURIComponent(id)}`,
  },
  [],
  "https://q.trap.jp",
);

// 埋め込み用に末尾の URL を取り除かず、本文内のリンクとして残す。
export function renderMarkdown(body: string): string {
  return md.render(body);
}
