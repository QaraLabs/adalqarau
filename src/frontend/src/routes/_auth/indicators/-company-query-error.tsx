import { ErrorState } from "@/components/data-state";
import { Button } from "@/components/ui/button";
import { m } from "@/paraglide/messages.js";

export function CompanyQueryError({
  onRetry,
  isFetching,
}: {
  onRetry: () => void;
  isFetching: boolean;
}) {
  return (
    <ErrorState
      title={m.contract_history_error()}
      description={
        <Button
          type="button"
          variant="outline"
          disabled={isFetching}
          onClick={onRetry}
        >
          {m.common_retry()}
        </Button>
      }
    />
  );
}
