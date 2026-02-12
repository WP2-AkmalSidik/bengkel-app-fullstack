import { useQuery, keepPreviousData } from "@tanstack/react-query";
import { vehicleService } from "@/services/vehicle-service";
import { ListParams } from "@/types/api";

export function useVehicles(params?: ListParams) {
  return useQuery({
    queryKey: ["vehicles", params],
    queryFn: () => vehicleService.list(params),
    placeholderData: keepPreviousData,
    staleTime: 30 * 1000, // 30 seconds
  });
}

export function useVehicle(id: string) {
    return useQuery({
        queryKey: ["vehicle", id],
        queryFn: () => vehicleService.getById(id),
        enabled: !!id,
    });
}
