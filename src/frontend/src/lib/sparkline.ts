type Point = { x: number; y: number };

/**
 * Lays values out left to right on a zero-based scale that tops out at the
 * series' own maximum. Missing values leave a gap: the line is split into
 * separate segments instead of being drawn through an unknown year.
 */
export function sparklineGeometry(
  values: readonly (number | undefined)[],
  width: number,
  height: number,
  padding: number,
) {
  const max = Math.max(0, ...values.map((value) => value ?? 0));
  const step =
    values.length > 1 ? (width - 2 * padding) / (values.length - 1) : 0;
  const points = values.map((value, index): Point | undefined =>
    value === undefined
      ? undefined
      : {
          x: values.length > 1 ? padding + index * step : width / 2,
          y:
            height -
            padding -
            (max > 0 ? (value / max) * (height - 2 * padding) : 0),
        },
  );

  const segments: Point[][] = [];
  let current: Point[] = [];
  for (const point of points) {
    if (point) {
      current.push(point);
    } else if (current.length > 0) {
      segments.push(current);
      current = [];
    }
  }
  if (current.length > 0) segments.push(current);

  return { points, segments };
}
