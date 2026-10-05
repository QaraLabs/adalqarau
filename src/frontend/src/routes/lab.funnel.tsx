import { createFileRoute, lazyRouteComponent } from "@tanstack/react-router";

// DEV-only concept lab page; see `lab.tsx` for the production gate.
export const Route = createFileRoute("/lab/funnel")({
  component: import.meta.env.DEV
    ? lazyRouteComponent(() => import("./-lab/funnel-page"), "FunnelPage")
    : NotAvailable,
});

function NotAvailable() {
  return null;
}
