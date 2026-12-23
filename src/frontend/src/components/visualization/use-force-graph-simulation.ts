import type { Simulation } from "d3-force";
import {
  forceCenter,
  forceLink,
  forceManyBody,
  forceSimulation,
} from "d3-force";
import { useEffect, useRef } from "react";
import { prefersReducedMotion } from "@/lib/motion";
import type { LinkDatum, NodeDatum } from "./graph-model";

export function useForceGraphSimulation({
  nodes,
  links,
  width,
  height,
  onTick,
  onEnd,
}: {
  nodes: NodeDatum[];
  links: LinkDatum[];
  width: number;
  height: number;
  onTick: () => void;
  onEnd: () => void;
}) {
  const simulationRef = useRef<Simulation<NodeDatum, LinkDatum> | null>(null);
  const frameRef = useRef(0);

  useEffect(() => {
    simulationRef.current?.stop();
    const simulation = forceSimulation(nodes)
      .force(
        "link",
        forceLink<NodeDatum, LinkDatum>(links)
          .id((node) => node.id)
          .distance(24)
          .strength(0.7),
      )
      .force("charge", forceManyBody().strength(-26))
      .force("center", forceCenter(width / 2, height / 2))
      .alphaDecay(0.06)
      .on("tick", () => {
        cancelAnimationFrame(frameRef.current);
        frameRef.current = requestAnimationFrame(onTick);
      })
      .on("end", onEnd);

    if (prefersReducedMotion()) {
      // Settle the layout before the first drawing instead of moving into it.
      simulation.stop();
      while (simulation.alpha() >= simulation.alphaMin()) simulation.tick();
      onEnd();
    }

    simulationRef.current = simulation;
    return () => {
      simulation.stop();
      cancelAnimationFrame(frameRef.current);
    };
  }, [height, links, nodes, onEnd, onTick, width]);

  return simulationRef;
}
