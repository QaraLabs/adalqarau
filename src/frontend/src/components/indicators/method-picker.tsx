import { X } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { getLocale } from "@/paraglide/runtime.js";
import { useContractFragmentationFaktTradeMethods } from "@/shared/api/indicators/contract-fragmentation";

interface MethodPickerProps {
  value: string | undefined;
  onChange: (v: string | undefined) => void;
  methods?: string[]; // when provided, skip internal fetch
  disableInternalFetch?: boolean;
}

const copyByLocale = {
  ru: {
    placeholder: "Метод закупки",
    allMethods: "Все методы",
  },
  en: {
    placeholder: "Procurement method",
    allMethods: "All methods",
  },
  kk: {
    placeholder: "Сатып алу тәсілі",
    allMethods: "Барлық тәсілдер",
  },
} as const;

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
  const locale = getLocale();
  const copy = copyByLocale[locale];

  if (!methods.length) return null;

  return (
    <div className="flex items-center gap-1">
      <Select
        value={value ?? "all"}
        onValueChange={(v) => onChange(v === "all" ? undefined : v)}
      >
        <SelectTrigger className="w-48 text-sm">
          <SelectValue placeholder={copy.placeholder} />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">{copy.allMethods}</SelectItem>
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
          className="h-10 w-10 p-0"
          onClick={() => onChange(undefined)}
        >
          <X className="h-3.5 w-3.5" />
        </Button>
      )}
    </div>
  );
}
