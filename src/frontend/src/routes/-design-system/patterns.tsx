import { ArrowRight, Download, Play } from "lucide-react";
import { useState } from "react";
import { EmptyState } from "@/components/data-state";
import { FilterField, FilterGrid } from "@/components/filter-layout";
import { Page } from "@/components/page-shell";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { DataTable } from "@/components/ui/data-table";
import type { DataTableColumnDef } from "@/components/ui/data-table";
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Block, Example, Section } from "./showcase";

export function Overview() {
  return (
    <section className="flex flex-col items-center gap-6 py-16 text-center">
      <h1 className="max-w-3xl type-headline-display">
        A calm system for a careful job.
      </h1>
      <p className="max-w-xl type-body-md text-muted-foreground">
        Warm-white paper, beige 12px panels and near-black pill buttons, themed
        from DESIGN.md and applied to the AdalQarau component kit.
      </p>
      <div className="flex flex-wrap justify-center gap-3">
        <Button size="xl" asChild>
          <a href="#foundations">
            <Download data-icon="inline-start" />
            Foundations
          </a>
        </Button>
        <Button size="xl" variant="secondary" asChild>
          <a href="#recipes">
            <Play data-icon="inline-start" />
            Example screen
          </a>
        </Button>
      </div>
    </section>
  );
}

export function DoAndDont() {
  return (
    <Section
      id="rules"
      title="Do and don't."
      lede="The rules that are easiest to break."
    >
      <Block
        name="Pills"
        when="Primary is near-black, secondary is beige. One primary per group."
      >
        <div className="grid gap-6 md:grid-cols-2">
          <Example title="Do">
            <Button>Open the queue</Button>
            <Button variant="secondary">Export</Button>
          </Example>
          <Example title="Don't" tone="dont">
            <Button>Open the queue</Button>
            <Button>Export</Button>
          </Example>
        </div>
      </Block>

      <Block
        name="Panels"
        when="Beige fill only. No border and no shadow on a panel."
      >
        <div className="grid gap-6 md:grid-cols-2">
          <Example title="Do" className="items-stretch">
            <Card className="flex-1">
              <CardHeader>
                <CardTitle>Top organizations</CardTitle>
                <CardDescription>Ranked by total signals.</CardDescription>
              </CardHeader>
            </Card>
          </Example>
          <Example title="Don't" tone="dont" className="items-stretch">
            <Card className="flex-1 border shadow-lg">
              <CardHeader>
                <CardTitle>Top organizations</CardTitle>
                <CardDescription>Ranked by total signals.</CardDescription>
              </CardHeader>
            </Card>
          </Example>
        </div>
      </Block>

      <Block
        name="Labels"
        when="Sentence case. Never uppercase, never tracked out."
      >
        <div className="grid gap-6 md:grid-cols-2">
          <Example title="Do">
            <span className="type-label-md">Price anomalies</span>
          </Example>
          <Example title="Don't" tone="dont">
            <span className="type-label-md tracking-widest uppercase">
              Price anomalies
            </span>
          </Example>
        </div>
      </Block>

      <Block
        name="Headlines"
        when="Weight 500, two lines at most, ending with a period."
      >
        <div className="grid gap-6 md:grid-cols-2">
          <Example title="Do">
            <span className="type-headline-sm">Every signal has evidence.</span>
          </Example>
          <Example title="Don't" tone="dont">
            <span className="type-headline-sm font-bold">
              Every Signal Has Evidence
            </span>
          </Example>
        </div>
      </Block>
    </Section>
  );
}

type QueueRow = {
  number: string;
  customer: string;
  supplier: string;
  sum: string;
  score: number;
};

const QUEUE: Array<QueueRow> = [
  {
    number: "4821-KZ",
    customer: "Akmola region roads department",
    supplier: "Zhol Kurylys LLP",
    sum: "1 240 000 000 ₸",
    score: 86,
  },
  {
    number: "1175-KZ",
    customer: "Astana city education office",
    supplier: "Mebel Trade LLP",
    sum: "18 400 000 ₸",
    score: 61,
  },
  {
    number: "0932-KZ",
    customer: "Karaganda water utility",
    supplier: "Su Project LLP",
    sum: "96 000 000 ₸",
    score: 34,
  },
];

