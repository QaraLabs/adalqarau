import { describe, expect, it } from "vitest";
import { render } from "vitest-browser-react";
import { TestingFeatureBadge } from "@/components/testing-feature-badge";
import { m } from "@/paraglide/messages.js";

describe("TestingFeatureBadge", () => {
  it("shows a consistent testing label and explanation", async () => {
    const screen = await render(<TestingFeatureBadge />);

    const badge = screen.getByTestId("testing-feature-badge");
    await expect.element(badge).toBeVisible();
    await expect.element(badge).toHaveTextContent(m.common_testing());
    await expect
      .element(badge)
      .toHaveAttribute("title", m.testing_feature_explanation());
  });
});
