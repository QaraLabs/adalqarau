import type { SuspiciousContractsMeta } from "@proto/suspicious_contracts/v1/suspicious_contracts_pb";
import { Badge } from "@/components/ui/badge";
import { formatTimestamp } from "@/lib/formatters";
import { m } from "@/paraglide/messages.js";

export function SuspiciousContractsMetaStatus({
  meta,
}: {
  meta?: SuspiciousContractsMeta;
}) {
  if (!meta?.backfillInProgress && !meta?.stale && !meta?.dataFreshness) {
    return null;
  }

  return (
    <div className="mt-2 flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
      {meta.backfillInProgress && (
        <span role="status">
          {m.suspicious_contracts_backfill_in_progress()}
        </span>
      )}
      {meta.stale && (
        <Badge variant="destructive">
          {m.suspicious_contracts_scores_stale()}
        </Badge>
      )}
      {meta.dataFreshness && (
        <span>
          {m.suspicious_contracts_scores_calculated_at({
            date: formatTimestamp(meta.dataFreshness),
          })}
        </span>
      )}
    </div>
  );
}
