import type { SimulationLinkDatum, SimulationNodeDatum } from "d3-force";

export interface GraphNodeInput {
  id: string;
  name: string;
  nodeType: string;
  value: bigint;
  regionId: number;
  metadata?: {
    customerContracts: bigint;
    supplierContracts: bigint;
    uniquePartners: bigint;
  } | null;
}

export interface GraphEdgeInput {
  source: string;
  target: string;
  weight: bigint;
  percentage: number;
}

export interface NodeDatum extends SimulationNodeDatum {
  id: string;
  name: string;
  nodeType: string;
  value: number;
  regionId: number;
  degree: number;
  customerContracts: number;
  supplierContracts: number;
  uniquePartners: number;
}

export interface LinkDatum extends SimulationLinkDatum<NodeDatum> {
  source: NodeDatum;
  target: NodeDatum;
  weight: number;
  percentage: number;
}

export function buildGraphModel(
  rawNodes: GraphNodeInput[],
  rawEdges: GraphEdgeInput[],
): { nodes: NodeDatum[]; links: LinkDatum[] } {
  const degreeById = new Map<string, number>();
  for (const edge of rawEdges) {
    degreeById.set(edge.source, (degreeById.get(edge.source) ?? 0) + 1);
    degreeById.set(edge.target, (degreeById.get(edge.target) ?? 0) + 1);
  }

  const nodes = rawNodes.map<NodeDatum>((node) => ({
    id: node.id,
    name: node.name,
    nodeType: node.nodeType,
    value: Number(node.value),
    regionId: node.regionId,
    degree: degreeById.get(node.id) ?? 0,
    customerContracts: Number(node.metadata?.customerContracts ?? 0),
    supplierContracts: Number(node.metadata?.supplierContracts ?? 0),
    uniquePartners: Number(node.metadata?.uniquePartners ?? 0),
  }));
  const nodesById = new Map(nodes.map((node) => [node.id, node]));
  const links = rawEdges.flatMap<LinkDatum>((edge) => {
    const source = nodesById.get(edge.source);
    const target = nodesById.get(edge.target);
    if (!source || !target) return [];
    return [
      {
        source,
        target,
        weight: Number(edge.weight),
        percentage: edge.percentage,
      },
    ];
  });

  return { nodes, links };
}

export function hasPosition(
  node: SimulationNodeDatum,
): node is SimulationNodeDatum & { x: number; y: number } {
  return node.x != null && node.y != null;
}

export function hasResolvedEndpoints(
  link: SimulationLinkDatum<NodeDatum>,
): link is SimulationLinkDatum<NodeDatum> & {
  source: NodeDatum;
  target: NodeDatum;
} {
  return (
    typeof link.source === "object" &&
    link.source != null &&
    typeof link.target === "object" &&
    link.target != null
  );
}
