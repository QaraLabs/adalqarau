import { expect, test, vi } from "vitest";
import { render } from "vitest-browser-react";
import {
  StatusActions,
  StatusBadge,
} from "@/components/indicators/status-actions";
import { setLocale } from "@/paraglide/runtime.js";
import { IndicatorStatus } from "@/shared/api/proto";

test("renders localized status labels and falls back for unknown statuses", async () => {
  setLocale("en", { reload: false });

  const screen = await render(
    <div>
      <StatusBadge status={IndicatorStatus.IN_PROGRESS} />
      <StatusBadge status={99} />
    </div>,
  );

  await expect.element(screen.getByText("In progress")).toBeVisible();
  await expect.element(screen.getByText("99")).toBeVisible();
});

test("shows assignee and reason details in the status tooltip", async () => {
  setLocale("en", { reload: false });

  const screen = await render(
    <StatusBadge
      status={IndicatorStatus.DONE}
      assignedToName="Dana Analyst"
      reason="Evidence was reviewed"
    />,
  );

  await screen.getByText("Resolved").hover();

  await vi.waitFor(() => {
    expect(document.body.textContent).toContain("Resolved: Dana Analyst");
    expect(document.body.textContent).toContain("Evidence was reviewed");
  });
});

test("disables the actions trigger when requested", async () => {
  setLocale("en", { reload: false });

  const screen = await render(
    <StatusActions
      currentStatus={IndicatorStatus.IN_REVIEW}
      onStatusChange={vi.fn()}
      disabled
    />,
  );

  await expect
    .element(screen.getByRole("button", { name: "Actions" }))
    .toBeDisabled();
});

test("emits direct status transitions from the actions menu", async () => {
  setLocale("en", { reload: false });
  const onStatusChange = vi.fn();
  const screen = await render(
    <StatusActions
      currentStatus={IndicatorStatus.DONE}
      onStatusChange={onStatusChange}
      disabled={false}
    />,
  );

  await screen.getByRole("button", { name: "Actions" }).click();
  await screen.getByText("Take to work").click();

  expect(onStatusChange).toHaveBeenCalledWith(IndicatorStatus.IN_PROGRESS);
});

test("requires a reason for resolved and rejected transitions", async () => {
  setLocale("en", { reload: false });
  const onStatusChange = vi.fn();
  const screen = await render(
    <StatusActions
      currentStatus={IndicatorStatus.IN_REVIEW}
      onStatusChange={onStatusChange}
      disabled={false}
    />,
  );

  await screen.getByRole("button", { name: "Actions" }).click();
  await screen.getByText("Resolved").click();
  await expect.element(screen.getByText("Provide a reason")).toBeVisible();
  await screen
    .getByPlaceholder("Enter a reason...")
    .fill("Checked source data");
  await screen.getByRole("button", { name: "Save" }).click();

  expect(onStatusChange).toHaveBeenCalledWith(
    IndicatorStatus.DONE,
    "Checked source data",
  );
});

test("only offers return to review outside the review status", async () => {
  setLocale("en", { reload: false });
  const screen = await render(
    <StatusActions
      currentStatus={IndicatorStatus.IN_REVIEW}
      onStatusChange={vi.fn()}
      disabled={false}
    />,
  );

  await screen.getByRole("button", { name: "Actions" }).click();

  expect(screen.container.textContent).not.toContain("Back to review");
});
