import { expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import { m } from "@/paraglide/messages.js";
import { CompanyGraphSection } from "./company-graph";

const mocks = vi.hoisted(() => ({
  graph: {
    data: undefined,
    isError: true,
    isLoading: false,
    refetch: vi.fn(),
  },
}));

vi.mock("@/lib/api/visualization", () => ({
  useCompanyGraph: () => mocks.graph,
  usePublicIndicatorsByYear: () => ({
    data: {
      indicators: [
        {
          indicator: "PARTNERSHIP_INTENSITY",
          years: [{ year: 2025, count: 1 }],
        },
        {
          indicator: "JOINT_BIDDERS",
          years: [{ year: 2025, count: 1 }],
        },
      ],
    },
  }),
}));

test("CompanyGraph shows a retryable error instead of treating transport failure as empty data", async () => {
  const screen = await render(<CompanyGraphSection />);

  await expect
    .element(screen.getByText(m.company_graph_load_error()))
    .toBeInTheDocument();
  expect(document.body.textContent).not.toContain(m.company_graph_empty());

  await screen.getByRole("button", { name: m.common_retry() }).click();
  expect(mocks.graph.refetch).toHaveBeenCalledOnce();
});
