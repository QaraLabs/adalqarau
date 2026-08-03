import { expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import { m } from "@/paraglide/messages.js";
import { IndicatorLayout } from "./indicator-layout";

test("indicator content shows a retryable error instead of empty data", async () => {
  const onRetry = vi.fn();
  const screen = await render(
    <IndicatorLayout.Content isLoading={false} isError onRetry={onRetry}>
      <p>Нет данных</p>
    </IndicatorLayout.Content>,
  );

  await expect
    .element(screen.getByText(m.contract_history_error()))
    .toBeInTheDocument();
  expect(document.body.textContent).not.toContain("Нет данных");

  await screen.getByRole("button", { name: m.common_retry() }).click();
  expect(onRetry).toHaveBeenCalledOnce();
});
