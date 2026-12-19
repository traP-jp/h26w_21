import { readonly, ref } from "vue";

import { getMyInterests } from "@/lib/api";

// サイドバーの「気になる質問」に出す未読の合計。どの画面で既読や「気になる」が変わっても反映できるよう共有する。
const totalUnreadCount = ref(0);
let latestRequest = 0;

export async function refreshInterestUnread() {
  const request = ++latestRequest;
  try {
    const { totalUnreadCount: count } = await getMyInterests({ pageSize: 1 });
    if (request === latestRequest) totalUnreadCount.value = count;
  } catch {
    // バッジは補助的な表示なので、失敗しても前の値のままにする。
  }
}

/** 気になる一覧を取得したときなど、合計がすでにわかっているときに使う。 */
export function setInterestUnread(count: number) {
  latestRequest++;
  totalUnreadCount.value = count;
}

export function useInterestUnread() {
  return readonly(totalUnreadCount);
}
