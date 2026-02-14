<script setup lang="ts">
import { computed, ref } from "vue";
import { useMutation, useQuery, useQueryClient } from "@tanstack/vue-query";
import {
  RefreshCw,
  Trash2,
  ChevronLeft,
  ChevronRight,
  Search,
} from "lucide-vue-next";
import { api } from "@/shared/api";
import { dayjs } from "@/shared/lib/dayjs";
import { useToast } from "@/shared/ui/toast/use-toast";
import { Button } from "@/shared/ui/button";
import { Input } from "@/shared/ui/input";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/shared/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/shared/ui/table";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/shared/ui/dialog";

const { toast } = useToast();
const queryClient = useQueryClient();
const unloadSearch = ref("");
const unloadPage = ref(1);
const unloadLimit = 15;

const deleteDialog = ref(false);
const clearAllDialog = ref(false);
const deleteTarget = ref<null | {
  type: "unload" | "report";
  id: string;
  title: string;
}>(null);

const {
  data: unloadsData,
  isPending: unloadsPending,
  isFetching: unloadsFetching,
  refetch: refetchUnloads,
} = useQuery({
  queryKey: computed(() => [
    "admin",
    "allUnloads",
    unloadPage.value,
    unloadSearch.value,
  ]),
  queryFn: () =>
    api.getUnloads({
      "pagination.page": unloadPage.value,
      "pagination.limit": unloadLimit,
      author: unloadSearch.value || undefined,
    }),
});

const {
  data: reportsData,
  isPending: reportsPending,
  isFetching: reportsFetching,
  refetch: refetchReports,
} = useQuery({
  queryKey: ["admin", "allCompanyReports"],
  queryFn: () =>
    api.getCompanyReports({
      "pagination.page": 1,
      "pagination.limit": 1000,
      isDeleted: false,
    }),
});

const unloads = computed(() => unloadsData.value?.unloads || []);
const unloadsPage = computed(() => unloadsData.value?.page);
const reports = computed(() => reportsData.value?.reports || []);

const { mutate: deleteUnload, isPending: deletingUnload } = useMutation({
  mutationFn: (id: string) => api.deleteUnload(id),
  onSuccess: () => {
    toast({ title: "Выгрузка удалена" });
    deleteDialog.value = false;
    queryClient.invalidateQueries({ queryKey: ["admin", "allUnloads"] });
    queryClient.invalidateQueries({ queryKey: ["admin", "tableStats"] });
  },
  onError: (error) => {
    toast({
      title: "Ошибка удаления выгрузки",
      description: error.message,
      variant: "destructive",
    });
  },
});

const { mutate: deleteCompanyReport, isPending: deletingReport } = useMutation({
  mutationFn: (id: string) => api.deleteCompanyReport(id),
  onSuccess: () => {
    toast({ title: "Отчет удален" });
    deleteDialog.value = false;
    queryClient.invalidateQueries({ queryKey: ["admin", "allCompanyReports"] });
    queryClient.invalidateQueries({ queryKey: ["admin", "tableStats"] });
  },
  onError: (error) => {
    toast({
      title: "Ошибка удаления отчета",
      description: error.message,
      variant: "destructive",
    });
  },
});

const { mutate: clearAllExports, isPending: clearingAll } = useMutation({
  mutationFn: () => api.clearAllExports(),
  onSuccess: (response) => {
    toast({
      title: "Очистка завершена",
      description:
        response?.message ||
        `Удалено файлов: ${response?.deletedFiles || 0}. Таблицы очищены.`,
    });
    clearAllDialog.value = false;
    queryClient.invalidateQueries({ queryKey: ["admin", "allUnloads"] });
    queryClient.invalidateQueries({ queryKey: ["admin", "allCompanyReports"] });
    queryClient.invalidateQueries({ queryKey: ["admin", "tableStats"] });
  },
  onError: (error) => {
    toast({
      title: "Ошибка очистки",
      description: error.message,
      variant: "destructive",
    });
  },
});

const isDeleting = computed(() => deletingUnload.value || deletingReport.value);

function formatDate(value: unknown): string {
  if (!value) return "-";
  if (typeof value === "string") return dayjs(value).format("DD.MM.YYYY HH:mm");

  if (typeof value === "object" && value !== null) {
    const maybeSeconds = (value as { seconds?: string | number }).seconds;
    if (maybeSeconds !== undefined) {
      const unix = Number(maybeSeconds);
      if (!Number.isNaN(unix))
        return dayjs.unix(unix).format("DD.MM.YYYY HH:mm");
    }
  }

  return String(value);
}

function openDeleteUnload(unloadId: string | number) {
  deleteTarget.value = {
    type: "unload",
    id: String(unloadId),
    title: `Выгрузка #${unloadId}`,
  };
  deleteDialog.value = true;
}

function openDeleteReport(reportId: string | number, bin?: string) {
  deleteTarget.value = {
    type: "report",
    id: String(reportId),
    title: bin ? `Отчет BIN ${bin}` : `Отчет #${reportId}`,
  };
  deleteDialog.value = true;
}

function confirmDelete() {
  if (!deleteTarget.value) return;

  if (deleteTarget.value.type === "unload") {
    deleteUnload(deleteTarget.value.id);
    return;
  }

  deleteCompanyReport(deleteTarget.value.id);
}
</script>

