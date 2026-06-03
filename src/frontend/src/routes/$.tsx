import { createFileRoute, Link } from "@tanstack/react-router";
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
    <div className="flex min-h-screen items-center justify-center p-6">
      <div className="space-y-3 text-center">
        <p className="text-6xl font-bold text-muted-foreground/30">404</p>
        <h1 className="text-xl font-semibold">{copy.title}</h1>
        <p className="text-sm text-muted-foreground">{copy.description}</p>
        <Link
          to="/home"
          className="mt-2 inline-block text-sm text-primary hover:underline"
        >
          {copy.backHome}
        </Link>
      </div>
    </div>
  );
}
