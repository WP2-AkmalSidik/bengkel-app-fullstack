import { fetchApi, fetchApiWithMeta } from "@/lib/api-client";
import { ListParams } from "@/types/api";
import { CreateMechanicPayload, Mechanic, UpdateMechanicPayload } from "@/types/mechanic";

export const mechanicService = {
  list: (params?: ListParams) => 
    fetchApiWithMeta<Mechanic[]>("/mechanics", { params: params as any }),
  
  getById: (id: string) => 
    fetchApi<Mechanic>(`/mechanics/${id}`),
  
  create: (data: CreateMechanicPayload) => 
    fetchApi<Mechanic>("/mechanics", { method: "POST", body: JSON.stringify(data) }),
  
  update: (id: string, data: UpdateMechanicPayload) => 
    fetchApi<Mechanic>(`/mechanics/${id}`, { method: "PUT", body: JSON.stringify(data) }),
  
  delete: (id: string) => 
    fetchApi<void>(`/mechanics/${id}`, { method: "DELETE" }),
};
