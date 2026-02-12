import { useQuery, keepPreviousData } from "@tanstack/react-query";
import { dealerService } from "@/services/dealer-service";
import { ListParams } from "@/types/api";

export function useDealers(params?: ListParams) {
  return useQuery({
    queryKey: ["dealers", params],
    queryFn: () => dealerService.list(params),
    placeholderData: keepPreviousData,
    staleTime: 5 * 60 * 1000, // 5 minutes (dealers change rarely)
  });
}

export function useDealer(id: string) {
    return useQuery({
        queryKey: ["dealer", id],
        queryFn: () => dealerService.getById(id),
        enabled: !!id,
    });
}
