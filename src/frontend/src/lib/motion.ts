/**
 * Whether the visitor asked the system for less motion. Canvas drawings read
 * it when they draw; CSS uses the media query itself.
 */
export function prefersReducedMotion() {
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}
