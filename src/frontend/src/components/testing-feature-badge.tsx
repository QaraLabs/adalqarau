import { FlaskConical } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

export function TestingFeatureBadge({
  compact = false,
  className,
}: {
  compact?: boolean;
  className?: string;
}) {
  const label = compact ? m.common_testing_short() : m.common_testing();

  return (
    <Badge
      variant="outline"
      data-testid="testing-feature-badge"
      className={cn(
        "border-amber-300 bg-amber-50 text-amber-800 dark:border-amber-700/80 dark:bg-amber-950/50 dark:text-amber-200",
        className,
      )}
      title={m.testing_feature_explanation()}
    >
      <FlaskConical aria-hidden="true" />
      {label}
    </Badge>
  );
}
