import type { ReactNode } from "react";
import { AlertCircle, Inbox } from "lucide-react";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import { Spinner } from "@/components/ui/spinner";
import { cn } from "@/lib/utils";
import { m } from "@/paraglide/messages.js";

interface LoadingRowsProps {
  rows?: number;
  className?: string;
}

interface EmptyStateProps {
  title: ReactNode;
  description?: ReactNode;
  icon?: ReactNode;
  className?: string;
}

interface ErrorStateProps {
  title: ReactNode;
  description?: ReactNode;
}

interface RetryableErrorStateProps extends ErrorStateProps {
  onRetry?: () => void;
  className?: string;
}

interface InlinePendingProps {
  children?: ReactNode;
}

function LoadingRows({ rows = 5, className }: LoadingRowsProps) {
  return (
    <div className={cn("flex flex-col gap-2", className)}>
      {Array.from({ length: rows }).map((_, index) => (
        <Skeleton key={index} className="h-12 w-full" />
      ))}
    </div>
  );
}

function EmptyState({
  title,
  description,
  icon = <Inbox />,
  className,
}: EmptyStateProps) {
  return (
    <Empty className={className}>
      <EmptyHeader>
        <EmptyMedia variant="icon">{icon}</EmptyMedia>
        <EmptyTitle>{title}</EmptyTitle>
        {description ? (
          <EmptyDescription>{description}</EmptyDescription>
        ) : null}
      </EmptyHeader>
    </Empty>
  );
}

function ErrorState({ title, description }: ErrorStateProps) {
  return (
    <Alert variant="destructive">
      <AlertCircle />
      <AlertTitle>{title}</AlertTitle>
      {description ? <AlertDescription>{description}</AlertDescription> : null}
    </Alert>
  );
}

/** A failed query: the error alert plus a retry action when one is provided. */
function RetryableErrorState({
  title,
  description,
  onRetry,
  className,
}: RetryableErrorStateProps) {
  return (
    <div className={cn("space-y-3", className)}>
      <ErrorState title={title} description={description} />
      {onRetry ? (
        <Button type="button" variant="outline" onClick={onRetry}>
          {m.common_retry()}
        </Button>
      ) : null}
    </div>
  );
}

function InlinePending({ children }: InlinePendingProps) {
  return (
    <span className="inline-flex items-center gap-2">
      <Spinner />
      {children}
    </span>
  );
}

export {
  LoadingRows,
  EmptyState,
  ErrorState,
  RetryableErrorState,
  InlinePending,
};
