import { ref, watch } from "vue";

import { getTags } from "../lib/api";
import { postTextLength } from "../lib/post";
import { MAX_TAG_LENGTH, normalizeTag } from "../lib/question";
import { useRequestSignal } from "./useRequestSignal";

export function useTagSuggestions(
  input: () => string,
  options?: { paused?: () => boolean; enabled?: () => boolean },
) {
  const tags = ref<string[]>([]);

  watch(
    [input, () => options?.paused?.() ?? false, () => options?.enabled?.() ?? true],
    async ([raw, paused, enabled]) => {
      if (paused || !enabled) return;
      const query = normalizeTag(raw);
      if (postTextLength(query) > MAX_TAG_LENGTH) {
        tags.value = [];
        return;
      }

      const signal = useRequestSignal();
      try {
        const items = await getTags(query ? { query } : {}, signal);
        if (!signal.aborted) tags.value = items;
      } catch {
        // 候補の取得に失敗しても手入力で検索・追加できる。
        if (!signal.aborted) tags.value = [];
      }
    },
    { immediate: true },
  );

  return tags;
}
