import { onWatcherCleanup } from "vue";

// watch の再実行時とコンポーネントの破棄時に、前のリクエストを中止する。
export function useRequestSignal() {
  const controller = new AbortController();
  onWatcherCleanup(() => controller.abort());
  return controller.signal;
}
