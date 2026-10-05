import { createFileRoute, lazyRouteComponent } from "@tanstack/react-router";

// DEV-only concept lab page; see `lab.tsx` for the production gate.
export const Route = createFileRoute("/lab/")({
  component: import.meta.env.DEV
    ? lazyRouteComponent(() => import("./-lab/index-page"), "LabIndexPage")
    : NotAvailable,
});

function NotAvailable() {
  return null;
}
