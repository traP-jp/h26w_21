import { ref, watch } from "vue";

import { getTags } from "../lib/api";
import { validPostText } from "../lib/post";
import { MAX_TAG_LENGTH, normalizeTag } from "../lib/question";

const TAG_SUGGESTION_DEBOUNCE_MS = 200;

export function useTagSuggestions(
  input: () => string,
  options?: { paused?: () => boolean; enabled?: () => boolean; debounceMs?: number },
) {
  const tags = ref<string[]>([]);
  let fetched = false;

  watch(
    [input, () => options?.paused?.() ?? false, () => options?.enabled?.() ?? true],
    ([raw, paused, enabled], _previous, onCleanup) => {
      if (paused || !enabled) return;
      const query = normalizeTag(raw);
      if (query && !validPostText(query, MAX_TAG_LENGTH)) {
        tags.value = [];
        return;
      }

      let controller: AbortController | undefined;
      let timer: ReturnType<typeof setTimeout> | undefined;
      const fetchTags = async () => {
        controller = new AbortController();
        const { signal } = controller;
        try {
          const items = await getTags(query ? { query } : {}, signal);
          if (!signal.aborted) tags.value = items;
        } catch {
          // 候補の取得に失敗しても手入力で検索・追加できる。
          if (!signal.aborted) tags.value = [];
        }
      };

      const delay = fetched ? (options?.debounceMs ?? TAG_SUGGESTION_DEBOUNCE_MS) : 0;
      fetched = true;
      if (delay <= 0) {
        void fetchTags();
      } else {
        timer = setTimeout(() => {
          void fetchTags();
        }, delay);
      }

      onCleanup(() => {
        if (timer !== undefined) clearTimeout(timer);
        controller?.abort();
      });
    },
    { immediate: true },
  );

  return tags;
}
