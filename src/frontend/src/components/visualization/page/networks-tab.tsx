import { Link } from "@tanstack/react-router";
import { ArrowRight } from "lucide-react";
import { Page } from "@/components/page-shell";
import { Button } from "@/components/ui/button";
import { TabsContent } from "@/components/ui/tabs";
import { CompanyGraphSection } from "@/components/visualization/company-graph";
import type { VisualizationCopy } from "./visualization-model";
import { ActionSummaryCard } from "./visualization-shared";

export function NetworksTab({ copy }: { copy: VisualizationCopy }) {
  return (
    <TabsContent value="networks" className="mt-4 space-y-4">
      <Page.SectionHeading>{copy.pageTabs.networks}</Page.SectionHeading>

      <div className="space-y-4">
        <ActionSummaryCard
          title={copy.groupDetailsTitle}
          description={copy.groupDetailsDescription}
          meta={copy.yearManualMeta}
          action={
            <Button asChild size="sm" variant="outline">
              <Link to="/indicators/joint-bidders" search={{}}>
                {copy.openGroups}
                <ArrowRight data-icon="inline-end" />
              </Link>
            </Button>
          }
        />
      </div>

      <CompanyGraphSection />
    </TabsContent>
  );
}
