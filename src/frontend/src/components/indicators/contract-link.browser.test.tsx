import { expect, test } from "vitest";
import { render } from "vitest-browser-react";
import { ContractLink } from "@/components/indicators/contract-link";

test("links to the public Goszakup contract page", async () => {
  const screen = await render(<ContractLink id={123456789n} />);
  const link = screen.getByRole("link", { name: "123456789" });

  await expect
    .element(link)
    .toHaveAttribute(
      "href",
      "https://goszakup.gov.kz/ru/egzcontract/cpublic/show/123456789",
    );
  await expect.element(link).toHaveAttribute("target", "_blank");
  await expect.element(link).toHaveAttribute("rel", "noopener noreferrer");
});

test("uses a custom label when provided", async () => {
  const screen = await render(<ContractLink id="abc" label="Open contract" />);

  await expect
    .element(screen.getByRole("link", { name: "Open contract" }))
    .toBeVisible();
});
