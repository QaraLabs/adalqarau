import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";
import { m } from "@/paraglide/messages.js";

export function TruCodeLabel({
  code,
  name,
}: {
  code?: string;
  name?: string | null;
}) {
  if (!code) return <>—</>;
  const tooltip =
    name ||
    (/^\d{4}$/.test(code) ? m.risk_indicator_tru_category_tooltip() : code);
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <button
          type="button"
          className="cursor-help border-b border-dotted font-mono text-xs focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
          aria-label={`${code}: ${tooltip}`}
        >
          {code}
        </button>
      </TooltipTrigger>
      <TooltipContent className="max-w-md whitespace-normal">
        {tooltip}
      </TooltipContent>
    </Tooltip>
  );
}
