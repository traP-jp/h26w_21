import { computed, ref, watch } from "vue";

import { getTags } from "../lib/api";
import { validPostText } from "../lib/post";
import { MAX_TAG_LENGTH, normalizeTag } from "../lib/question";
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

  const filteredSuggestions = useSuggestions<string>(
    input,
    {
      normalize: normalizeTag,
      allowEmpty: false,
      validate: (query) => validPostText(query, MAX_TAG_LENGTH),
      fetch: async (query, signal) => {
        const result = await getTags({ query }, signal);
        if (!signal.aborted && existingTags.value !== null) {
          const known = existingTags.value;
          const missing = result.filter((tag) => !known.has(tag));
          if (missing.length > 0) {
            existingTags.value = new Set([...known, ...missing]);
          }
        }
        return result;
      },
    },
    options,
  );

  const suggestions = computed(() =>
    normalizeTag(input()) ? filteredSuggestions.value : catalog.value,
  );

  function isNewTag(tag: string) {
    if (!tag || existingTags.value === null) return false;
    return !existingTags.value.has(tag) && !suggestions.value.includes(tag);
  }

  return {
    suggestions,
    existingTags,
    isNewTag,
  };
}
