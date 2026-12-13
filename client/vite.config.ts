import vue from "@vitejs/plugin-vue";
import vuetify from "vite-plugin-vuetify";
import { defineConfig, loadEnv } from "vite-plus";

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "QA_DEV_");
  const target = env.QA_DEV_API_TARGET ?? "http://127.0.0.1:8080";
  const traqId = env.QA_DEV_TRAQ_ID ?? "mock-alice";

  return {
    plugins: [vue(), vuetify({ autoImport: true })],
    fmt: {},
    lint: { options: { typeAware: true, typeCheck: true } },
    server: {
      proxy: {
        "/api": { target, headers: { "X-Forwarded-User": traqId } },
        "/initialize": target,
      },
    },
  };
});
