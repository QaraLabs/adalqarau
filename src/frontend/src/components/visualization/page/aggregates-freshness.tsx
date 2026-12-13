import { formatTimestamp } from "@/lib/formatters";
import { m } from "@/paraglide/messages.js";

/** States what the dashboard timestamp means: aggregate change time. */
export function AggregatesFreshness({
  lastUpdated,
}: {
  lastUpdated: { seconds?: bigint; nanos?: number } | undefined;
}) {
  if (!lastUpdated?.seconds) return null;
  return (
    <p className="text-xs text-muted-foreground">
      {m.visualization_freshness({ time: formatTimestamp(lastUpdated) })}
    </p>
  );
}
