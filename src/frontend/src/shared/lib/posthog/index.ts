import { inject, type App, type InjectionKey } from "vue";
import type { Router } from "vue-router";
import { isNavigationFailure } from "vue-router";
import { IS_PROD } from "@/shared/config";

type PosthogClient = {
  identify: (distinctId: string) => void;
  reset: () => void;
  capture: (eventName: string, properties?: Record<string, unknown>) => void;
};

const noopPosthog: PosthogClient = {
  identify: () => {},
  reset: () => {},
  capture: () => {},
};

let posthogClient: PosthogClient = noopPosthog;

const posthogProxy: PosthogClient = {
  identify: (distinctId) => posthogClient.identify(distinctId),
  reset: () => posthogClient.reset(),
  capture: (eventName, properties) =>
    posthogClient.capture(eventName, properties),
};

export const posthogContextKey: InjectionKey<PosthogClient> =
  Symbol("PosthogContext");

export function providePosthog(app: App) {
  app.provide(posthogContextKey, posthogProxy);
}

export async function createPosthog(router: Router) {
  const { default: posthog } = await import("posthog-js");

  posthog.init("phc_VmqnJvxRXh1hHu6S1mINVu4gTZcUUMWHQ2XXmlye2qD", {
    api_host: "https://us.i.posthog.com",
    capture_pageview: false,
    loaded: function (ph) {
      if (!IS_PROD) {
        ph.opt_out_capturing();
        ph.set_config({ disable_session_recording: true });
      }
    },
  });

  posthogClient = posthog;

  router.afterEach((to, _from, failure) => {
    if (!isNavigationFailure(failure)) {
      posthog.capture("$pageview", {
        path: to.fullPath,
      });
    }
  });
}

export function usePosthog() {
  return inject(posthogContextKey, posthogProxy);
}
