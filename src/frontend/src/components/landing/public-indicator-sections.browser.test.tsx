import { expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import { PublicIndicatorSections } from "@/components/landing/public-indicator-sections";
import { m } from "@/paraglide/messages.js";
import { setLocale } from "@/paraglide/runtime.js";

const hooks = vi.hoisted(() => ({
  superContracts: vi.fn(() => ({ data: undefined, isLoading: false })),
  superMethods: vi.fn(() => ({ data: undefined })),
  minimalContracts: vi.fn(() => ({ data: undefined, isLoading: false })),
  minimalMethods: vi.fn(() => ({ data: undefined })),
}));

vi.mock("@/lib/api/indicators/public-indicators", () => ({
  DeviationType: { OVERPRICED: 1, UNDERPRICED: 2 },
  usePublicAcceleratedPayments: () => ({ data: undefined, isLoading: false }),
  usePublicAnomalousPrices: () => ({ data: undefined, isLoading: false }),
  usePublicContractFragmentations: () => ({
    data: undefined,
    isLoading: false,
  }),
  usePublicContractSumIncreases: () => ({ data: undefined, isLoading: false }),
  usePublicJointBidders: () => ({ data: undefined, isLoading: false }),
  usePublicMinimalDumpingContracts: hooks.minimalContracts,
  usePublicMinimalDumpingFaktTradeMethods: hooks.minimalMethods,
  usePublicPartnershipIntensities: () => ({
    data: undefined,
    isLoading: false,
  }),
  usePublicSuperDumpingContracts: hooks.superContracts,
  usePublicSuperDumpingFaktTradeMethods: hooks.superMethods,
}));

test("renders public indicator tabs with the first indicator panel", async () => {
  setLocale("en", { reload: false });
  const screen = await render(<PublicIndicatorSections initialYear={2019} />);
  await expect
    .element(screen.getByRole("heading", { name: m.public_indicators_title() }))
    .toBeVisible();
  await expect
    .element(
      screen.getByRole("tab", { name: m.indicator_contract_sum_increase() }),
    )
    .toHaveAttribute("aria-selected", "true");
  await expect
    .element(screen.getByRole("tab", { name: m.indicator_joint_bidders() }))
    .toBeVisible();
  await expect
    .element(screen.getByText(m.public_indicators_main_contract()))
    .toBeVisible();
});

test("runs only the selected dumping API family", async () => {
  hooks.superContracts.mockClear();
  hooks.superMethods.mockClear();
  hooks.minimalContracts.mockClear();
  hooks.minimalMethods.mockClear();
  setLocale("en", { reload: false });
  const screen = await render(<PublicIndicatorSections initialYear={2019} />);

  await screen.getByRole("tab", { name: m.indicator_super_dumping() }).click();
  expect(hooks.superContracts).toHaveBeenCalledTimes(1);
  expect(hooks.superMethods).toHaveBeenCalledTimes(1);
  expect(hooks.minimalContracts).not.toHaveBeenCalled();
  expect(hooks.minimalMethods).not.toHaveBeenCalled();
  expect(hooks.superContracts).toHaveBeenCalledWith(
    expect.objectContaining({ year: 2019, pagination: { page: 1, limit: 20 } }),
  );
});
