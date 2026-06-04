import { expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import { PublicIndicatorSections } from "@/components/landing/public-indicator-sections";
import { m } from "@/paraglide/messages.js";
import { setLocale } from "@/paraglide/runtime.js";

vi.mock("@/shared/api/indicators/public-indicators", () => ({
  DeviationType: {
    OVERPRICED: 1,
    UNDERPRICED: 2,
  },
  usePublicAcceleratedPayments: () => ({ data: undefined, isLoading: false }),
  usePublicAnomalousPrices: () => ({ data: undefined, isLoading: false }),
  usePublicContractFragmentations: () => ({
    data: undefined,
    isLoading: false,
  }),
  usePublicContractSumIncreases: () => ({ data: undefined, isLoading: false }),
  usePublicJointBidders: () => ({ data: undefined, isLoading: false }),
  usePublicMinimalDumpingContracts: () => ({
    data: undefined,
    isLoading: false,
  }),
  usePublicMinimalDumpingFaktTradeMethods: () => ({ data: undefined }),
  usePublicPartnershipIntensities: () => ({
    data: undefined,
    isLoading: false,
  }),
  usePublicSuperDumpingContracts: () => ({ data: undefined, isLoading: false }),
  usePublicSuperDumpingFaktTradeMethods: () => ({ data: undefined }),
}));

test("renders public indicator tabs with the first indicator panel", async () => {
  setLocale("en", { reload: false });

  const screen = await render(<PublicIndicatorSections initialYear={2019} />);

  await expect
    .element(
      screen.getByRole("heading", {
        name: m.public_indicators_title(),
      }),
    )
    .toBeVisible();
  await expect
    .element(
      screen.getByRole("tab", {
        name: m.indicator_contract_sum_increase(),
      }),
    )
    .toHaveAttribute("aria-selected", "true");
  await expect
    .element(
      screen.getByRole("tab", {
        name: m.indicator_joint_bidders(),
      }),
    )
    .toBeVisible();
  await expect
    .element(screen.getByText(m.public_indicators_main_contract()))
    .toBeVisible();
});
