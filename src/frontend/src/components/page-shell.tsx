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

interface PageIntroProps {
  children: ReactNode;
}

interface PageHeadingProps {
  className?: string;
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

interface PageSectionHeadingProps {
  children: ReactNode;
}

interface PageUpdatingProps {
  show?: boolean;
}

function Page({ className, children }: PageProps) {
  return (
    <div className={cn("flex min-w-0 flex-col gap-6 pb-6", className)}>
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

/** Title block of a page: the heading, its description and any status lines. */
function PageIntro({ children }: PageIntroProps) {
  return <div className="flex min-w-0 flex-col gap-1">{children}</div>;
}

/** The page title. Every app page has exactly one. */
function PageHeading({ className, children }: PageHeadingProps) {
  return (
    <h1 className={cn("min-w-0 type-headline-sm", className)}>{children}</h1>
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

/** Title of a block inside a page, at the same step as a card title. */
function PageSectionHeading({ children }: PageSectionHeadingProps) {
  return <h2 className="text-base leading-snug font-semibold">{children}</h2>;
}

function PageUpdating({ show = true }: PageUpdatingProps) {
  if (!show) {
    return null;
  }

  return <Spinner className="mt-1 text-muted-foreground" />;
}

Page.Header = PageHeader;
Page.Intro = PageIntro;
Page.Heading = PageHeading;
Page.Description = PageDescription;
Page.Actions = PageActions;
Page.Section = PageSection;
Page.SectionHeading = PageSectionHeading;
Page.Updating = PageUpdating;

export { Page };
