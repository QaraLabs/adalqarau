import { Code, ConnectError } from "@connectrpc/connect";
import { createSyncStoragePersister } from "@tanstack/query-sync-storage-persister";
import { TanStackDevtools } from "@tanstack/react-devtools";
import { QueryClient } from "@tanstack/react-query";
import { PersistQueryClientProvider } from "@tanstack/react-query-persist-client";
import { HeadContent, Scripts, createRootRoute } from "@tanstack/react-router";
import { TanStackRouterDevtoolsPanel } from "@tanstack/react-router-devtools";
import { useEffect, useState } from "react";
import { Toaster } from "sonner";
import { CommandPalette } from "@/components/command-palette";
import { AuthProvider } from "@/lib/auth-context";
import { SettingsProvider, useSettings } from "@/lib/settings-context";
import appCss from "../styles.css?url";

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 5 * 60 * 1000,
      gcTime: 10 * 60 * 1000,
      retry: (failureCount, error) => {
        if (
          error instanceof ConnectError &&
          error.code === Code.Unauthenticated
        )
          return false;
        return failureCount < 2;
      },
      refetchOnWindowFocus: false,
    },
  },
});

const persister = createSyncStoragePersister({
  storage: typeof window !== "undefined" ? window.localStorage : undefined,
  key: "adalq-query-cache",
});

export const Route = createRootRoute({
  head: () => ({
    meta: [
      { charSet: "utf-8" },
      { name: "viewport", content: "width=device-width, initial-scale=1" },
      { title: "Адал Қарау — Анализ госзакупок" },
    ],
    links: [{ rel: "stylesheet", href: appCss }],
  }),
  shellComponent: RootDocument,
});

function ThemeApplier({ children }: { children: React.ReactNode }) {
  const { theme } = useSettings();
  useEffect(() => {
    const root = document.documentElement;
    root.classList.remove("light", "dark");
    if (theme === "system") {
      const isDark = window.matchMedia("(prefers-color-scheme: dark)").matches;
      root.classList.add(isDark ? "dark" : "light");
    } else {
      root.classList.add(theme);
    }
  }, [theme]);
  return <>{children}</>;
}

function RootDocument({ children }: { children: React.ReactNode }) {
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
  }, []);

  return (
    <html lang="ru">
      <head>
        <HeadContent />
      </head>
      <body>
        {mounted ? (
          <AuthProvider>
            <SettingsProvider>
              <PersistQueryClientProvider
                client={queryClient}
                persistOptions={{
                  persister,
                  maxAge: 24 * 60 * 60 * 1000,
                  buster: "v1",
                  dehydrateOptions: {
                    shouldDehydrateQuery: (query) => !!query.meta?.persist,
                  },
                }}
              >
                <ThemeApplier>
                  {children}
                  <CommandPalette />
                  <Toaster richColors position="top-right" />
                </ThemeApplier>
              </PersistQueryClientProvider>
            </SettingsProvider>
          </AuthProvider>
        ) : null}
        <TanStackDevtools
          config={{ position: "bottom-right" }}
          plugins={[
            {
              name: "Tanstack Router",
              render: <TanStackRouterDevtoolsPanel />,
            },
          ]}
        />
        <Scripts />
      </body>
    </html>
  );
}
