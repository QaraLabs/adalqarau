import type { NodeDatum } from "./graph-model";
import { hasPosition } from "./graph-model";

export interface Point {
  x: number;
  y: number;
}

export interface ViewportTransform extends Point {
  scale: number;
}

export interface ViewportSize {
  width: number;
  height: number;
}

export const MIN_GRAPH_SCALE = 0.45;
export const MAX_GRAPH_SCALE = 8;

export function worldToScreen(
  point: Point,
  transform: ViewportTransform,
): Point {
  return {
    x: point.x * transform.scale + transform.x,
    y: point.y * transform.scale + transform.y,
  };
}

export function screenToWorld(
  point: Point,
  transform: ViewportTransform,
): Point {
  return {
    x: (point.x - transform.x) / transform.scale,
    y: (point.y - transform.y) / transform.scale,
  };
}

export function clampZoom(scale: number) {
  return Math.min(Math.max(scale, MIN_GRAPH_SCALE), MAX_GRAPH_SCALE);
}

export function zoomAroundPoint(
  transform: ViewportTransform,
  factor: number,
  center: Point,
): ViewportTransform {
  const scale = clampZoom(transform.scale * factor);
  const ratio = scale / transform.scale;
  return {
    scale,
    x: center.x - (center.x - transform.x) * ratio,
    y: center.y - (center.y - transform.y) * ratio,
  };
}

export function fitBounds(
  nodes: NodeDatum[],
  size: ViewportSize,
  padding = 36,
): ViewportTransform | null {
  const points = nodes.filter(
    (node): node is NodeDatum & { x: number; y: number } => hasPosition(node),
  );
  if (points.length === 0) return null;

  const xs = points.map((node) => node.x);
  const ys = points.map((node) => node.y);
  const minX = Math.min(...xs);
  const maxX = Math.max(...xs);
  const minY = Math.min(...ys);
  const maxY = Math.max(...ys);
  const graphWidth = Math.max(maxX - minX, 1);
  const graphHeight = Math.max(maxY - minY, 1);
  const scale = Math.max(
    MIN_GRAPH_SCALE,
    Math.min(
      (size.width - padding * 2) / graphWidth,
      (size.height - padding * 2) / graphHeight,
      2.4,
    ),
  );

  return {
    scale,
    x: size.width / 2 - ((minX + maxX) / 2) * scale,
    y: size.height / 2 - ((minY + maxY) / 2) * scale,
  };
}

export function hitTest(
  nodes: NodeDatum[],
  point: Point,
  transform: ViewportTransform,
  radiusForNode: (node: NodeDatum) => number,
) {
  return (
    nodes.find((node) => {
      if (!hasPosition(node)) return false;
      const screen = worldToScreen(node, transform);
      const radius = Math.max(radiusForNode(node) * transform.scale, 4);
      const dx = screen.x - point.x;
      const dy = screen.y - point.y;
      return dx * dx + dy * dy <= radius * radius;
    }) ?? null
  );
}
