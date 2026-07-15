import type { ColumnDef } from "@tanstack/react-table";
import { AlertTriangle, ChevronLeft, ChevronRight } from "lucide-react";
import { Button } from "@/components/ui/button";
import { DataTable } from "@/components/ui/data-table";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import type { UserAction } from "@/lib/api/admin";

function LoadingTable({ rows = 5 }: { rows?: number }) {
  return (
    <div className="space-y-2">
      {Array.from({ length: rows }).map((_, index) => (
        <Skeleton key={index} className="h-10 w-full" />
      ))}
    </div>
  );
}

export function AdminUsersTab<T>({
  search,
  onSearchChange,
  searchPlaceholder,
  loading,
  columns,
  users,
  getRowId,
  emptyMessage,
}: {
  search: string;
  onSearchChange: (value: string) => void;
  searchPlaceholder: string;
  loading: boolean;
  columns: ColumnDef<T>[];
  users: T[];
  getRowId: (user: T) => string;
  emptyMessage: string;
}) {
  return (
    <div className="space-y-3">
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
        <Input
          placeholder={searchPlaceholder}
          value={search}
          onChange={(event) => onSearchChange(event.target.value)}
          className="h-9 w-full sm:max-w-sm"
        />
      </div>
      {loading ? (
        <LoadingTable />
      ) : (
        <DataTable
          columns={columns}
          data={users}
          getRowId={getRowId}
          emptyMessage={emptyMessage}
        />
      )}
    </div>
  );
}

export function AdminActivityTab({
  search,
  onSearchChange,
  searchPlaceholder,
  loading,
  columns,
  actions,
  emptyMessage,
  pagination,
  page,
  onPageChange,
  pageInfo,
}: {
  search: string;
  onSearchChange: (value: string) => void;
  searchPlaceholder: string;
  loading: boolean;
  columns: ColumnDef<UserAction>[];
  actions: UserAction[];
  emptyMessage: string;
  pagination?: {
    currentPage: number;
    totalPages: number;
    totalCount: number;
  };
  page: number;
  onPageChange: (page: number) => void;
  pageInfo: (page: number, totalPages: number, totalCount: number) => string;
}) {
  return (
    <div className="space-y-3">
      <div className="flex items-center gap-2">
        <Input
          placeholder={searchPlaceholder}
          value={search}
          onChange={(event) => onSearchChange(event.target.value)}
          className="h-9 w-full sm:max-w-sm"
        />
      </div>
      {loading ? (
        <LoadingTable />
      ) : (
        <DataTable
          columns={columns}
          data={actions}
          getRowId={(action) => String(action.id)}
          emptyMessage={emptyMessage}
        />
      )}
      {pagination && pagination.totalPages > 1 && (
        <div className="flex items-center justify-between text-sm text-muted-foreground">
          <span>
            {pageInfo(
              pagination.currentPage,
              pagination.totalPages,
              pagination.totalCount,
            )}
          </span>
          <div className="flex items-center gap-1">
            <Button
              size="sm"
              variant="outline"
              className="h-7 w-7 p-0"
              onClick={() => onPageChange(page - 1)}
              disabled={page <= 1}
            >
              <ChevronLeft className="h-3.5 w-3.5" />
            </Button>
            <Button
              size="sm"
              variant="outline"
              className="h-7 w-7 p-0"
              onClick={() => onPageChange(page + 1)}
              disabled={page >= pagination.totalPages}
            >
              <ChevronRight className="h-3.5 w-3.5" />
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}

export function AdminExportsTab<TUnload, TReport>({
  description,
  clearLabel,
  clearConfirm,
  clearing,
  onClear,
  unloadsTitle,
  unloadsDescription,
  unloadsLoading,
  unloadColumns,
  unloads,
  getUnloadRowId,
  noUnloads,
  reportsTitle,
  reportsDescription,
  reportsLoading,
  reportColumns,
  reports,
  getReportRowId,
  noReports,
}: {
  description: string;
  clearLabel: string;
  clearConfirm: string;
  clearing: boolean;
  onClear: () => void;
  unloadsTitle: string;
  unloadsDescription: string;
  unloadsLoading: boolean;
  unloadColumns: ColumnDef<TUnload>[];
  unloads: TUnload[];
  getUnloadRowId: (unload: TUnload) => string;
  noUnloads: string;
  reportsTitle: string;
  reportsDescription: string;
  reportsLoading: boolean;
  reportColumns: ColumnDef<TReport>[];
  reports: TReport[];
  getReportRowId: (report: TReport) => string;
  noReports: string;
}) {
  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <p className="text-sm text-muted-foreground">{description}</p>
        <Button
          variant="destructive"
          size="sm"
          onClick={() => {
            if (confirm(clearConfirm)) onClear();
          }}
          disabled={clearing}
        >
          <AlertTriangle className="mr-2 h-3.5 w-3.5" />
          {clearLabel}
        </Button>
      </div>
      <section className="space-y-2">
        <div>
          <h3 className="text-base font-medium">{unloadsTitle}</h3>
          <p className="text-sm text-muted-foreground">{unloadsDescription}</p>
        </div>
        {unloadsLoading ? (
          <LoadingTable rows={3} />
        ) : (
          <DataTable
            columns={unloadColumns}
            data={unloads}
            getRowId={getUnloadRowId}
            emptyMessage={noUnloads}
          />
        )}
      </section>
      <section className="space-y-2">
        <div>
          <h3 className="text-base font-medium">{reportsTitle}</h3>
          <p className="text-sm text-muted-foreground">{reportsDescription}</p>
        </div>
        {reportsLoading ? (
          <LoadingTable rows={3} />
        ) : (
          <DataTable
            columns={reportColumns}
            data={reports}
            getRowId={getReportRowId}
            emptyMessage={noReports}
          />
        )}
      </section>
    </div>
  );
}
