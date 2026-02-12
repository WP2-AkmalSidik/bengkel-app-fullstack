import { fetchApi, fetchApiWithMeta } from "@/lib/api-client";
import { ApiResponse, ListParams } from "@/types/api";
import { CreateVehiclePayload, UpdateVehiclePayload, Vehicle } from "@/types/vehicle";

export const vehicleService = {
  list: (params?: ListParams) => 
    fetchApiWithMeta<Vehicle[]>("/vehicles", { params: params as any }),
  
  getById: (id: string) => 
    fetchApi<Vehicle>(`/vehicles/${id}`),
  
  create: (data: CreateVehiclePayload) => 
    fetchApi<Vehicle>("/vehicles", { method: "POST", body: JSON.stringify(data) }),
  
  update: (id: string, data: UpdateVehiclePayload) => 
    fetchApi<Vehicle>(`/vehicles/${id}`, { method: "PUT", body: JSON.stringify(data) }),
  
  delete: (id: string) => 
    fetchApi<void>(`/vehicles/${id}`, { method: "DELETE" }),

  getServiceHistory: (vehicleId: string, params?: ListParams) =>
    fetchApiWithMeta<any>(`/vehicles/${vehicleId}/service-records`, { params: params as any }),
};
