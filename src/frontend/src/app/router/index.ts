import {
  createRouter,
  createWebHistory,
  type RouteRecordRaw,
} from "vue-router";
import { useUserStore } from "@/shared/stores/user";
import { RouteName } from "@/shared/router/pages";
import DashboardLayout from "../layouts/DashboardLayout.vue";

const HomePage = () => import("@/pages/home/Page.vue");
const IndicatorPage = () => import("@/pages/indicator/Page.vue");
const LoginPage = () => import("@/pages/login/Page.vue");
const UnloadsPage = () => import("@/pages/unloads/Page.vue");
const AccountPage = () => import("@/pages/account/Page.vue");
const AdminPage = () => import("@/pages/admin/Page.vue");
const MaintenancePage = () => import("@/pages/maintenance/Page.vue");
const FaqPage = () => import("@/pages/faq/Page.vue");
const VisualizationPage = () => import("@/pages/visualization/Page.vue");
const SuspiciousContractsPage = () =>
  import("@/pages/suspicious-contracts/Page.vue");
const NotFoundPage = () => import("@/pages/404/Page.vue");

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
    breadcrumb?: string;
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
        meta: { breadcrumb: "Главная" },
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
        meta: { breadcrumb: "Индикаторы" },
        component: IndicatorPage,
      },
      {
        path: "unloads",
        name: RouteName.Unloads,
        meta: { breadcrumb: "Выгрузки" },
        component: UnloadsPage,
      },
      {
        path: "visualization",
        name: RouteName.Visualization,
        meta: { breadcrumb: "Визуализация" },
        component: VisualizationPage,
      },
      {
        path: "suspicious-contracts",
        name: RouteName.SuspiciousContracts,
        meta: { breadcrumb: "Подозрительные договоры" },
        component: SuspiciousContractsPage,
      },
      {
        path: "account",
        name: RouteName.Account,
        meta: { breadcrumb: "Аккаунт" },
        component: AccountPage,
      },
      {
        path: "admin",
        name: RouteName.Admin,
        meta: { breadcrumb: "Админ панель" },
        component: AdminPage,
      },
      {
        path: "faq",
        name: RouteName.Faq,
        meta: { breadcrumb: "Справка" },
        component: FaqPage,
      },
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

router.afterEach((to, from) => {
  if (
    from.name === RouteName.Login &&
    to.meta.auth === "required" &&
    !(navigator as NavigatorNetworkInformation).connection?.saveData
  ) {
    IndicatorPage();
    UnloadsPage();
  }
});

interface NavigatorNetworkInformation extends Navigator {
  connection?: { saveData?: boolean };
}

export default router;
