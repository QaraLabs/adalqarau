import { CanvasTextAlternative } from "@/components/charts/chart-values-table";
import { DataTable } from "@/components/ui/data-table";
import { formatNumber } from "@/lib/formatters";
import { m } from "@/paraglide/messages.js";
import type { LinkDatum, NodeDatum } from "./graph-model";

/**
 * What the canvas of the company graph draws, as text: the companies, which
 * open like the nodes do, and the links between them.
 */
export function CompanyGraphTables({
  nodes,
  links,
  linkWeightLabel,
  getNodeTypeLabel,
  onOpenNode,
}: {
  nodes: readonly NodeDatum[];
  links: readonly LinkDatum[];
  linkWeightLabel: string;
  getNodeTypeLabel: (nodeType: string) => string;
  onOpenNode: (node: NodeDatum) => void;
}) {
  return (
    <div>
      <CanvasTextAlternative label={m.company_graph_companies_table()}>
        <DataTable
          columns={[
            {
              id: "company",
              header: m.company_graph_company(),
              cell: ({ row }) => <CompanyName node={row.original} />,
            },
            {
              id: "type",
              header: m.company_graph_role(),
              cell: ({ row }) => getNodeTypeLabel(row.original.nodeType),
            },
            {
              id: "links",
              header: m.company_graph_links(),
              cell: ({ row }) => formatNumber(row.original.degree),
            },
            {
              id: "contracts",
              header: m.company_graph_contracts(),
              cell: ({ row }) => formatNumber(row.original.value),
            },
          ]}
          data={[...nodes].sort((left, right) => right.value - left.value)}
          getRowId={(node) => node.id}
          onRowClick={(row) => onOpenNode(row.original)}
          getRowAriaLabel={(row) => row.original.name || row.original.id}
          getRowClassName={() => "cursor-pointer"}
        />
      </CanvasTextAlternative>
      <CanvasTextAlternative label={m.company_graph_links_table()}>
        <DataTable
          columns={[
            {
              id: "source",
              header: m.company_graph_company(),
              cell: ({ row }) => <CompanyName node={row.original.source} />,
            },
            {
              id: "target",
              header: m.company_graph_linked_company(),
              cell: ({ row }) => <CompanyName node={row.original.target} />,
            },
            {
              id: "weight",
              header: linkWeightLabel,
              cell: ({ row }) => formatNumber(row.original.weight),
            },
          ]}
          data={[...links].sort((left, right) => right.weight - left.weight)}
        />
      </CanvasTextAlternative>
    </div>
  );
}

function CompanyName({ node }: { node: NodeDatum }) {
  return (
    <div className="max-w-80">
      <div className="truncate font-medium" title={node.name || undefined}>
        {node.name || node.id}
      </div>
      <div className="font-mono text-xs text-muted-foreground">{node.id}</div>
    </div>
  );
}
