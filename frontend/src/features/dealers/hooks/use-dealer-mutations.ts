import { useMutation, useQueryClient } from "@tanstack/react-query";
import { dealerService } from "@/services/dealer-service";
import { CreateDealerPayload, UpdateDealerPayload } from "@/types/dealer";
import { toast } from "sonner";
import { useRouter } from "next/navigation";

export function useDealerMutations() {
  const queryClient = useQueryClient();
  const router = useRouter();

  const createDealer = useMutation({
    mutationFn: (data: CreateDealerPayload) => dealerService.create(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["dealers"] });
      toast.success("Dealer created successfully");
      router.push("/dealers");
    },
    onError: (error: Error) => {
        toast.error(`Failed to create dealer: ${error.message}`);
    }
  });

  const updateDealer = useMutation({
    mutationFn: ({ id, data }: { id: string; data: UpdateDealerPayload }) => 
      dealerService.update(id, data),
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({ queryKey: ["dealers"] });
      queryClient.invalidateQueries({ queryKey: ["dealer", variables.id] });
      toast.success("Dealer updated successfully");
      router.push("/dealers");
    },
    onError: (error: Error) => {
        toast.error(`Failed to update dealer: ${error.message}`);
    }
  });

  const deleteDealer = useMutation({
    mutationFn: (id: string) => dealerService.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["dealers"] });
      toast.success("Dealer deleted successfully");
    },
    onError: (error: Error) => {
        toast.error(`Failed to delete dealer: ${error.message}`);
    }
  });

  return {
    createDealer,
    updateDealer,
    deleteDealer
  };
}
