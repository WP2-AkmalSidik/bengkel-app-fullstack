export type ServiceType = "routine" | "repair" | "inspection" | "emergency" | "overhaul";
export type ServiceRecordStatus = "pending" | "in_progress" | "completed" | "cancelled";

export interface ServiceRecord {
  id: string;
  vehicle_id: string;
  mechanic_id: string;
  dealer_id: string;
  odometer: number;
  service_type: ServiceType;
  description: string;
  parts_used: any; // valid JSON
  cost: number;
  status: ServiceRecordStatus;
  service_date: string;
  completed_at?: string;
  notes: string;
  vehicle_info?: string;
  mechanic_name?: string;
  dealer_name?: string;
  created_at: string;
  updated_at: string;
}

export interface CreateServiceRecordPayload {
  vehicle_id: string;
  mechanic_id: string;
  dealer_id: string;
  odometer: number;
  service_type: ServiceType;
  description?: string;
  parts_used?: any;
  cost: number;
  service_date: string;
  notes?: string;
}

export interface UpdateServiceRecordPayload {
  mechanic_id: string;
  odometer: number;
  service_type: ServiceType;
  description?: string;
  parts_used?: any;
  cost: number;
  status: ServiceRecordStatus;
  service_date: string;
  notes?: string;
}
