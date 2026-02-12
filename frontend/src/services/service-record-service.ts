import { fetchApi, fetchApiWithMeta } from "@/lib/api-client";
import { ListParams } from "@/types/api";
import { CreateServiceRecordPayload, ServiceRecord, UpdateServiceRecordPayload } from "@/types/service-record";

export const serviceRecordService = {
  list: (params?: ListParams) => 
    fetchApiWithMeta<ServiceRecord[]>("/service-records", { params: params as any }),
  
  getById: (id: string) => 
    fetchApi<ServiceRecord>(`/service-records/${id}`),
  
  create: (data: CreateServiceRecordPayload) => 
    fetchApi<ServiceRecord>("/service-records", { method: "POST", body: JSON.stringify(data) }),
  
  update: (id: string, data: UpdateServiceRecordPayload) => 
    fetchApi<ServiceRecord>(`/service-records/${id}`, { method: "PUT", body: JSON.stringify(data) }),
  
  delete: (id: string) => 
    fetchApi<void>(`/service-records/${id}`, { method: "DELETE" }),
};
