import { createApp } from "vue";

import App from "./App.vue";
import { mockAPIEnabled } from "./lib/api";
import { vuetify } from "./plugins/vuetify";
import router from "./router";

import "./style.css";

async function enableMocking(): Promise<void> {
  if (!mockAPIEnabled) {
    return;
  }

  const { worker } = await import("./mocks/browser");
  await worker.start({
    onUnhandledFrame: "bypass",
  });
}

void enableMocking()
  .catch((error: unknown) => {
    console.error("Failed to initialize MSW", error);
  })
  .then(() => {
    createApp(App).use(router).use(vuetify).mount("#app");
  });
