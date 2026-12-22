import { createFileRoute, Link } from "@tanstack/react-router";
import { ArrowLeft, FileQuestion } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty";
import { pageHead } from "@/lib/page-title";
import { m } from "@/paraglide/messages.js";

export const Route = createFileRoute("/$")({
  head: () => pageHead(m.not_found_title()),
  component: NotFoundPage,
});

function NotFoundPage() {
  return (
    <main className="flex min-h-dvh items-center justify-center bg-background p-6">
      <Empty className="max-w-md border border-border bg-card">
        <EmptyMedia variant="icon">
          <FileQuestion />
        </EmptyMedia>
        <EmptyHeader>
          <p className="text-5xl font-semibold text-muted-foreground/30">404</p>
          <EmptyTitle>{m.not_found_title()}</EmptyTitle>
          <EmptyDescription>{m.not_found_description()}</EmptyDescription>
        </EmptyHeader>
        <EmptyContent>
          <Button asChild>
            <Link to="/home">
              <ArrowLeft data-icon="inline-start" />
              {m.common_back_home()}
            </Link>
          </Button>
        </EmptyContent>
      </Empty>
    </main>
  );
}