<template>
  <Card class="mt-6">
    <CardHeader>
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div>
          <CardTitle>Все выгрузки и отчеты</CardTitle>
          <CardDescription>
            Удаление отдельных файлов и полная очистка
            unload_requests/company_reports
          </CardDescription>
        </div>
        <div class="flex items-center gap-2">
          <Button
            variant="outline"
            size="icon"
            :disabled="unloadsFetching || reportsFetching"
            @click="
              () => {
                refetchUnloads();
                refetchReports();
              }
            "
          >
            <RefreshCw
              class="h-4 w-4"
              :class="{ 'animate-spin': unloadsFetching || reportsFetching }"
            />
          </Button>
          <Button
            variant="destructive"
            :disabled="clearingAll"
            @click="clearAllDialog = true"
          >
            {{ clearingAll ? "Очистка..." : "Очистить все" }}
          </Button>
        </div>
      </div>
    </CardHeader>
    <CardContent class="space-y-6">
      <div>
        <div class="mb-2 text-sm font-medium">Выгрузки (unload_requests)</div>
        <div class="mb-3 flex items-center gap-2">
          <div class="relative w-full max-w-sm">
            <Search
              class="absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              v-model="unloadSearch"
              class="pl-9"
              placeholder="Фильтр по автору"
              @update:model-value="
                () => {
                  unloadPage = 1;
                }
              "
            />
          </div>
        </div>
        <div v-if="unloadsPending" class="py-4 text-sm text-muted-foreground">
          Загрузка...
        </div>
        <div v-else class="max-h-72 overflow-auto rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>ID</TableHead>
                <TableHead>Автор</TableHead>
                <TableHead>Статус</TableHead>
                <TableHead>Создано</TableHead>
                <TableHead class="w-[80px]">Действия</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-if="unloads.length === 0">
                <TableCell
                  colspan="5"
                  class="py-6 text-center text-muted-foreground"
                >
                  Нет выгрузок
                </TableCell>
              </TableRow>
              <TableRow v-for="unload in unloads" :key="unload.id">
                <TableCell class="font-medium">{{ unload.id }}</TableCell>
                <TableCell>{{ unload.author || "-" }}</TableCell>
                <TableCell>{{ unload.status }}</TableCell>
                <TableCell>{{ formatDate(unload.createdAt) }}</TableCell>
                <TableCell>
                  <Button
                    variant="ghost"
                    size="icon"
                    title="Удалить выгрузку"
                    @click="openDeleteUnload(unload.id)"
                  >
                    <Trash2 class="h-4 w-4 text-destructive" />
                  </Button>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
        <div
          v-if="unloadsPage && unloadsPage.totalPages > 1"
          class="mt-3 flex items-center justify-between"
        >
          <div class="text-sm text-muted-foreground">
            Страница {{ unloadsPage.currentPage }} из
            {{ unloadsPage.totalPages }} (всего {{ unloadsPage.totalCount }})
          </div>
          <div class="flex gap-2">
            <Button
              variant="outline"
              size="icon"
              :disabled="unloadPage <= 1"
              @click="unloadPage--"
            >
              <ChevronLeft class="h-4 w-4" />
            </Button>
            <Button
              variant="outline"
              size="icon"
              :disabled="unloadPage >= (unloadsPage.totalPages || 1)"
              @click="unloadPage++"
            >
              <ChevronRight class="h-4 w-4" />
            </Button>
          </div>
        </div>
      </div>

      <div>
        <div class="mb-2 text-sm font-medium">
          Отчеты по компаниям (company_reports)
        </div>
        <div v-if="reportsPending" class="py-4 text-sm text-muted-foreground">
          Загрузка...
        </div>
        <div v-else class="max-h-72 overflow-auto rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>ID</TableHead>
                <TableHead>BIN</TableHead>
                <TableHead>Создал</TableHead>
                <TableHead>Создано</TableHead>
                <TableHead class="w-[80px]">Действия</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow v-if="reports.length === 0">
                <TableCell
                  colspan="5"
                  class="py-6 text-center text-muted-foreground"
                >
                  Нет отчетов
                </TableCell>
              </TableRow>
              <TableRow v-for="report in reports" :key="report.id">
                <TableCell class="font-medium">{{ report.id }}</TableCell>
                <TableCell>{{ report.bin }}</TableCell>
                <TableCell>{{ report.createdBy || "-" }}</TableCell>
                <TableCell>{{ formatDate(report.createdAt) }}</TableCell>
                <TableCell>
                  <Button
                    variant="ghost"
                    size="icon"
                    title="Удалить отчет"
                    @click="openDeleteReport(report.id, report.bin)"
                  >
                    <Trash2 class="h-4 w-4 text-destructive" />
                  </Button>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </div>
      </div>
    </CardContent>
  </Card>

  <Dialog v-model:open="deleteDialog">
    <DialogContent>
      <DialogHeader>
        <DialogTitle>Удалить запись</DialogTitle>
        <DialogDescription>
          Вы уверены, что хотите удалить {{ deleteTarget?.title }}? Файл в S3 и
          запись в БД будут удалены.
        </DialogDescription>
      </DialogHeader>
      <DialogFooter>
        <Button
          variant="outline"
          :disabled="isDeleting"
          @click="deleteDialog = false"
          >Отмена</Button
        >
        <Button
          variant="destructive"
          :disabled="isDeleting"
          @click="confirmDelete"
        >
          {{ isDeleting ? "Удаление..." : "Удалить" }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <Dialog v-model:open="clearAllDialog">
    <DialogContent>
      <DialogHeader>
        <DialogTitle>Очистить все выгрузки и отчеты</DialogTitle>
        <DialogDescription>
          Это действие удалит все файлы выгрузок и отчетов из S3 и выполнит
          TRUNCATE таблиц unload_requests и company_reports. Действие
          необратимо.
        </DialogDescription>
      </DialogHeader>
      <DialogFooter>
        <Button
          variant="outline"
          :disabled="clearingAll"
          @click="clearAllDialog = false"
          >Отмена</Button
        >
        <Button
          variant="destructive"
          :disabled="clearingAll"
          @click="clearAllExports()"
        >
          {{ clearingAll ? "Очистка..." : "Очистить все" }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
