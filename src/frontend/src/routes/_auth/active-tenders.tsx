import { UserRole } from "@proto/shared/v1/shared_pb";
import { createFileRoute, redirect } from "@tanstack/react-router";
import { ChevronLeft, ChevronRight, ExternalLink } from "lucide-react";
import { useState } from "react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { useActiveTenders } from "@/lib/api/active-tenders";
import { currentSessionQueryOptions } from "@/lib/api/auth";
import { useLocale } from "@/lib/locale-context";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/_auth/active-tenders")({
  beforeLoad: async ({ context }) => {
    const session = await context.queryClient.ensureQueryData(
      currentSessionQueryOptions(),
    );
    if (
      !session.user?.roles.some(
        (role) => role === UserRole.PARTICIPANT || role === UserRole.ADMIN,
      )
    ) {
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

  return (
    <main className="mx-auto flex w-full max-w-6xl flex-col gap-5">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">
          {m.active_tenders_title()}
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          {m.active_tenders_description()}
        </p>
      </div>
      {query.isPending ? <p>{m.common_loading()}</p> : null}
      {query.isError ? (
        <p className="text-destructive">{m.route_error_description()}</p>
      ) : null}
      {!query.isPending && tenders.length === 0 ? (
        <p>{m.active_tenders_empty()}</p>
      ) : null}
      <div className="grid gap-4">
        {tenders.map((tender) => (
          <Card key={tender.id.toString()}>
            <CardHeader className="gap-2">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <CardTitle className="text-base">
                  {locale === "kk"
                    ? tender.nameKk || tender.nameRu
                    : tender.nameRu || tender.nameKk}
                </CardTitle>
                <Badge variant="secondary">
                  {locale === "kk"
                    ? tender.statusKk || tender.statusRu
                    : tender.statusRu || tender.statusKk}
                </Badge>
              </div>
              <a
                className="inline-flex items-center gap-1 text-sm text-primary hover:underline"
                href={`https://old.goszakup.gov.kz/ru/announce/index/${tender.id.toString()}`}
                target="_blank"
                rel="noreferrer"
              >
                {tender.number}
                <ExternalLink className="size-3.5" />
              </a>
            </CardHeader>
            <CardContent className="space-y-4 text-sm">
              <dl className="grid gap-2 sm:grid-cols-3">
                <div>
                  <dt className="text-muted-foreground">
                    {m.active_tenders_customer()}
                  </dt>
                  <dd>
                    {locale === "kk"
                      ? tender.customerNameKk || tender.customerNameRu
                      : tender.customerNameRu || tender.customerNameKk}{" "}
                    · {tender.customerBin}
                  </dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">
                    {m.active_tenders_published()}
                  </dt>
                  <dd>{new Date(tender.publishedAt).toLocaleString(locale)}</dd>
                </div>
                <div>
                  <dt className="text-muted-foreground">
                    {m.active_tenders_deadline()}
                  </dt>
                  <dd>
                    {new Date(tender.applicationDeadline).toLocaleString(
                      locale,
                    )}
                  </dd>
                </div>
              </dl>
              <div className="overflow-x-auto">
                <table className="w-full min-w-[700px] text-left">
                  <thead className="border-b text-muted-foreground">
                    <tr>
                      <th className="py-2 pr-4">{m.active_tenders_item()}</th>
                      <th className="py-2 pr-4">{m.active_tenders_enstru()}</th>
                      <th className="py-2 pr-4">
                        {m.active_tenders_quantity()}
                      </th>
                      <th className="py-2 pr-4">{m.active_tenders_amount()}</th>
                      <th className="py-2">
                        {m.active_tenders_average_price()}
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    {tender.items.map((item) => (
                      <tr
                        key={item.id.toString()}
                        className="border-b last:border-0"
                      >
                        <td className="py-2 pr-4">
                          {locale === "kk"
                            ? item.nameKk || item.nameRu
                            : item.nameRu || item.nameKk}
                        </td>
                        <td className="py-2 pr-4 font-mono text-xs">
                          {item.enstruCode}
                        </td>
                        <td className="py-2 pr-4">
                          {item.quantity.toLocaleString(locale)} {item.unitCode}
                        </td>
                        <td className="py-2 pr-4">
                          {item.amount.toLocaleString(locale)}
                        </td>
                        <td className="py-2">
                          {item.historicalAveragePrice == null
                            ? "—"
                            : item.historicalAveragePrice.toLocaleString(
                                locale,
                              )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>
      <div className="flex justify-end gap-2">
        <Button
          variant="outline"
          disabled={history.length === 0}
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
          disabled={query.data?.nextAfterId == null}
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
      </div>
    </main>
  );
}
