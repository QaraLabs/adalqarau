import { Region } from "@proto/shared/v1/shared_pb";
import { describe, expect, it } from "vitest";
import { getRegionAccessChoice } from "./bindings";

describe("region access choice", () => {
  it("names the access to every region, which an empty list also gives", () => {
    expect(getRegionAccessChoice([])).toEqual([Region.UNSPECIFIED]);
    expect(getRegionAccessChoice([Region.UNSPECIFIED, Region.ASTANA])).toEqual([
      Region.UNSPECIFIED,
    ]);
  });

  it("keeps a list of regions", () => {
    expect(getRegionAccessChoice([Region.ASTANA, Region.ABAI])).toEqual([
      Region.ASTANA,
      Region.ABAI,
    ]);
  });
});
