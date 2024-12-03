import {
  createRouter,
  createWebHistory,
  type RouteRecordRaw,
} from "vue-router";
import { useUserStore } from "@/shared/stores/user";
import { RouteName } from "@/shared/lib/routes";
import NotFoundPage from "@/pages/404/Page.vue";
import Schedule from "@/pages/schedule/Page.vue";

declare module "vue-router" {
  interface RouteMeta {
    auth?: "required" | "forbidden" | "none";
    unstickyHeader?: boolean;
  }
}

const routes: RouteRecordRaw[] = [
  {
    path: "/",
    name: RouteName.Home,
    meta: { auth: "none" },
    component: Schedule,
  },
  {
    path: "/:pathMatch(.*)*",
    name: RouteName.NotFound,
    component: NotFoundPage,
  },
];

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (to.hash) {
      return new Promise((resolve) => {
        setTimeout(() => {
          resolve({ el: to.hash, top: 80 });
        }, 150);
      });
    }

    if (savedPosition) {
      return savedPosition;
    }

    if (
      to.name === from.name &&
      JSON.stringify(to.query) !== JSON.stringify(from.query)
    ) {
      return;
    }

    return { top: 0 };
  },
});

// router.beforeEach((to) => {
//   const userStore = useUserStore();

//   // const authorized = userStore.authorized;

//   if (to.meta.auth === "required" && !authorized) {
//     return { name: RouteName.Login, query: { next: to.fullPath } };
//   }

//   if (to.meta.auth === "forbidden" && authorized) {
//     return { name: RouteName.Home };
//   }
// });

export default router;
