import { createFileRoute, redirect } from "@tanstack/react-router";

export const Route = createFileRoute("/_auth/dev")({
  beforeLoad: () => {
    throw redirect({ to: "/visualization" });
  },
});
