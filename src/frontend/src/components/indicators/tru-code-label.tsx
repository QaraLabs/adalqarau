import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip";

export function TruCodeLabel({
  code,
  name,
}: {
  code?: string;
  name?: string | null;
}) {
  if (!code) return <>—</>;
  const tooltip = name || code;
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <button
          type="button"
          className="cursor-help rounded-sm font-mono text-xs whitespace-nowrap underline decoration-muted-foreground/60 decoration-dotted underline-offset-4 transition-colors hover:text-primary focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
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
