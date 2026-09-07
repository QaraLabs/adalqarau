import { UserRole } from "@proto/shared/v1/shared_pb";
import { createFileRoute, redirect } from "@tanstack/react-router";
import { ChevronLeft, ChevronRight, ExternalLink } from "lucide-react";
import { useState } from "react";
import { TruCodeLabel } from "@/components/indicators/tru-code-label";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { activeTenderColumns } from "@/lib/active-tender-columns";
import { useActiveTenders } from "@/lib/api/active-tenders";
import { currentSessionQueryOptions } from "@/lib/api/auth";
import { useLocale } from "@/lib/locale-context";
import { procurementUnitLabel } from "@/lib/procurement-units";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/_auth/active-tenders")({
  beforeLoad: async ({ context }) => {
    const session = await context.queryClient.ensureQueryData(
      currentSessionQueryOptions(),
    );
    if (!session.user?.roles.includes(UserRole.ADMIN)) {
      throw redirect({ to: "/visualization" });
    }
  },
  component: ActiveTendersPage,
});

function ActiveTendersPage() {
  const { locale } = useLocale();
  const [afterId, setAfterId] = useState(0n);
  const [history, setHistory] = useState<bigint[]>([]);
  const query = useActiveTenders(afterId);
  const tenders = query.data?.tenders ?? [];
  const numberFormat = new Intl.NumberFormat(locale, {
    maximumFractionDigits: 2,
  });

  return (
    <main className="mx-auto flex w-full max-w-7xl min-w-0 flex-col gap-6">
      <header className="space-y-2">
        <h1 className="text-2xl font-semibold tracking-tight">
          {m.active_tenders_title()}
        </h1>
        <p className="max-w-3xl text-sm leading-relaxed text-muted-foreground">
          {m.active_tenders_description()}
        </p>
      </header>
      {query.isPending ? <p>{m.common_loading()}</p> : null}
      {query.isError ? (
        <div
          role="alert"
          className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-destructive/20 bg-destructive/5 p-4"
        >
          <p className="text-sm text-destructive">
            {m.route_error_description()}
          </p>
          <Button
            variant="outline"
            size="sm"
            onClick={() => void query.refetch()}
          >
            {m.common_retry()}
          </Button>
        </div>
      ) : null}
      {query.isSuccess && tenders.length === 0 ? (
        <p className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
          {m.active_tenders_empty()}
        </p>
      ) : null}
      <div className="grid gap-4">
        {tenders.map((tender) => {
          const columns = activeTenderColumns(tender.items);
          return (
            <Card
              key={tender.id.toString()}
              className="min-w-0 gap-0 overflow-hidden"
            >
              <CardHeader className="gap-3 pb-4">
                <div className="flex flex-wrap items-center justify-between gap-3">
                  <a
                    className="inline-flex items-center gap-1.5 font-mono text-xs text-muted-foreground underline-offset-4 hover:text-foreground hover:underline focus-visible:outline-2 focus-visible:outline-ring"
                    href={`https://old.goszakup.gov.kz/ru/announce/index/${tender.id.toString()}`}
                    target="_blank"
                    rel="noreferrer"
                  >
                    {tender.number}
                    <ExternalLink
                      aria-hidden="true"
                      className="size-3.5 shrink-0"
                    />
                  </a>
                  <Badge
                    variant="secondary"
                    className="max-w-full text-right whitespace-normal"
                  >
                    {locale === "kk"
                      ? tender.statusKk || tender.statusRu
                      : tender.statusRu || tender.statusKk}
                  </Badge>
                </div>
                <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-start">
                  <CardTitle className="min-w-0 text-base leading-snug font-semibold sm:max-w-3xl">
                    {locale === "kk"
                      ? tender.nameKk || tender.nameRu
                      : tender.nameRu || tender.nameKk}
                  </CardTitle>
                  <div className="shrink-0 sm:text-right">
                    <p className="text-xs text-muted-foreground">
                      {m.active_tenders_amount()}
                    </p>
                    <p className="mt-1 text-lg font-semibold tabular-nums">
                      {numberFormat.format(tender.totalSum)}
                    </p>
                  </div>
                </div>
              </CardHeader>
              <CardContent className="space-y-4 text-sm">
                <dl className="grid gap-4 rounded-lg bg-muted/40 p-3 sm:grid-cols-2 lg:grid-cols-4">
                  <div className="min-w-0 sm:col-span-2">
                    <dt className="text-xs text-muted-foreground">
                      {m.active_tenders_customer()}
                    </dt>
                    <dd className="mt-1 leading-relaxed">
                      {(locale === "kk"
                        ? tender.customerNameKk || tender.customerNameRu
                        : tender.customerNameRu || tender.customerNameKk) ||
                        "—"}
                      <span className="mt-1 block font-mono text-xs text-muted-foreground">
                        {m.common_bin()}: {tender.customerBin || "—"}
                      </span>
                    </dd>
                  </div>
                  <div>
                    <dt className="text-xs text-muted-foreground">
                      {m.active_tenders_published()}
                    </dt>
                    <dd className="mt-1 tabular-nums">
                      {new Date(tender.publishedAt).toLocaleString(locale)}
                    </dd>
                  </div>
                  <div>
                    <dt className="text-xs text-muted-foreground">
                      {m.active_tenders_deadline()}
                    </dt>
                    <dd className="mt-1 font-medium tabular-nums">
                      {new Date(tender.applicationDeadline).toLocaleString(
                        locale,
                      )}
                    </dd>
                  </div>
                </dl>
                <div className="overflow-hidden rounded-lg border">
                  <Table className="min-w-[760px] text-left">
                    <TableHeader className="bg-muted/30 text-xs">
                      <TableRow>
                        {columns.name ? (
                          <TableHead className="px-3 py-3 text-xs">
                            {m.active_tenders_item()}
                          </TableHead>
                        ) : null}
                        {columns.enstru ? (
                          <TableHead className="px-3 py-3 text-xs">
                            {m.active_tenders_enstru()}
                          </TableHead>
                        ) : null}
                        <TableHead className="px-3 py-3 text-right text-xs">
                          {m.active_tenders_quantity()}
                        </TableHead>
                        <TableHead className="px-3 py-3 text-right text-xs">
                          {m.active_tenders_amount()}
                        </TableHead>
                        {columns.averagePrice ? (
                          <TableHead className="w-44 px-3 py-3 text-right text-xs whitespace-normal">
                            {m.active_tenders_average_price()}
                          </TableHead>
                        ) : null}
                      </TableRow>
                    </TableHeader>
                    <TableBody>
                      {tender.items.length === 0 ? (
                        <TableRow>
                          <TableCell
                            colSpan={
                              2 +
                              Number(columns.name) +
                              Number(columns.enstru) +
                              Number(columns.averagePrice)
                            }
                            className="px-3 py-6 text-center text-muted-foreground"
                          >
                            {m.active_tenders_items_unavailable()}
                          </TableCell>
                        </TableRow>
                      ) : null}
                      {tender.items.map((item) => (
                        <TableRow
                          key={`${item.lotId == null ? "plan" : "lot"}:${item.id}`}
                          className="align-top"
                        >
                          {columns.name ? (
                            <TableCell className="max-w-sm px-3 py-3 leading-relaxed whitespace-normal">
                              {locale === "kk"
                                ? item.nameKk || item.nameRu
                                : item.nameRu || item.nameKk}
                            </TableCell>
                          ) : null}
                          {columns.enstru ? (
                            <TableCell className="px-3 py-3">
                              <TruCodeLabel
                                code={item.enstruCode}
                                name={
                                  locale === "kk"
                                    ? item.nameKk || item.nameRu
                                    : item.nameRu || item.nameKk
                                }
                              />
                            </TableCell>
                          ) : null}
                          <TableCell className="px-3 py-3 text-right tabular-nums">
                            {item.quantity.toLocaleString(locale)}
                            {item.unitCode ? (
                              <span className="mt-1 block max-w-40 text-xs whitespace-normal text-muted-foreground">
                                {procurementUnitLabel(item.unitCode, locale)}
                              </span>
                            ) : null}
                          </TableCell>
                          <TableCell className="px-3 py-3 text-right font-medium tabular-nums">
                            {numberFormat.format(item.amount)}
                          </TableCell>
                          {columns.averagePrice ? (
                            <TableCell className="px-3 py-3 text-right text-muted-foreground tabular-nums">
                              {item.historicalAveragePrice == null
                                ? "—"
                                : numberFormat.format(
                                    item.historicalAveragePrice,
                                  )}
                            </TableCell>
                          ) : null}
                        </TableRow>
                      ))}
                    </TableBody>
                  </Table>
                </div>
              </CardContent>
            </Card>
          );
        })}
      </div>
      {(history.length > 0 || tenders.length > 0) && (
        <nav
          aria-label={m.active_tenders_title()}
          className="flex justify-end gap-2"
        >
          <Button
            variant="outline"
            disabled={query.isFetching || history.length === 0}
            onClick={() =>
              setHistory((current) => {
                const next = [...current];
                setAfterId(next.pop() ?? 0n);
                return next;
              })
            }
          >
            <ChevronLeft />
            {m.active_tenders_previous()}
          </Button>
          <Button
            variant="outline"
            disabled={query.isFetching || query.data?.nextAfterId == null}
            onClick={() => {
              const next = query.data?.nextAfterId;
              if (next != null) {
                setHistory((current) => [...current, afterId]);
                setAfterId(next);
              }
            }}
          >
            {m.active_tenders_next()}
            <ChevronRight />
          </Button>
        </nav>
      )}
    </main>
  );
}
