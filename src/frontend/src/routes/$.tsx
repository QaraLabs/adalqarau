import { createFileRoute, Link } from "@tanstack/react-router";

export const Route = createFileRoute("/$")({
  component: NotFoundPage,
});

function NotFoundPage() {
  return (
    <div className="flex min-h-screen items-center justify-center p-6">
      <div className="space-y-3 text-center">
        <p className="text-6xl font-bold text-muted-foreground/30">404</p>
        <h1 className="text-xl font-semibold">Страница не найдена</h1>
        <p className="text-sm text-muted-foreground">
          Запрошенная страница не существует
        </p>
        <Link
          to="/home"
          className="mt-2 inline-block text-sm text-primary hover:underline"
        >
          Вернуться на главную
        </Link>
      </div>
    </div>
  );
}
