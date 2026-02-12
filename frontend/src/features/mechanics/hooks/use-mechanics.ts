import { useQuery, keepPreviousData } from "@tanstack/react-query";
import { mechanicService } from "@/services/mechanic-service";
import { ListParams } from "@/types/api";

export function useMechanics(params?: ListParams) {
  return useQuery({
    queryKey: ["mechanics", params],
    queryFn: () => mechanicService.list(params),
    placeholderData: keepPreviousData,
    staleTime: 5 * 60 * 1000,
  });
}
