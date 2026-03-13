import { createFileRoute, useRouter } from "@tanstack/react-router";
import { RefreshCw, Wrench } from "lucide-react";
import { useCallback, useEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { API_HEALTH_URL } from "@/shared/config";

export const Route = createFileRoute("/maintenance")({
  component: MaintenancePage,
});

function MaintenancePage() {
  const router = useRouter();
  const [isFetching, setIsFetching] = useState(false);

  const checkHealth = useCallback(async () => {
    setIsFetching(true);
    try {
      const res = await fetch(API_HEALTH_URL);
      const data = await res.json();
      if (data?.status !== "DOWN") {
        void router.navigate({ to: "/" });
      }
    } catch {
      // still down
    } finally {
      setIsFetching(false);
    }
  }, [router]);

  useEffect(() => {
    const interval = setInterval(checkHealth, 10000);
    return () => clearInterval(interval);
  }, [checkHealth]);

  return (
    <div className="flex min-h-screen w-full flex-col items-center justify-center bg-gradient-to-b from-background via-background to-secondary/20 px-4">
      <div className="pointer-events-none absolute inset-0 overflow-hidden">
        <div className="absolute top-1/3 left-1/3 h-72 w-72 -translate-x-1/2 -translate-y-1/2 rounded-full bg-primary/5 blur-3xl" />
        <div className="absolute right-1/3 bottom-1/3 h-80 w-80 translate-x-1/2 translate-y-1/2 rounded-full bg-primary/3 blur-3xl" />
      </div>

      <div className="relative z-10 flex flex-col items-center">
        <div className="relative mb-8">
          <div className="absolute -inset-8 rounded-full bg-gradient-to-br from-primary/10 to-transparent blur-2xl" />
          <div
            className="absolute -inset-4 animate-ping rounded-full bg-primary/5"
            style={{ animationDuration: "3s" }}
          />
          <div
            className="absolute -inset-2 animate-pulse rounded-full bg-primary/10"
            style={{ animationDuration: "2s" }}
          />
          <div className="relative flex h-28 w-28 items-center justify-center rounded-3xl bg-gradient-to-br from-secondary to-secondary/60 shadow-lg ring-1 ring-border/50">
            <Wrench
              className="h-12 w-12 text-muted-foreground/70"
              style={{ animation: "wiggle 1s ease-in-out infinite" }}
            />
          </div>
        </div>

        <div className="flex flex-col items-center gap-4 text-center">
          <h1 className="text-2xl font-semibold sm:text-3xl">
            Ведутся технические работы
          </h1>
          <p className="max-w-md text-muted-foreground">
            Приносим извинения за временные неудобства. Наша команда работает
            над восстановлением сервиса. Страница автоматически обновится, когда
            система станет доступна.
          </p>
          <div className="mt-2 flex items-center gap-2 rounded-full bg-secondary px-4 py-2 text-sm">
            <span className="relative flex h-2 w-2">
              <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-amber-400 opacity-75" />
              <span className="relative inline-flex h-2 w-2 rounded-full bg-amber-500" />
            </span>
            <span className="text-muted-foreground">Проверка статуса...</span>
          </div>
        </div>

        <Button
          variant="outline"
          size="lg"
          className="mt-8 gap-2"
          disabled={isFetching}
          onClick={checkHealth}
        >
          <RefreshCw
            className={`h-4 w-4 ${isFetching ? "animate-spin" : ""}`}
          />
          Проверить сейчас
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
