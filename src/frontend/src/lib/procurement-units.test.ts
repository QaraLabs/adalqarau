import { describe, expect, it } from "vitest";
import { procurementUnitLabel } from "./procurement-units";

describe("procurementUnitLabel", () => {
  it("decodes service units without joining their code to the quantity", () => {
    expect(procurementUnitLabel("5114", "ru")).toBe("Одна услуга");
    expect(procurementUnitLabel("5114", "kk")).not.toMatch(/5114|услуга/);
    expect(procurementUnitLabel(undefined, "ru")).toBe("—");
    expect(procurementUnitLabel("unknown-unit", "ru")).toContain(
      "unknown-unit",
    );
    expect(procurementUnitLabel("unknown-unit", "ru")).not.toBe("unknown-unit");
  });
});
