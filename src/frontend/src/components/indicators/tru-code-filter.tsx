import { X } from "lucide-react";
import { DebouncedInput } from "@/components/debounced-input";
import { Button } from "@/components/ui/button";
import { m } from "@/paraglide/messages.js";

/** Limits an indicator list to the items whose TRU code starts with a prefix. */
export function TruCodeFilter({
  value,
  onValueChange,
}: {
  value: string;
  onValueChange: (value: string | undefined) => void;
}) {
  return (
    <div className="flex items-center gap-1">
      <DebouncedInput
        className="w-44 font-mono"
        aria-label={m.risk_indicator_tru_code_search_label()}
        placeholder={m.risk_indicator_tru_code_placeholder()}
        value={value}
        onValueChange={(next) => onValueChange(next.trim() || undefined)}
      />
      {value ? (
        <Button
          type="button"
          variant="outline"
          size="icon-sm"
          aria-label={m.risk_indicator_tru_code_clear_label()}
          onClick={() => onValueChange(undefined)}
        >
          <X />
        </Button>
      ) : null}
    </div>
  );
}
