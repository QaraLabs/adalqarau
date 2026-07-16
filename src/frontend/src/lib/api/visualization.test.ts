import { GraphType } from "@proto/visualization/v1/visualization_pb";
import { describe, expect, it, vi } from "vitest";
import { requestCompanyGraph } from "./visualization";

describe("CompanyGraph transport", () => {
  it("always requests the authenticated private transport with the complete filter", async () => {
    const response = { nodes: [], edges: [] };
    const getCompanyGraph = vi.fn().mockResolvedValue(response);
    const transportFactory = vi.fn(() => ({ getCompanyGraph }));

    await expect(
      requestCompanyGraph(
        {
          graphType: GraphType.JOINT_BIDDERS,
          year: 2025,
          focusBin: "123456789012",
        },
        transportFactory,
      ),
    ).resolves.toBe(response);

    expect(transportFactory).toHaveBeenCalledOnce();
    expect(transportFactory).toHaveBeenCalledWith({ private: true });
    expect(getCompanyGraph).toHaveBeenCalledWith({
      graphType: GraphType.JOINT_BIDDERS,
      year: 2025,
      focusBin: "123456789012",
    });
  });
});
