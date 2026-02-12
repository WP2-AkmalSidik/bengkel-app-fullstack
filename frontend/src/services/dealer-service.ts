import { fetchApi, fetchApiWithMeta } from "@/lib/api-client";
import { ListParams } from "@/types/api";
import { CreateDealerPayload, Dealer, UpdateDealerPayload } from "@/types/dealer";

export const dealerService = {
  list: (params?: ListParams) => 
    fetchApiWithMeta<Dealer[]>("/dealers", { params: params as any }),
  
  getById: (id: string) => 
    fetchApi<Dealer>(`/dealers/${id}`),
  
  create: (data: CreateDealerPayload) => 
    fetchApi<Dealer>("/dealers", { method: "POST", body: JSON.stringify(data) }),
  
  update: (id: string, data: UpdateDealerPayload) => 
    fetchApi<Dealer>(`/dealers/${id}`, { method: "PUT", body: JSON.stringify(data) }),
  
  delete: (id: string) => 
    fetchApi<void>(`/dealers/${id}`, { method: "DELETE" }),
};
