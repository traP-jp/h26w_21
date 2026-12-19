import { fileURLToPath } from "node:url";

import vue from "@vitejs/plugin-vue";
import vuetify from "vite-plugin-vuetify";
import { defineConfig, loadEnv } from "vite-plus";

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "QA_DEV_");
  const target = env.QA_DEV_API_TARGET ?? "http://127.0.0.1:8080";
  const traqId = env.QA_DEV_TRAQ_ID ?? "mock-alice";

  return {
    plugins: [vue(), vuetify({ autoImport: true })],
    resolve: {
      alias: [
        { find: "@", replacement: fileURLToPath(new URL("./src", import.meta.url)) },
        // コードブロックは単色表示のため、全言語の定義は読み込まない。
        { find: /^highlight\.js$/, replacement: "highlight.js/lib/core" },
        // traq-markdown-it と数式プラグインが別々に読み込む ESM 版と CJS 版を一本化する。
        { find: /^katex$/, replacement: "katex/dist/katex.js" },
      ],
    },
    // 一覧と詳細の初回遷移時に Vuetify の追加最適化でページが再読み込みされるのを防ぐ。
    optimizeDeps: { include: ["vuetify/components/V*"] },
    fmt: {},
    lint: { options: { typeAware: true, typeCheck: true } },
    server: {
      proxy: {
        "/api": { target, headers: { "X-Forwarded-User": traqId } },
      },
    },
  };
});
