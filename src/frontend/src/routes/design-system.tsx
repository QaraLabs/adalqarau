import {
  createFileRoute,
  lazyRouteComponent,
  notFound,
} from "@tanstack/react-router";

// Development-only design system reference: the DESIGN.md tokens and every
// kit component in its themed state. It is developer documentation, so its
// copy is English only and it follows the same production gate as `/lab`.
export const Route = createFileRoute("/design-system")({
  beforeLoad: () => {
    if (!import.meta.env.DEV) throw notFound();
  },
  head: () => ({ meta: [{ name: "robots", content: "noindex" }] }),
  component: import.meta.env.DEV
    ? lazyRouteComponent(
        () => import("./-design-system/page"),
        "DesignSystemPage",
      )
    : NotAvailable,
});

function NotAvailable() {
  return null;
}
