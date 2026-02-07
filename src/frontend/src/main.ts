import "./shared/assets/base.css";

import { createApp } from "vue";
import { createPinia } from "pinia";
import {
  VueQueryPlugin,
  type VueQueryPluginOptions,
} from "@tanstack/vue-query";

import App from "./app/App.vue";
import router from "./app/router";
import { createPosthog } from "./shared/lib/posthog";
import { queryClient } from "./shared/lib/query-client";

const app = createApp(App);

app.use(createPinia());
app.use(router);

const vueQueryPluginOptions: VueQueryPluginOptions = {
  queryClient,
};

app.use(VueQueryPlugin, vueQueryPluginOptions);

createPosthog(app, router);

app.mount("#app");
