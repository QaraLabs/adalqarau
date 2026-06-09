import type { ReactNode } from "react";
import { Spinner } from "@/components/ui/spinner";
import { cn } from "@/lib/utils";

interface PageProps {
  className?: string;
  children: ReactNode;
}

interface PageHeaderProps {
  className?: string;
  children: ReactNode;
}

interface PageHeadingProps {
  children: ReactNode;
}

interface PageDescriptionProps {
  children: ReactNode;
}

interface PageActionsProps {
  children: ReactNode;
}

interface PageSectionProps {
  className?: string;
  children: ReactNode;
}

interface PageUpdatingProps {
  show?: boolean;
}

function Page({ className, children }: PageProps) {
  return (
    <div className={cn("flex min-w-0 flex-col gap-4 pb-6", className)}>
      {children}
    </div>
  );
}

function PageHeader({ className, children }: PageHeaderProps) {
  return (
    <div
      className={cn(
        "flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between",
        className,
      )}
    >
      {children}
    </div>
  );
}

function PageHeading({ children }: PageHeadingProps) {
  return (
    <div className="min-w-0">
      <h2 className="text-xl font-semibold">{children}</h2>
    </div>
  );
}

function PageDescription({ children }: PageDescriptionProps) {
  return <div className="text-sm text-muted-foreground">{children}</div>;
}

function PageActions({ children }: PageActionsProps) {
  return <div className="flex shrink-0 items-center gap-2">{children}</div>;
}

function PageSection({ className, children }: PageSectionProps) {
  return <section className={cn("min-w-0", className)}>{children}</section>;
}

function PageUpdating({ show = true }: PageUpdatingProps) {
  if (!show) {
    return null;
  }

  return <Spinner className="mt-1 text-muted-foreground" />;
}

Page.Header = PageHeader;
Page.Heading = PageHeading;
Page.Description = PageDescription;
Page.Actions = PageActions;
Page.Section = PageSection;
Page.Updating = PageUpdating;

export { Page };
