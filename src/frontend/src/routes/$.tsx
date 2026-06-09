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
import { getLocale } from "@/paraglide/runtime.js";

export const Route = createFileRoute("/$")({
  component: NotFoundPage,
});

const copyByLocale = {
  ru: {
    title: "Страница не найдена",
    description: "Запрошенная страница не существует",
    backHome: "Вернуться на главную",
  },
  en: {
    title: "Page not found",
    description: "The requested page does not exist",
    backHome: "Back to home",
  },
  kk: {
    title: "Бет табылмады",
    description: "Сұралған бет жоқ",
    backHome: "Басты бетке оралу",
  },
} as const;

function NotFoundPage() {
  const locale = getLocale();
  const copy = copyByLocale[locale];

  return (
    <main className="flex min-h-dvh items-center justify-center bg-background p-6">
      <Empty className="max-w-md border border-border bg-card">
        <EmptyMedia variant="icon">
          <FileQuestion />
        </EmptyMedia>
        <EmptyHeader>
          <p className="text-5xl font-semibold text-muted-foreground/30">404</p>
          <EmptyTitle>{copy.title}</EmptyTitle>
          <EmptyDescription>{copy.description}</EmptyDescription>
        </EmptyHeader>
        <EmptyContent>
          <Button asChild>
            <Link to="/home">
              <ArrowLeft data-icon="inline-start" />
              {copy.backHome}
            </Link>
          </Button>
        </EmptyContent>
      </Empty>
    </main>
  );
}
