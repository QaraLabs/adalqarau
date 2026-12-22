import { useQuery } from "@tanstack/react-query";
import { createFileRoute, useRouter } from "@tanstack/react-router";
import { RefreshCw, Wrench } from "lucide-react";
import { useEffect } from "react";
import { Button } from "@/components/ui/button";
import { publicKey } from "@/lib/api/query-keys";
import { pageHead } from "@/lib/page-title";
import { m } from "@/paraglide/messages.js";
import { API_HEALTH_URL } from "@/shared/config";

export const Route = createFileRoute("/maintenance")({
  head: () => pageHead(m.maintenance_title()),
  component: MaintenancePage,
});

async function getHealth({ signal }: { signal: AbortSignal }) {
  const res = await fetch(API_HEALTH_URL, { signal });
  if (!res.ok) throw new Error("Health check failed");
  return res.json() as Promise<{ status?: string }>;
}

function MaintenancePage() {
  const router = useRouter();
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
          <div className="relative flex h-28 w-28 items-center justify-center rounded-md border border-border bg-card">
            <Wrench
              className="h-12 w-12 text-muted-foreground/70"
              style={{ animation: "wiggle 1s ease-in-out infinite" }}
            />
          </div>
        </div>

        <div className="flex flex-col items-center gap-4 text-center">
          <h1 className="type-headline-sm">{m.maintenance_title()}</h1>
          <p className="max-w-md text-muted-foreground">
            {m.maintenance_description()}
          </p>
          <div className="mt-2 flex items-center gap-2 rounded-full bg-secondary px-4 py-2 text-sm">
            <span className="relative flex h-2 w-2">
              <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-amber-400 opacity-75" />
              <span className="relative inline-flex h-2 w-2 rounded-full bg-amber-500" />
            </span>
            <span className="text-muted-foreground">
              {m.maintenance_checking()}
            </span>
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
          {m.maintenance_check_now()}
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
