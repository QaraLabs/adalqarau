import { createClient } from "@connectrpc/connect";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { UnloadExcelService } from "@/gen/unload_excel/v1/unload_excel_pb";
import { transport } from "./transport";

const client = createClient(UnloadExcelService, transport);

export function useUnloadList(login: string, refetchInterval?: number | false) {
  return useQuery({
    queryKey: ["unloads", login],
    queryFn: () => client.getUnloadList({ login }),
    enabled: !!login,
    refetchInterval,
  });
}

export function useCreateUnload(opts?: { onSuccess?: () => void }) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (params: {
      priority: number;
      indicator: number;
      author: string;
      request?: {
        page?: number;
        limit?: number;
        isFetchAll?: boolean;
        searchText?: any;
      };
    }) =>
      client.createUnload({
        ...params,
        request: params.request ?? { isFetchAll: true },
      }),
    onSuccess: () => {
      toast.success("Выгрузка создана");
      qc.invalidateQueries({ queryKey: ["unloads"] });
      opts?.onSuccess?.();
    },
    onError: (e: any) => toast.error(e?.message ?? "Ошибка"),
  });
}

export function useCancelUnload() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (unloadId: bigint) => client.cancelUnload({ unloadId }),
    onSuccess: () => {
      toast.success("Выгрузка отменена");
      qc.invalidateQueries({ queryKey: ["unloads"] });
    },
    onError: (e: any) => toast.error(e?.message ?? "Ошибка"),
  });
}

export function useDownloadUnload() {
  return useMutation({
    mutationFn: (unloadId: bigint) => client.downloadUnload({ unloadId }),
    onSuccess: (res) => window.open(res.url, "_blank"),
    onError: (e: any) => toast.error(e?.message ?? "Ошибка"),
  });
}
