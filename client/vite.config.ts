import vue from "@vitejs/plugin-vue";
import vuetify from "vite-plugin-vuetify";
import { defineConfig } from "vite-plus";

export default defineConfig({
  plugins: [vue(), vuetify({ autoImport: true })],
  fmt: {},
  lint: { options: { typeAware: true, typeCheck: true } },
});
