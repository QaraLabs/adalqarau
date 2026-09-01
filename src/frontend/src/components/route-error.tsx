import type { ErrorComponentProps } from "@tanstack/react-router";
import { Link } from "@tanstack/react-router";
import { AlertTriangle, RotateCcw } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { m } from "@/paraglide/messages.js";

type RouteErrorProps = ErrorComponentProps & {
  authenticated?: boolean;
};

export function RouteError({ reset, authenticated = false }: RouteErrorProps) {
  return (
    <main className="flex min-h-dvh items-center justify-center bg-background p-6">
      <Empty className="max-w-lg border border-border bg-card">
        <EmptyMedia variant="icon">
          <AlertTriangle />
        </EmptyMedia>
        <EmptyHeader>
          <EmptyTitle>
            {authenticated ? m.auth_route_error_title() : m.route_error_title()}
          </EmptyTitle>
          <EmptyDescription>
            {authenticated
              ? m.auth_route_error_description()
              : m.route_error_description()}
          </EmptyDescription>
        </EmptyHeader>
        <EmptyContent className="flex-row flex-wrap justify-center">
          <Button type="button" onClick={reset}>
            <RotateCcw data-icon="inline-start" />
            {m.common_retry()}
          </Button>
          <Button asChild variant="outline">
            <Link to={authenticated ? "/login" : "/"}>
              {authenticated ? m.common_go_to_login() : m.common_back_home()}
            </Link>
          </Button>
        </EmptyContent>
      </Empty>
    </main>
  );
}
