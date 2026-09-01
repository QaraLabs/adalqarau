import { X } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useContractFragmentationFilterOptions } from "@/lib/api/indicators/contract-fragmentation";
import { localizedTradeMethodName } from "@/lib/localized-domain";
import { m } from "@/paraglide/messages.js";
import { getLocale } from "@/paraglide/runtime.js";

interface MethodPickerProps {
  value: string | undefined;
  onChange: (v: string | undefined) => void;
  methods?: string[]; // when provided, skip internal fetch
  disableInternalFetch?: boolean;
}

export function MethodPicker({
  methods,
  disableInternalFetch = false,
  ...props
}: MethodPickerProps) {
  if (disableInternalFetch || methods != null) {
    return <MethodPickerSelect {...props} methods={methods ?? []} />;
  }
  return <InternalMethodPicker {...props} />;
}

function InternalMethodPicker(props: Omit<MethodPickerProps, "methods">) {
  const { data } = useContractFragmentationFilterOptions();
  return (
    <MethodPickerSelect
      {...props}
      methods={data?.options?.tradeMethods ?? []}
    />
  );
}

function MethodPickerSelect({
  value,
  onChange,
  methods,
}: Pick<MethodPickerProps, "value" | "onChange"> & { methods: string[] }) {
  const locale = getLocale();
  const availableMethods = methods.filter(Boolean);
  if (!availableMethods.length) return null;

  return (
    <div className="flex items-center gap-1">
      <Select
        value={value ?? "all"}
        onValueChange={(v) => onChange(v === "all" ? undefined : v)}
      >
        <SelectTrigger className="w-48">
          <SelectValue placeholder={m.public_indicators_procurement_method()} />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">{m.method_picker_all_methods()}</SelectItem>
          {availableMethods.map((method) => (
            <SelectItem key={method} value={method}>
              {localizedTradeMethodName(method, undefined, locale)}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {value && (
        <Button
          type="button"
          variant="ghost"
          size="sm"
          className="h-10 w-10 p-0"
          onClick={() => onChange(undefined)}
          aria-label={m.visualization_clear()}
        >
          <X className="h-3.5 w-3.5" />
        </Button>
      )}
    </div>
  );
}
