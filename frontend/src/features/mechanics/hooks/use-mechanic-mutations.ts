import { useMutation, useQueryClient } from "@tanstack/react-query";
import { mechanicService } from "@/services/mechanic-service";
import { CreateMechanicPayload, UpdateMechanicPayload } from "@/types/mechanic";
import { toast } from "sonner";
import { useRouter } from "next/navigation";

export function useMechanicMutations() {
  const queryClient = useQueryClient();
  const router = useRouter();

  const createMechanic = useMutation({
    mutationFn: (data: CreateMechanicPayload) => mechanicService.create(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["mechanics"] });
      toast.success("Mechanic created successfully");
      router.push("/mechanics");
    },
    onError: (error: Error) => {
        toast.error(`Failed to create mechanic: ${error.message}`);
    }
  });

  const updateMechanic = useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateMechanicPayload }) => 
        mechanicService.update(id, data),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ["mechanics"] });
      queryClient.invalidateQueries({ queryKey: ["mechanic", variables.id] });
      toast.success("Mechanic updated successfully");
      router.push("/mechanics");
    },
    onError: (error: Error) => {
        toast.error(`Failed to update mechanic: ${error.message}`);
    }
  });

  const deleteMechanic = useMutation({
    mutationFn: (id: string) => mechanicService.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["mechanics"] });
      toast.success("Mechanic deleted successfully");
    },
    onError: (error: Error) => {
        toast.error(`Failed to delete mechanic: ${error.message}`);
    }
  });

  return {
    createMechanic,
    updateMechanic,
    deleteMechanic
  };
}
