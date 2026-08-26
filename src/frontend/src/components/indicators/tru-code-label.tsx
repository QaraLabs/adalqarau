import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";

const FULL_TRU_CODE = /^\d{6}\.\d{3}\.\d{6}$/;

export function TruCodeLabel({
  code,
  name,
}: {
  code?: string;
  name?: string | null;
}) {
  if (!code || !FULL_TRU_CODE.test(code)) return <>—</>;
  const tooltip = name || code;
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
