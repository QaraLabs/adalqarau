import { createFileRoute, lazyRouteComponent } from "@tanstack/react-router";

// DEV-only concept lab page; see `lab.tsx` for the production gate.
export const Route = createFileRoute("/lab/explanation")({
  component: import.meta.env.DEV
    ? lazyRouteComponent(
        () => import("./-lab/explanation-page"),
        "ExplanationPage",
      )
    : NotAvailable,
});

function NotAvailable() {
  return null;
}
