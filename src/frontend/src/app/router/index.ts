import {
  createRouter,
  createWebHistory,
  type RouteRecordRaw,
} from "vue-router";
import { useUserStore } from "@/shared/stores/user";
import { RouteName } from "@/shared/router/pages";
import NotFoundPage from "@/pages/404/Page.vue";
import HomePage from "@/pages/home/Page.vue";
import IndicatorPage from "@/pages/indicator/Page.vue";
import LoginPage from "@/pages/login/Page.vue";
import UnloadsPage from "@/pages/unloads/Page.vue";
import AccountPage from "@/pages/account/Page.vue";
import AdminPage from "@/pages/admin/Page.vue";
import MaintenancePage from "@/pages/maintenance/Page.vue";
import FaqPage from "@/pages/faq/Page.vue";
import VisualizationPage from "@/pages/visualization/Page.vue";
import DashboardLayout from "../layouts/DashboardLayout.vue";

/**
 * Validates that a redirect path is safe (internal only).
 * Prevents open redirect vulnerabilities by ensuring the path:
 * - Starts with / (relative path)
 * - Does not start with // (protocol-relative URL)
 * - Does not contain :// (absolute URL)
 */
function isSafeRedirect(path: string): boolean {
  if (!path || typeof path !== "string") return false;
  if (!path.startsWith("/")) return false;
  if (path.startsWith("//")) return false;
  if (path.includes("://")) return false;
  return true;
}

declare module "vue-router" {
  interface RouteMeta {
    auth?: "required" | "forbidden" | "none";
    unstickyHeader?: boolean;
  }
}

const routes: RouteRecordRaw[] = [
  {
    path: "/",
    meta: { auth: "required" },
    component: DashboardLayout,
    children: [
      {
        path: "",
        name: RouteName.Home,
        component: HomePage,
      },
      {
        path: "indicators",
        name: RouteName.Indicators,
        redirect: {
          name: RouteName.Indicator,
          params: { indicator: "CONTRACT_SUM_INCREASE" },
        },
      },
      {
        path: "indicators/:indicator",
        name: RouteName.Indicator,
        component: IndicatorPage,
      },
      { path: "unloads", name: RouteName.Unloads, component: UnloadsPage },
      {
        path: "visualization",
        name: RouteName.Visualization,
        component: VisualizationPage,
      },
      { path: "account", name: RouteName.Account, component: AccountPage },
      { path: "admin", name: RouteName.Admin, component: AdminPage },
      { path: "faq", name: RouteName.Faq, component: FaqPage },
    ],
  },
  {
    path: "/maintenance",
    meta: { auth: "none" },
    name: RouteName.Maintenance,
    component: MaintenancePage,
  },
  {
    path: "/login",
    name: RouteName.Login,
    meta: { auth: "forbidden" },
    component: LoginPage,
  },
  {
    path: "/:pathMatch(.*)*",
    name: RouteName.NotFound,
    component: NotFoundPage,
  },
];

const router = createRouter({
  history: createWebHistory(),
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

router.beforeEach((to) => {
  const userStore = useUserStore();

  const authorized = userStore.authorized;

  if (to.meta.auth === "required" && !authorized) {
    const nextPath = isSafeRedirect(to.fullPath) ? to.fullPath : undefined;
    return {
      name: RouteName.Login,
      query: nextPath ? { next: nextPath } : undefined,
    };
  }

  if (to.meta.auth === "forbidden" && authorized) {
    return { name: RouteName.Home };
  }

  if (
    to.name === RouteName.Admin &&
    !userStore.user?.roles.includes("USER_ROLE_ADMIN")
  ) {
    return { name: RouteName.Home };
  }
});

export default router;
