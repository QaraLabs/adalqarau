import { createFileRoute, redirect } from "@tanstack/react-router";
import { Page } from "@/components/page-shell";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { currentSessionQueryOptions } from "@/lib/api/auth";
import { pageHead } from "@/lib/page-title";
import { m } from "@/paraglide/messages.js";
import {
  AdminExportsTab,
  AdminOperationsTab,
  AdminUsersTab,
} from "./-admin-tabs";

export const Route = createFileRoute("/_auth/admin")({
  head: () => pageHead(m.common_admin()),
  staticData: { wide: true },
  beforeLoad: async ({ context }) => {
    const session = await context.queryClient.ensureQueryData({
      ...currentSessionQueryOptions(),
      revalidateIfStale: true,
    });
    if (!session.user?.roles?.includes(2)) {
      throw redirect({ to: "/home" });
    }
  },
  component: AdminPage,
});

function AdminPage() {
  return (
    <Page>
      <Page.Header>
        <Page.Heading>{m.common_admin()}</Page.Heading>
      </Page.Header>
      <Tabs defaultValue="users">
        <TabsList variant="line">
          <TabsTrigger value="users">{m.admin_users()}</TabsTrigger>
          <TabsTrigger value="operations">{m.admin_operations()}</TabsTrigger>
          <TabsTrigger value="exports">{m.common_unloads()}</TabsTrigger>
        </TabsList>
        <TabsContent value="users" className="mt-4">
          <AdminUsersTab />
        </TabsContent>
        <TabsContent value="exports" className="mt-4">
          <AdminExportsTab />
        </TabsContent>
        <TabsContent value="operations" className="mt-4">
          <AdminOperationsTab />
        </TabsContent>
      </Tabs>
    </Page>
  );
}
