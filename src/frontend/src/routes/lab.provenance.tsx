import { createFileRoute, lazyRouteComponent } from "@tanstack/react-router";

// DEV-only concept lab page; see `lab.tsx` for the production gate.
export const Route = createFileRoute("/lab/provenance")({
  component: import.meta.env.DEV
    ? lazyRouteComponent(
        () => import("./-lab/provenance-page"),
        "ProvenancePage",
      )
    : NotAvailable,
});

function NotAvailable() {
  return null;
}