const QUEUE_COLUMNS: Array<DataTableColumnDef<QueueRow>> = [
  {
    accessorKey: "score",
    header: "Score",
    meta: { cellClassName: "font-medium tabular-nums" },
  },
  {
    accessorKey: "number",
    header: "Contract",
    meta: { cellClassName: "font-mono" },
  },
  { accessorKey: "customer", header: "Customer" },
  { accessorKey: "supplier", header: "Supplier" },
  {
    accessorKey: "sum",
    header: "Sum",
    meta: {
      headerClassName: "text-right",
      cellClassName: "table-cell-nowrap text-right tabular-nums",
    },
  },
];

export function Recipes() {
  const [query, setQuery] = useState("");
  const rows = QUEUE.filter((row) =>
    `${row.number} ${row.customer} ${row.supplier}`
      .toLowerCase()
      .includes(query.toLowerCase()),
  );

  return (
    <Section
      id="recipes"
      title="Recipes."
      lede="The DESIGN.md compositions rebuilt from kit components, then one screen from the product."
    >
      <Block
        name="Bento cards"
        when="Beige panels in a three-column grid; the first spans two rows."
      >
        <div className="grid gap-6 md:grid-cols-3">
          <Card className="md:row-span-2">
            <CardHeader>
              <CardTitle>Review queue</CardTitle>
              <CardDescription>
                Contracts ordered by score, each with the factors behind it.
              </CardDescription>
            </CardHeader>
            <CardContent className="flex flex-col gap-2">
              {QUEUE.map((row) => (
                <Card key={row.number} size="sm">
                  <CardHeader>
                    <CardTitle>{row.number}</CardTitle>
                    <CardDescription>{row.sum}</CardDescription>
                  </CardHeader>
                </Card>
              ))}
            </CardContent>
          </Card>
          <Card>
            <CardHeader>
              <CardTitle>Organizations</CardTitle>
              <CardDescription>
                One profile per customer or supplier.
              </CardDescription>
            </CardHeader>
          </Card>
          <Card>
            <CardHeader>
              <CardTitle>Indicators</CardTitle>
              <CardDescription>The rules that raise a signal.</CardDescription>
            </CardHeader>
          </Card>
          <Card className="md:col-span-2">
            <CardHeader>
              <CardTitle>Statistics</CardTitle>
              <CardDescription>
                Signal rates by region and procurement method.
              </CardDescription>
            </CardHeader>
            <CardContent>
              <Button variant="link" asChild>
                <a href="#foundations">
                  See the data palette
                  <ArrowRight data-icon="inline-end" />
                </a>
              </Button>
            </CardContent>
          </Card>
        </div>
      </Block>

      <Block
        name="Example screen"
        when="Page shell, filters and a table, with no styling outside the kit."
      >
        <div className="rounded-lg border p-6">
          <Page>
            <Page.Header>
              <div className="flex min-w-0 flex-col gap-1">
                <Page.Heading>Suspicious contracts</Page.Heading>
                <Page.Description>
                  Contracts ordered by risk score. Synthetic rows.
                </Page.Description>
              </div>
              <Page.Actions>
                <Button variant="secondary">
                  <Download data-icon="inline-start" />
                  Export
                </Button>
                <Button>Start review</Button>
              </Page.Actions>
            </Page.Header>
            <Card>
              <CardContent>
                <FilterGrid>
                  <FilterField label="Search">
                    <Input
                      value={query}
                      onChange={(event) => setQuery(event.target.value)}
                      placeholder="Contract, customer or supplier"
                    />
                  </FilterField>
                  <FilterField label="Risk level">
                    <Select defaultValue="all">
                      <SelectTrigger className="w-full">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectGroup>
                          <SelectItem value="all">All levels</SelectItem>
                          <SelectItem value="high">High</SelectItem>
                          <SelectItem value="medium">Medium</SelectItem>
                        </SelectGroup>
                      </SelectContent>
                    </Select>
                  </FilterField>
                </FilterGrid>
              </CardContent>
            </Card>
            {rows.length > 0 ? (
              <DataTable
                columns={QUEUE_COLUMNS}
                data={rows}
                getRowId={(row) => row.number}
              />
            ) : (
              <EmptyState
                title="No contracts match"
                description="Clear the search to see the queue."
              />
            )}
          </Page>
        </div>
      </Block>
    </Section>
  );
}
