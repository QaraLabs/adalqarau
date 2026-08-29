import { Loader2Icon } from "lucide-react";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

function Spinner({ className, ...props }: React.ComponentProps<"svg">) {
  return (
    <Loader2Icon
      role="status"
      aria-label={m.common_loading()}
      className={cn("size-4 animate-spin", className)}
      {...props}
    />
  );
}

export { Spinner };
