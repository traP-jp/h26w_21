import vue from "@vitejs/plugin-vue";
import vuetify from "vite-plugin-vuetify";
import { defineConfig } from "vite-plus";

export default defineConfig({
  plugins: [vue(), vuetify({ autoImport: true })],
  resolve: {
    alias: [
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
});
