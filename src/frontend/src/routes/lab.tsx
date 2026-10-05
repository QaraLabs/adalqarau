import {
  createFileRoute,
  lazyRouteComponent,
  notFound,
} from "@tanstack/react-router";

// Development-only concept lab with synthetic data. It lives outside `_auth`
// so it renders without the backend or a login. Production builds must not
// expose it: `beforeLoad` answers not found for this route and every child,
// and each component is a DEV-only dynamic import, so the bundler drops the
// lab modules, fixtures and messages from production output.
export const Route = createFileRoute("/lab")({
  beforeLoad: () => {
    if (!import.meta.env.DEV) throw notFound();
  },
  head: () => ({ meta: [{ name: "robots", content: "noindex" }] }),
  component: import.meta.env.DEV
    ? lazyRouteComponent(() => import("./-lab/lab-layout"), "LabLayout")
    : NotAvailable,
});

function NotAvailable() {
  return null;
}
