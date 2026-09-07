import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import { TooltipProvider } from "@/components/ui/tooltip";
import { TruCodeLabel } from "./tru-code-label";

describe("TruCodeLabel", () => {
  it("keeps source codes visible and exposes their name to keyboard users", () => {
    for (const code of ["222923.200.000000", "222923200000000", "2229"]) {
      const html = renderToStaticMarkup(
        <TooltipProvider>
          <TruCodeLabel code={code} name="Товары" />
        </TooltipProvider>,
      );
      expect(html).toContain(`aria-label="${code}: Товары"`);
      expect(html).toContain("decoration-dotted");
      expect(html).toContain(`>${code}</button>`);
    }
    expect(renderToStaticMarkup(<TruCodeLabel />)).toBe("—");
  });
});
