import { ref } from "vue";

import { getMe, updateMe } from "@/lib/api";
import type { MemberProfileDetail } from "@/types/question";

const me = ref<MemberProfileDetail | null>(null);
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

  async function updateProfile(changes: Parameters<typeof updateMe>[0]) {
    const updated = await updateMe(changes);
    me.value = updated;
    return updated;
  }

  return {
    me,
    loadMe,
    updateProfile,
  };
}
