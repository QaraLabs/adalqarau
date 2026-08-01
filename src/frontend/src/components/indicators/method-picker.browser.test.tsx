import { expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import { MethodPicker } from "@/components/indicators/method-picker";
import { setLocale } from "@/paraglide/runtime.js";

const mocks = vi.hoisted(() => ({
  methods: undefined as Array<string> | undefined,
}));

vi.mock("@/lib/api/indicators/contract-fragmentation", () => ({
  useContractFragmentationFilterOptions: () => ({
    data: mocks.methods
      ? {
          options: { tradeMethods: mocks.methods },
        }
      : undefined,
  }),
}));

test("renders nothing when no methods are available", async () => {
  setLocale("en", { reload: false });
  mocks.methods = undefined;

  const screen = await render(
    <MethodPicker value={undefined} onChange={vi.fn()} disableInternalFetch />,
  );

  expect(screen.container.textContent).toBe("");
});

test("selects an externally supplied method", async () => {
  setLocale("en", { reload: false });
  const onChange = vi.fn();
  const screen = await render(
    <MethodPicker
      value={undefined}
      onChange={onChange}
      methods={["Open tender", "Single source"]}
    />,
  );

  await screen.getByRole("combobox").click();
  await screen.getByRole("option", { name: "Open tender" }).click();

  expect(onChange).toHaveBeenCalledWith("Open tender");
});

test("maps all methods and clear actions back to an empty value", async () => {
  setLocale("en", { reload: false });
  const onChange = vi.fn();
  const screen = await render(
    <MethodPicker
      value="Single source"
      onChange={onChange}
      methods={["Open tender", "Single source"]}
    />,
  );

  await screen.getByRole("combobox").click();
  await screen.getByRole("option", { name: "All methods" }).click();
  await screen.getByRole("button").click();

  expect(onChange).toHaveBeenNthCalledWith(1, undefined);
  expect(onChange).toHaveBeenNthCalledWith(2, undefined);
});

test("uses internally fetched methods when external methods are omitted", async () => {
  setLocale("en", { reload: false });
  mocks.methods = ["Fetched method"];
  const onChange = vi.fn();
  const screen = await render(
    <MethodPicker value={undefined} onChange={onChange} />,
  );

  await screen.getByRole("combobox").click();
  await screen.getByRole("option", { name: "Fetched method" }).click();

  expect(onChange).toHaveBeenCalledWith("Fetched method");
});
