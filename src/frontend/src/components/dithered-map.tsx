import { useLayoutEffect, useRef, useState } from "react";
import kazakhstanUrl from "@/assets/kazakhstan.svg";
import { prefersReducedMotion } from "@/lib/motion";
import { cn } from "@/lib/utils";

const MASK_WIDTH = 1000;
const MASK_HEIGHT = 549;
const CELL_SIZE = 4;
// Cells this close to the outline never light up.
const HIGHLIGHT_MARGIN = 3;

/**
 * Decorative pixel map of Kazakhstan with a few cells that brighten and fade,
 * standing in for records that surface as signals. It draws in the element's
 * text colour, so it follows the theme and stays neutral: colour is reserved
 * for data and risk.
 */
export function DitheredMap({ className }: { className?: string }) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [isReady, setIsReady] = useState(false);

  useLayoutEffect(() => {
    const canvas = canvasRef.current;
    const context = canvas?.getContext("2d", { alpha: true });

    if (!canvas || !context) {
      return;
    }

    const maskCanvas = document.createElement("canvas");
    const maskContext = maskCanvas.getContext("2d", {
      willReadFrequently: true,
    });
    const maskImage = new Image();
    const reduceMotion = prefersReducedMotion();
    let animationFrame = 0;
    let lastFrame = -Infinity;
    let isVisible = true;
    let image: ImageData | undefined;
    let mask: ImageData | undefined;
    let hasDrawn = false;

    const cellHash = (x: number, y: number) => {
      const value = Math.sin(x * 127.1 + y * 311.7) * 43_758.545_312_3;

      return value - Math.floor(value);
    };

    const isInsideMask = (horizontal: number, vertical: number) => {
      if (
        !mask ||
        horizontal < 0 ||
        horizontal > 1 ||
        vertical < 0 ||
        vertical > 1
      ) {
        return false;
      }

      const maskX = Math.min(
        MASK_WIDTH - 1,
        Math.floor(horizontal * MASK_WIDTH),
      );
      const maskY = Math.min(
        MASK_HEIGHT - 1,
        Math.floor(vertical * MASK_HEIGHT),
      );

      return mask.data[(maskY * MASK_WIDTH + maskX) * 4 + 3] >= 128;
    };

    const isClearOfBorder = (
      horizontal: number,
      vertical: number,
      mapWidth: number,
      mapHeight: number,
    ) => {
      for (let dy = -HIGHLIGHT_MARGIN; dy <= HIGHLIGHT_MARGIN; dy += 1) {
        for (let dx = -HIGHLIGHT_MARGIN; dx <= HIGHLIGHT_MARGIN; dx += 1) {
          if (
            !isInsideMask(horizontal + dx / mapWidth, vertical + dy / mapHeight)
          ) {
            return false;
          }
        }
      }

      return true;
    };

    // Precomputed per-pixel map classification for the current canvas size:
    // 0 = outside mask, 1 = border, 2 = inside near border, 3 = inside clear of border.
    let cellKinds: Uint8Array | null = null;
    let fillColor = "";

    const refreshFillColor = () => {
      fillColor = getComputedStyle(canvas).color;
    };

    const rebuildCellKinds = (width: number, height: number) => {
      if (width === 0 || height === 0 || !mask) {
        cellKinds = null;
        return;
      }
      const kinds = new Uint8Array(width * height);
      const mapWidth = Math.min(width, height * (MASK_WIDTH / MASK_HEIGHT));
      const mapHeight = mapWidth * (MASK_HEIGHT / MASK_WIDTH);
      const mapLeft = (width - mapWidth) / 2;
      const mapTop = (height - mapHeight) / 2;

      for (let y = 0; y < height; y += 1) {
        const vertical = (y - mapTop) / mapHeight;
        if (vertical < 0 || vertical > 1) {
          continue;
        }
        const rowOffset = y * width;
        for (let x = 0; x < width; x += 1) {
          const horizontal = (x - mapLeft) / mapWidth;
          if (!isInsideMask(horizontal, vertical)) {
            continue;
          }
          const isBorder =
            !isInsideMask(horizontal - 1 / mapWidth, vertical) ||
            !isInsideMask(horizontal + 1 / mapWidth, vertical) ||
            !isInsideMask(horizontal, vertical - 1 / mapHeight) ||
            !isInsideMask(horizontal, vertical + 1 / mapHeight);
          if (isBorder) {
            kinds[rowOffset + x] = 1;
          } else if (
            isClearOfBorder(horizontal, vertical, mapWidth, mapHeight)
          ) {
            kinds[rowOffset + x] = 3;
          } else {
            kinds[rowOffset + x] = 2;
          }
        }
      }
      cellKinds = kinds;
    };

    const draw = (time: number) => {
      const { width, height } = canvas;

      if (width === 0 || height === 0 || !mask) {
        return;
      }
      if (!cellKinds || cellKinds.length !== width * height) {
        rebuildCellKinds(width, height);
      }
      if (!cellKinds) {
        return;
      }
      if (!fillColor) {
        refreshFillColor();
      }

      image ??= context.createImageData(width, height);
      image.data.fill(0);
      const highlightCycle = (time * 0.001) / 1.8;
      const cycle = Math.floor(highlightCycle);
      const cycleProgress = highlightCycle - cycle;
      const blend = cycleProgress ** 2 * (3 - 2 * cycleProgress);

      for (let y = 0; y < height; y += 1) {
        const rowOffset = y * width;
        for (let x = 0; x < width; x += 1) {
          const kind = cellKinds[rowOffset + x];
          if (kind === 0) {
            continue;
          }
          let alpha = kind === 1 ? 120 : 34;
          if (kind === 3) {
            const currentHighlight =
              cellHash(x + cycle * 101, y - cycle * 53) > 0.99;
            const nextHighlight =
              cellHash(x + (cycle + 1) * 101, y - (cycle + 1) * 53) > 0.99;
            if (currentHighlight || nextHighlight) {
              const brightness = Math.sqrt(
                (currentHighlight ? 1 - blend : 0) +
                  (nextHighlight ? blend : 0),
              );
              alpha = Math.max(alpha, Math.round(34 + brightness * 221));
            }
          }
          // Only alpha matters here; the colour is applied below.
          image.data[(rowOffset + x) * 4 + 3] = alpha;
        }
      }

      context.putImageData(image, 0, 0);
      context.globalCompositeOperation = "source-in";
      context.fillStyle = fillColor;
      context.fillRect(0, 0, width, height);
      context.globalCompositeOperation = "source-over";

      if (!hasDrawn) {
        hasDrawn = true;
        setIsReady(true);
      }
    };

    const resize = () => {
      const width = Math.max(1, Math.ceil(canvas.clientWidth / CELL_SIZE));
      const height = Math.max(1, Math.ceil(canvas.clientHeight / CELL_SIZE));

      if (canvas.width !== width || canvas.height !== height) {
        canvas.width = width;
        canvas.height = height;
        image = context.createImageData(width, height);
        context.imageSmoothingEnabled = false;
      }
      rebuildCellKinds(width, height);
      refreshFillColor();

      draw(reduceMotion ? 0 : performance.now());
    };

    const tick = (time: number) => {
      if (time - lastFrame >= 83) {
        draw(time);
        lastFrame = time;
      }

      animationFrame = window.requestAnimationFrame(tick);
    };

    const start = () => {
      if (
        reduceMotion ||
        animationFrame !== 0 ||
        !isVisible ||
        document.hidden
      ) {
        return;
      }

      animationFrame = window.requestAnimationFrame(tick);
    };

    const stop = () => {
      window.cancelAnimationFrame(animationFrame);
      animationFrame = 0;
    };

    const handleVisibilityChange = () => {
      if (document.hidden) {
        stop();
      } else {
        start();
      }
    };

    const resizeObserver = new ResizeObserver(resize);
    const intersectionObserver = new IntersectionObserver(([entry]) => {
      isVisible = entry?.isIntersecting ?? true;

      if (isVisible) {
        start();
      } else {
        stop();
      }
    });
    // A theme switch changes the text colour without resizing the canvas, so
    // redraw once to pick it up even when animation is off.
    const themeObserver = new MutationObserver(() => {
      refreshFillColor();
      draw(reduceMotion ? 0 : performance.now());
    });

    resizeObserver.observe(canvas);
    intersectionObserver.observe(canvas);
    themeObserver.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ["class", "data-theme"],
    });
    document.addEventListener("visibilitychange", handleVisibilityChange);
    maskImage.onload = () => {
      if (!maskContext) {
        return;
      }

      maskCanvas.width = MASK_WIDTH;
      maskCanvas.height = MASK_HEIGHT;
      maskContext.drawImage(maskImage, 0, 0, MASK_WIDTH, MASK_HEIGHT);
      mask = maskContext.getImageData(0, 0, MASK_WIDTH, MASK_HEIGHT);
      resize();
      start();
    };
    maskImage.src = kazakhstanUrl;
    resize();

    return () => {
      stop();
      maskImage.onload = null;
      resizeObserver.disconnect();
      intersectionObserver.disconnect();
      themeObserver.disconnect();
      document.removeEventListener("visibilitychange", handleVisibilityChange);
    };
  }, []);

  return (
    <canvas
      ref={canvasRef}
      aria-hidden="true"
      className={cn(
        "pointer-events-none [image-rendering:pixelated] transition-opacity duration-700",
        isReady ? "opacity-100" : "opacity-0",
        className,
      )}
    />
  );
}
