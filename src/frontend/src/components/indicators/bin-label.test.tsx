import type { PropsWithChildren } from "react";
import { create } from "@bufbuild/protobuf";
import { SearchCompaniesResponseSchema } from "@proto/company_indicators/v1/company_indicators_pb";
import { renderToStaticMarkup } from "react-dom/server";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { overwriteGetLocale } from "@/paraglide/runtime.js";
import { BinLabel } from "./bin-label";

const search = vi.hoisted(() => vi.fn());
vi.mock("@/lib/api/company-indicators", () => ({ useSearchCompanies: search }));
vi.mock("@/lib/auth-context", () => ({
  useAuth: () => ({ isAuthenticated: true }),
}));
vi.mock("@/components/ui/popover", () => {
  const Container = ({ children }: PropsWithChildren) => <div>{children}</div>;
  return {
    Popover: Container,
    PopoverTrigger: Container,
    PopoverContent: Container,
  };
});

beforeEach(() => {
  search.mockReset();
  overwriteGetLocale(() => "en");
});

describe("BinLabel", () => {
  it("does not request the company list before interaction or display a different BIN's cached name", () => {
    search.mockReturnValue({
      data: create(SearchCompaniesResponseSchema, {
        companies: [
          { company: { bin: "111111111111", name: "Unrelated company" } },
          { company: { bin: "222222222222", name: "Requested company" } },
        ],
      }),
    });
    const html = renderToStaticMarkup(<BinLabel bin="222222222222" />);
    expect(search).toHaveBeenCalledWith({ query: "222222222222" }, false);
    expect(html).toContain("Requested company");
    expect(html).not.toContain("Unrelated company");

    expect(renderToStaticMarkup(<BinLabel bin="333333333333" />)).not.toContain(
      "Unrelated company",
    );
  });
});
