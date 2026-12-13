import { watch, type Ref } from "vue";
import { useRoute } from "vue-router";

declare module "vue-router" {
  interface RouteMeta {
    contentReady?: Promise<void>;
  }
}

// 同じ画面で ID だけ変わった場合も、遷移ごとに描画完了を待つ。
export function useScrollRestoration(loading: Ref<boolean>) {
  const route = useRoute();
  watch(
    [() => route.meta, loading],
    ([meta, isLoading], _, onCleanup) => {
      if (!isLoading) return;
      // 読み込み完了後の描画、次の遷移、アンマウントのいずれでも待機を解除する。
      meta.contentReady = new Promise<void>((resolve) => onCleanup(resolve));
    },
    { immediate: true, flush: "post" },
  );
}
