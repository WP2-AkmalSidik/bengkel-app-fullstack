import { useQuery, keepPreviousData } from "@tanstack/react-query";
import { serviceRecordService } from "@/services/service-record-service";
import { ListParams } from "@/types/api";

export function useServiceRecords(params?: ListParams) {
  return useQuery({
    queryKey: ["service-records", params],
    queryFn: () => serviceRecordService.list(params),
    placeholderData: keepPreviousData,
    staleTime: 30 * 1000,
  });
}

export function useServiceRecord(id: string) {
    return useQuery({
        queryKey: ["service-record", id],
        queryFn: () => serviceRecordService.getById(id),
        enabled: !!id,
    });
}
