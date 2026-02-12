import { useMutation, useQueryClient } from "@tanstack/react-query";
import { vehicleService } from "@/services/vehicle-service";
import { CreateVehiclePayload, UpdateVehiclePayload } from "@/types/vehicle";
import { toast } from "sonner";
import { useRouter } from "next/navigation";

export function useVehicleMutations() {
  const queryClient = useQueryClient();
  const router = useRouter();

  const createVehicle = useMutation({
    mutationFn: (data: CreateVehiclePayload) => vehicleService.create(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["vehicles"] });
      toast.success("Vehicle created successfully");
      router.push("/vehicles");
    },
    onError: (error: Error) => {
        toast.error(`Failed to create vehicle: ${error.message}`);
    }
  });

  const updateVehicle = useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateVehiclePayload }) => 
      vehicleService.update(id, data),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ["vehicles"] });
      queryClient.invalidateQueries({ queryKey: ["vehicle", variables.id] });
      toast.success("Vehicle updated successfully");
      router.push("/vehicles");
    },
    onError: (error: Error) => {
        toast.error(`Failed to update vehicle: ${error.message}`);
    }
  });

  const deleteVehicle = useMutation({
    mutationFn: (id: string) => vehicleService.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["vehicles"] });
      toast.success("Vehicle deleted successfully");
    },
    onError: (error: Error) => {
        toast.error(`Failed to delete vehicle: ${error.message}`);
    }
  });

  return {
    createVehicle,
    updateVehicle,
    deleteVehicle
  };
}
