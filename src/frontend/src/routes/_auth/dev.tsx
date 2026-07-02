import { ConnectError } from "@connectrpc/connect";
import { createFileRoute, redirect } from "@tanstack/react-router";
import { Bug, CheckCircle2, ShieldAlert } from "lucide-react";
import { useState } from "react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import { useMyTasksProbe } from "@/lib/api/home";
import { useAuth } from "@/lib/auth-context";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/_auth/dev")({
  beforeLoad: () => {
    if (!import.meta.env.DEV) {
      throw redirect({ to: "/home" });
    }
  },
  component: DevDashboardPage,
});

function DevDashboardPage() {
  const { user } = useAuth();
  const myTasksProbe = useMyTasksProbe();
  const [lastResult, setLastResult] = useState<string | null>(null);

  async function runPrivateProbe() {
    setLastResult(null);
    try {
      const response = await myTasksProbe.mutateAsync(5);
      const message = m.dev_private_success({ count: response.tasks.length });
      setLastResult(message);
      toast.success(message);
    } catch (error) {
      const message =
        error instanceof ConnectError
          ? error.message
          : error instanceof Error
            ? error.message
            : m.dev_unknown_error();
      const fullMessage = m.dev_private_error({ message });
      setLastResult(fullMessage);
      toast.error(fullMessage);
    }
  }

  return (
    <div className="mx-auto flex w-full max-w-4xl flex-col gap-4">
      <div className="flex items-center gap-2">
        <Badge variant="secondary" className="gap-1">
          <Bug className="h-3.5 w-3.5" />
          {m.dev_only()}
        </Badge>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <ShieldAlert className="h-5 w-5" />
            {m.dev_title()}
          </CardTitle>
          <CardDescription>{m.dev_description()}</CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div>
            <p className="text-xs text-muted-foreground">
              {m.dev_current_user()}
            </p>
            <p className="text-sm font-medium">
              {user?.name || user?.username || "-"}
            </p>
          </div>

          <Separator />

          <div className="space-y-2">
            <h2 className="text-sm font-medium">{m.dev_flow_title()}</h2>
            <p className="text-sm text-muted-foreground">
              {m.dev_flow_description()}
            </p>
            <Button onClick={runPrivateProbe} disabled={myTasksProbe.isPending}>
              {myTasksProbe.isPending ? m.dev_running() : m.dev_run_private()}
            </Button>
          </div>

          {lastResult ? (
            <div className="flex items-center gap-2 rounded-md border bg-muted/40 px-3 py-2 text-sm">
              <CheckCircle2 className="h-4 w-4 text-emerald-600" />
              <span>{lastResult}</span>
            </div>
          ) : null}
        </CardContent>
      </Card>
    </div>
  );
}
