import { expect, test } from "vitest";
import { render } from "vitest-browser-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";

test("button renders an asChild link with button styling metadata", async () => {
  const screen = await render(
    <Button asChild variant="outline" size="sm">
      <a href="/reports">Reports</a>
    </Button>,
  );

  const link = screen.getByRole("link", { name: "Reports" });

  await expect.element(link).toHaveAttribute("href", "/reports");
  await expect.element(link).toHaveAttribute("data-slot", "button");
  await expect.element(link).toHaveAttribute("data-variant", "outline");
  await expect.element(link).toHaveAttribute("data-size", "sm");
});

test("badge renders an asChild link with selected variant metadata", async () => {
  const screen = await render(
    <Badge asChild variant="secondary">
      <a href="/companies/bin/123">BIN 123</a>
    </Badge>,
  );

  const link = screen.getByRole("link", { name: "BIN 123" });

  await expect.element(link).toHaveAttribute("href", "/companies/bin/123");
  await expect.element(link).toHaveAttribute("data-slot", "badge");
  await expect.element(link).toHaveAttribute("data-variant", "secondary");
});

test("input derives its form name from id when name is omitted", async () => {
  const screen = await render(
    <Input id="customer-bin" aria-label="Customer" />,
  );

  const input = screen.getByLabelText("Customer");

  await expect.element(input).toHaveAttribute("name", "customer-bin");
});

test("field error de-duplicates repeated messages", async () => {
  const screen = await render(
    <FieldError
      errors={[
        { message: "Required" },
        { message: "Required" },
        { message: "Use at least 12 digits" },
      ]}
    />,
  );

  await expect.element(screen.getByRole("alert")).toBeInTheDocument();
  await expect.element(screen.getByText("Required")).toBeInTheDocument();
  await expect
    .element(screen.getByText("Use at least 12 digits"))
    .toBeInTheDocument();
  expect(document.querySelectorAll("li")).toHaveLength(2);
});
