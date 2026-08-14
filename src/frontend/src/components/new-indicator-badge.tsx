import { Badge } from "@/components/ui/badge";
import { m } from "@/paraglide/messages.js";

export function NewIndicatorBadge({ className }: { className?: string }) {
  return (
    <Badge variant="secondary" className={className} data-testid="new-badge">
      {m.common_new()}
    </Badge>
  );
}
