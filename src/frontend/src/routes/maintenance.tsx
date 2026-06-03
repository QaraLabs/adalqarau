import { useQuery } from "@tanstack/react-query";
import { createFileRoute, useRouter } from "@tanstack/react-router";
import { RefreshCw, Wrench } from "lucide-react";
import { useEffect } from "react";
import { Button } from "@/components/ui/button";
import { getLocale } from "@/paraglide/runtime.js";
import { publicKey } from "@/shared/api/query-keys";
import { API_HEALTH_URL } from "@/shared/config";

export const Route = createFileRoute("/maintenance")({
  component: MaintenancePage,
});

async function getHealth({ signal }: { signal: AbortSignal }) {
  const res = await fetch(API_HEALTH_URL, { signal });
  if (!res.ok) throw new Error("Health check failed");
  return res.json() as Promise<{ status?: string }>;
}

const copyByLocale = {
  ru: {
    title: "Ведутся технические работы",
    description:
      "Приносим извинения за временные неудобства. Наша команда работает над восстановлением сервиса. Страница автоматически обновится, когда система станет доступна.",
    checking: "Проверка статуса...",
    checkNow: "Проверить сейчас",
  },
  en: {
    title: "Maintenance in progress",
    description:
      "Sorry for the temporary inconvenience. The team is restoring the service. This page will refresh automatically when the system is available.",
    checking: "Checking status...",
    checkNow: "Check now",
  },
  kk: {
    title: "Техникалық жұмыстар жүріп жатыр",
    description:
      "Уақытша қолайсыздық үшін кешірім сұраймыз. Команда сервисті қалпына келтіріп жатыр. Жүйе қолжетімді болғанда бет автоматты түрде жаңарады.",
    checking: "Мәртебе тексерілуде...",
    checkNow: "Қазір тексеру",
  },
} as const;

function MaintenancePage() {
  const router = useRouter();
  const locale = getLocale();
  const copy = copyByLocale[locale];
  const health = useQuery({
    queryKey: publicKey("health"),
    queryFn: getHealth,
    retry: false,
    refetchInterval: 10_000,
  });

  useEffect(() => {
    if (health.data?.status && health.data.status !== "DOWN") {
      void router.navigate({ to: "/" });
    }
  }, [health.data?.status, router]);

  return (
    <div className="flex min-h-screen w-full flex-col items-center justify-center bg-background px-4">
      <div className="relative z-10 flex flex-col items-center">
        <div className="relative mb-8">
          <div
            className="absolute -inset-4 animate-ping rounded-full bg-primary/5"
            style={{ animationDuration: "3s" }}
          />
          <div
            className="absolute -inset-2 animate-pulse rounded-full bg-primary/10"
            style={{ animationDuration: "2s" }}
          />
          <div className="relative flex h-28 w-28 items-center justify-center rounded-xl border border-border bg-card">
            <Wrench
              className="h-12 w-12 text-muted-foreground/70"
              style={{ animation: "wiggle 1s ease-in-out infinite" }}
            />
          </div>
        </div>

        <div className="flex flex-col items-center gap-4 text-center">
          <h1 className="text-2xl font-semibold sm:text-3xl">{copy.title}</h1>
          <p className="max-w-md text-muted-foreground">{copy.description}</p>
          <div className="mt-2 flex items-center gap-2 rounded-full bg-secondary px-4 py-2 text-sm">
            <span className="relative flex h-2 w-2">
              <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-amber-400 opacity-75" />
              <span className="relative inline-flex h-2 w-2 rounded-full bg-amber-500" />
            </span>
            <span className="text-muted-foreground">{copy.checking}</span>
          </div>
        </div>

        <Button
          variant="outline"
          size="lg"
          className="mt-8 gap-2"
          disabled={health.isFetching}
          onClick={() => void health.refetch()}
        >
          <RefreshCw
            className={`h-4 w-4 ${health.isFetching ? "animate-spin" : ""}`}
          />
          {copy.checkNow}
        </Button>
      </div>

      <style>{`
        @keyframes wiggle {
          0%, 100% { transform: rotate(-3deg); }
          50% { transform: rotate(3deg); }
        }
      `}</style>
    </div>
  );
}
