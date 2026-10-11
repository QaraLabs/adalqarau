import { Link } from "@tanstack/react-router";
import { BrandMark } from "@/components/brand-mark";
import ThemeToggle from "@/components/theme-toggle";
import { Button } from "@/components/ui/button";
import {
  Actions,
  DataDisplay,
  Feedback,
  Inputs,
  Navigation,
  Overlays,
} from "./components";
import { Foundations } from "./foundations";
import { DoAndDont, Overview, Recipes } from "./patterns";

const ANCHORS = [
  ["foundations", "Foundations"],
  ["actions", "Actions"],
  ["inputs", "Inputs"],
  ["navigation", "Navigation"],
  ["data", "Data"],
  ["feedback", "Feedback"],
  ["overlays", "Overlays"],
  ["rules", "Rules"],
  ["recipes", "Recipes"],
] as const;

export function DesignSystemPage() {
  return (
    <div className="min-h-dvh bg-background">
      <header className="sticky top-0 z-30 border-b bg-background">
        <div className="mx-auto flex h-16 max-w-5xl items-center gap-4 px-6">
          <Link to="/" className="flex shrink-0 items-center gap-2">
            <BrandMark className="size-6" />
            <span className="text-base font-bold">AdalQarau</span>
          </Link>
          <nav
            aria-label="Sections"
            className="hidden min-w-0 flex-1 items-center overflow-x-auto lg:flex"
          >
            {ANCHORS.map(([id, label]) => (
              <Button key={id} asChild variant="ghost" size="sm">
                <a href={`#${id}`}>{label}</a>
              </Button>
            ))}
          </nav>
          <div className="ml-auto flex shrink-0 items-center gap-2">
            <ThemeToggle />
          </div>
        </div>
      </header>
      <main className="mx-auto flex max-w-5xl flex-col gap-24 px-6 pb-24">
        <Overview />
        <Foundations />
        <Actions />
        <Inputs />
        <Navigation />
        <DataDisplay />
        <Feedback />
        <Overlays />
        <DoAndDont />
        <Recipes />
      </main>
      <footer className="border-t">
        <div className="mx-auto flex max-w-5xl flex-wrap items-center justify-between gap-2 px-6 py-6 text-xs text-muted-foreground">
          <span>Themed from DESIGN.md. Development reference only.</span>
          <span>src/styles.css · src/components/ui</span>
        </div>
      </footer>
    </div>
  );
}
