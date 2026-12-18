import { ref } from "vue";

import { getMe, updateMe } from "../lib/api";
import type { MemberProfile } from "../types/question";

const me = ref<MemberProfile | null>(null);
let pendingLoad: Promise<void> | undefined;

export function useMe() {
  async function loadMe() {
    if (me.value) return;
    if (pendingLoad) return pendingLoad;
    pendingLoad = getMe()
      .then((profile) => {
        me.value = profile;
      })
      .catch(() => {
        // プロフィール未取得でも質問の閲覧は継続できるようにする。
      })
      .finally(() => {
        pendingLoad = undefined;
      });
    return pendingLoad;
  }

  async function updateDisplayName(displayName: string) {
    const updated = await updateMe(displayName);
    me.value = updated;
    return updated;
  }

  return {
    me,
    loadMe,
    updateDisplayName,
  };
}
