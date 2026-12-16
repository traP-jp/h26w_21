import { ref, watch, type Ref } from "vue";

const DEFAULT_SUGGESTION_DEBOUNCE_MS = 200;

export type SuggestionWatchOptions = {
  paused?: () => boolean;
  enabled?: () => boolean;
  debounceMs?: number;
};

export type SuggestionConfig<T> = {
  normalize: (raw: string) => string;
  allowEmpty?: boolean;
  immediateFirstFetch?: boolean;
  validate?: (query: string) => boolean;
  fetch: (query: string, signal: AbortSignal) => Promise<T[]>;
};

export function useSuggestions<T>(
  input: () => string,
  config: SuggestionConfig<T>,
  options?: SuggestionWatchOptions,
): Ref<T[]> {
  const items = ref<T[]>([]) as Ref<T[]>;
  let fetched = false;

  watch(
    [input, () => options?.paused?.() ?? false, () => options?.enabled?.() ?? true],
    ([raw, paused, enabled], _previous, onCleanup) => {
      if (paused || !enabled) return;
      const query = config.normalize(raw);
      if ((!query && !config.allowEmpty) || (query && config.validate && !config.validate(query))) {
        items.value = [];
        return;
      }

      let controller: AbortController | undefined;
      let timer: ReturnType<typeof setTimeout> | undefined;
      const runFetch = async () => {
        controller = new AbortController();
        const { signal } = controller;
        try {
          const result = await config.fetch(query, signal);
          if (!signal.aborted) items.value = result;
        } catch {
          // 候補の取得に失敗しても手入力で検索・追加できる。
          if (!signal.aborted) items.value = [];
        }
      };

      const delay =
        config.immediateFirstFetch && !fetched
          ? 0
          : (options?.debounceMs ?? DEFAULT_SUGGESTION_DEBOUNCE_MS);
      fetched = true;
      if (delay <= 0) {
        void runFetch();
      } else {
        timer = setTimeout(() => {
          void runFetch();
        }, delay);
      }

      onCleanup(() => {
        if (timer !== undefined) clearTimeout(timer);
        controller?.abort();
      });
    },
    { immediate: true },
  );

  return items;
}
