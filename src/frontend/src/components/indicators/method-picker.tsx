import { X } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { useContractFragmentationFaktTradeMethods } from "@/shared/api/indicators/contract-fragmentation";

interface MethodPickerProps {
  value: string | undefined;
  onChange: (v: string | undefined) => void;
  methods?: string[]; // when provided, skip internal fetch
  disableInternalFetch?: boolean;
}

export function MethodPicker({
  value,
  onChange,
  methods: externalMethods,
  disableInternalFetch = false,
}: MethodPickerProps) {
  const shouldUseInternalMethods =
    !disableInternalFetch && externalMethods == null;
  const { data } = useContractFragmentationFaktTradeMethods(
    shouldUseInternalMethods,
  );
  const methods = (externalMethods ?? data?.faktTradeMethods ?? []).filter(
    Boolean,
  );

  if (!methods.length) return null;

  return (
    <div className="flex items-center gap-1">
      <Select
        value={value ?? "all"}
        onValueChange={(v) => onChange(v === "all" ? undefined : v)}
      >
        <SelectTrigger className="h-9 w-48 text-sm">
          <SelectValue placeholder="Метод закупки" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">Все методы</SelectItem>
          {methods.map((m) => (
            <SelectItem key={m} value={m}>
              {m}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {value && (
        <Button
          variant="ghost"
          size="sm"
          className="h-9 w-9 p-0"
          onClick={() => onChange(undefined)}
        >
          <X className="h-3.5 w-3.5" />
        </Button>
      )}
    </div>
  );
}
