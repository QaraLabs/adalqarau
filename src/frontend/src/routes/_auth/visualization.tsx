import { createFileRoute, redirect } from "@tanstack/react-router";
import { statisticsSearchSchema } from "./statistics";

/**
 * Former address of the statistics page. Kept so bookmarks and shared links
 * keep working; every tab and filter carries over.
 */
export const Route = createFileRoute("/_auth/visualization")({
  validateSearch: statisticsSearchSchema,
  beforeLoad: ({ search }) => {
    throw redirect({ to: "/statistics", search });
  },
});
