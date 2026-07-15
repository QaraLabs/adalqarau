import { describe, expect, test } from "vitest";
import { buildGraphModel, hasResolvedEndpoints } from "./graph-model";
import {
  clampZoom,
  fitBounds,
  hitTest,
  screenToWorld,
  worldToScreen,
  zoomAroundPoint,
} from "./viewport";

const rawNodes = [
  { id: "a", name: "A", nodeType: "customer", value: 4n, regionId: 1 },
  { id: "b", name: "B", nodeType: "supplier", value: 9n, regionId: 2 },
];

describe("company graph model", () => {
  test("drops edges with missing endpoints and calculates degree", () => {
    const model = buildGraphModel(rawNodes, [
      { source: "a", target: "b", weight: 2n, percentage: 10 },
      { source: "a", target: "missing", weight: 1n, percentage: 5 },
    ]);
    expect(model.links).toHaveLength(1);
    expect(model.nodes.map((node) => node.degree)).toEqual([2, 1]);
    expect(hasResolvedEndpoints(model.links[0])).toBe(true);
  });
});

describe("company graph viewport", () => {
  test("fits empty and single-node models safely", () => {
    expect(fitBounds([], { width: 800, height: 700 })).toBeNull();
    const model = buildGraphModel(rawNodes.slice(0, 1), []);
    model.nodes[0].x = 10;
    model.nodes[0].y = 20;
    expect(fitBounds(model.nodes, { width: 800, height: 700 })).toEqual({
      scale: 2.4,
      x: 376,
      y: 302,
    });
  });

  test("fits large graphs below the interactive zoom floor", () => {
    const model = buildGraphModel(rawNodes, []);
    model.nodes[0].x = 0;
    model.nodes[0].y = 0;
    model.nodes[1].x = 4_000;
    model.nodes[1].y = 2_000;

    expect(fitBounds(model.nodes, { width: 800, height: 700 })?.scale).toBe(
      0.182,
    );
  });

  test("roundtrips transforms and keeps cursor position fixed while zooming", () => {
    const transform = { x: 25, y: -10, scale: 2 };
    const world = { x: 12, y: 8 };
    expect(screenToWorld(worldToScreen(world, transform), transform)).toEqual(
      world,
    );
    const center = { x: 100, y: 120 };
    const before = screenToWorld(center, transform);
    const zoomed = zoomAroundPoint(transform, 1.5, center);
    expect(screenToWorld(center, zoomed)).toEqual(before);
    expect(clampZoom(0)).toBe(0.45);
    expect(clampZoom(100)).toBe(8);
  });

  test("hit tests with a minimum screen radius", () => {
    const model = buildGraphModel(rawNodes.slice(0, 1), []);
    model.nodes[0].x = 10;
    model.nodes[0].y = 10;
    expect(
      hitTest(model.nodes, { x: 13, y: 10 }, { x: 0, y: 0, scale: 1 }, () => 1)
        ?.id,
    ).toBe("a");
    expect(
      hitTest(model.nodes, { x: 15, y: 10 }, { x: 0, y: 0, scale: 1 }, () => 1),
    ).toBeNull();
  });
});
