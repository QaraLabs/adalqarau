import type { ElementType, ReactNode } from "react";
import {
  Card,
  CardContent,
  CardDescription,
  CardTitle,
} from "@/components/ui/card";

interface MetricCardProps {
  title: ReactNode;
  value: ReactNode;
  icon?: ElementType;
}

function MetricCard({ title, value, icon: Icon }: MetricCardProps) {
  return (
    <Card size="sm">
      <CardContent>
        <div className="flex items-center justify-center gap-1.5">
          {Icon ? <Icon data-icon="inline-start" /> : null}
          <CardTitle>{value}</CardTitle>
        </div>
        <CardDescription className="mt-1 text-center text-xs">
          {title}
        </CardDescription>
      </CardContent>
    </Card>
  );
}

export { MetricCard };
