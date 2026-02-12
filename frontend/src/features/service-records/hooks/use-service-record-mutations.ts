import { useMutation, useQueryClient } from "@tanstack/react-query";
import { serviceRecordService } from "@/services/service-record-service";
import { CreateServiceRecordPayload, UpdateServiceRecordPayload } from "@/types/service-record";
import { toast } from "sonner";
import { useRouter } from "next/navigation";

export function useServiceRecordMutations() {
  const queryClient = useQueryClient();
  const router = useRouter();

  const createServiceRecord = useMutation({
    mutationFn: (data: CreateServiceRecordPayload) => serviceRecordService.create(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["service-records"] });
      // Also invalidate dashboard stats as counts change
      queryClient.invalidateQueries({ queryKey: ["dashboard-stats"] });
      toast.success("Service record created successfully");
      router.push("/service-records");
    },
    onError: (error: Error) => {
        toast.error(`Failed to create service record: ${error.message}`);
    }
  });

  const updateServiceRecord = useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateServiceRecordPayload }) => 
      serviceRecordService.update(id, data),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ["service-records"] });
      queryClient.invalidateQueries({ queryKey: ["service-record", variables.id] });
      queryClient.invalidateQueries({ queryKey: ["dashboard-stats"] });
      toast.success("Service record updated successfully");
      router.push("/service-records");
    },
    onError: (error: Error) => {
        toast.error(`Failed to update service record: ${error.message}`);
    }
  });

  const deleteServiceRecord = useMutation({
    mutationFn: (id: string) => serviceRecordService.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["service-records"] });
      queryClient.invalidateQueries({ queryKey: ["dashboard-stats"] });
      toast.success("Service record deleted successfully");
    },
    onError: (error: Error) => {
        toast.error(`Failed to delete service record: ${error.message}`);
    }
  });

  return {
    createServiceRecord,
    updateServiceRecord,
    deleteServiceRecord
  };
}
