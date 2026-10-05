import { Link } from "@tanstack/react-router";
import { ArrowRight } from "lucide-react";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { m } from "@/paraglide/messages.js";
import { HAZARD_CODES, HAZARDS, HazardBadges, LAB_METHODS } from "./lab-page";

export function LabIndexPage() {
  return (
    <div className="flex min-w-0 flex-col gap-8">
      <section className="max-w-3xl space-y-2">
        <h1 className="text-2xl font-semibold">{m.lab_title()}</h1>
        <p className="text-sm leading-6">{m.lab_index_intro()}</p>
        <p className="text-sm leading-6 text-muted-foreground">
          {m.lab_index_scope_note()}
        </p>
      </section>

      <section className="space-y-3">
        <h2 className="text-lg font-semibold">{m.lab_index_methods_title()}</h2>
        <ul className="grid gap-4 md:grid-cols-2">
          {LAB_METHODS.map((method) => (
            <li key={method.code} className="min-w-0">
              <Card className="h-full">
                <CardHeader>
                  <CardTitle>
                    <Link
                      to={method.to}
                      className="inline-flex items-center gap-2 rounded-md hover:underline focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none"
                    >
                      <span className="text-muted-foreground">
                        {method.code}
                      </span>
                      {method.title()}
                      <ArrowRight aria-hidden className="size-4 shrink-0" />
                    </Link>
                  </CardTitle>
                  <CardDescription>{method.summary()}</CardDescription>
                </CardHeader>
                <CardContent>
                  <HazardBadges codes={method.hazards} />
                </CardContent>
              </Card>
            </li>
          ))}
        </ul>
      </section>

      <section className="space-y-3">
        <h2 className="text-lg font-semibold">{m.lab_index_hazards_title()}</h2>
        <dl className="grid gap-x-6 gap-y-3 text-sm md:grid-cols-2">
          {HAZARD_CODES.map((code) => (
            <div key={code} className="min-w-0">
              <dt className="font-medium">
                {code} {HAZARDS[code].name()}
              </dt>
              <dd className="leading-6 text-muted-foreground">
                {HAZARDS[code].description()}
              </dd>
            </div>
          ))}
        </dl>
      </section>
    </div>
  );
}
