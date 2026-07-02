import { ExternalLink } from "lucide-react";
import { createContractURL } from "@/lib/goszakup";
import { cn } from "@/lib/utils";

export function ContractLink({
  id,
  label,
  className,
}: {
  id: bigint | number | string;
  label?: string;
  className?: string;
}) {
  return (
    <a
      href={createContractURL(id)}
      target="_blank"
      rel="noopener noreferrer"
      className={cn(
        "inline-flex items-center gap-1 font-mono text-xs text-sky-600 underline-offset-4 hover:text-sky-500 hover:underline dark:text-sky-400 dark:hover:text-sky-300",
        className,
      )}
    >
      {label ?? String(id)}
      <ExternalLink className="h-3 w-3 shrink-0 opacity-60" />
    </a>
  );
}
