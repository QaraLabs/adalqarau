import "./shared/assets/base.css";

import { createApp } from "vue";
import { createPinia } from "pinia";
import {
  VueQueryPlugin,
  type VueQueryPluginOptions,
} from "@tanstack/vue-query";

import App from "./app/App.vue";
import router from "./app/router";
import { providePosthog } from "./shared/lib/posthog";
import { queryClient } from "./shared/lib/query-client";

const app = createApp(App);

app.use(createPinia());
app.use(router);

const vueQueryPluginOptions: VueQueryPluginOptions = {
  queryClient,
};

app.use(VueQueryPlugin, vueQueryPluginOptions);
providePosthog(app);

app.mount("#app");

void import("./shared/lib/posthog").then(({ createPosthog }) => {
  void createPosthog(router);
});
