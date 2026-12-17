import { computed, ref, watch } from "vue";

import { getTags } from "../lib/api";
import { validPostText } from "../lib/post";
import { MAX_TAG_LENGTH, normalizeForSearch, normalizeTag } from "../lib/question";
import { useSuggestions, type SuggestionWatchOptions } from "./useSuggestions";

export function useTagSuggestions(input: () => string, options?: SuggestionWatchOptions) {
  return useSuggestions<string>(
    input,
    {
      normalize: normalizeTag,
      allowEmpty: true,
      immediateFirstFetch: true,
      validate: (query) => validPostText(query, MAX_TAG_LENGTH),
      fetch: (query, signal) => getTags(query ? { query } : {}, signal),
    },
    options,
  );
}

export function useTagInputSuggestions(input: () => string, options?: SuggestionWatchOptions) {
  const catalog = ref<string[]>([]);
  const existingTags = ref<ReadonlySet<string> | null>(null);

  watch(
    () => options?.enabled?.() ?? true,
    (enabled, _previous, onCleanup) => {
      if (!enabled) return;
      existingTags.value = null;
      catalog.value = [];

      const controller = new AbortController();
      const { signal } = controller;

      void (async () => {
        try {
          const result = await getTags({}, signal);
          if (!signal.aborted) {
            catalog.value = result;
            existingTags.value = new Set(result);
          }
        } catch {
          if (!signal.aborted) {
            catalog.value = [];
            existingTags.value = null;
          }
        }
      })();

      onCleanup(() => {
        controller.abort();
      });
    },
    { immediate: true },
  );

  // 一覧の取得中や失敗時にも、入力補完 API は独立して使えるようにする。
  const remote = useSuggestions<string>(
    input,
    {
      normalize: normalizeTag,
      validate: (query) => validPostText(query, MAX_TAG_LENGTH),
      fetch: (query, signal) => getTags({ query }, signal),
    },
    { ...options, enabled: () => (options?.enabled?.() ?? true) && existingTags.value === null },
  );

  const suggestions = computed(() => {
    const query = normalizeTag(input());
    if (!query) return catalog.value;
    if (options?.paused?.() || !validPostText(query, MAX_TAG_LENGTH)) return [];
    if (!existingTags.value) return remote.value;
    // 全件取得後は入力直後の Tab・Enter にも同じ候補を使う。
    const needle = normalizeForSearch(query);
    // 候補が多い場合も完全一致したタグは必ず先頭に残す。
    const matches = existingTags.value.has(query) ? [query] : [];
    for (const tag of catalog.value) {
      if (tag !== query && normalizeForSearch(tag).includes(needle)) matches.push(tag);
      if (matches.length === 10) break;
    }
    return matches;
  });

  function isNewTag(tag: string) {
    if (!tag || existingTags.value === null) return false;
    return !existingTags.value.has(tag);
  }

  return {
    suggestions,
    existingTags,
    isNewTag,
  };
}
