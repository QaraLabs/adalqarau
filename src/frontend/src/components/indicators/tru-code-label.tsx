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
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <button
          type="button"
          className="cursor-help border-b border-dotted font-mono text-xs focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
          aria-label={name ? `${code}: ${name}` : code}
        >
          {code}
        </button>
      </TooltipTrigger>
      <TooltipContent className="max-w-md whitespace-normal">
        {name || code}
      </TooltipContent>
    </Tooltip>
  );
}
