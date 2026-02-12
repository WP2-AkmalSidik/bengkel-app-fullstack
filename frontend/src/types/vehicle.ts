export type VehicleStatus = "healthy" | "needs_service" | "in_service" | "critical";

export interface Vehicle {
  id: string;
  dealer_id: string;
  plate_number: string;
  brand: string;
  model: string;
  year: number;
  color: string;
  vin: string;
  last_odometer: number;
  health_status: VehicleStatus;
  created_at: string;
  updated_at: string;
}

export interface CreateVehiclePayload {
  dealer_id: string;
  plate_number: string;
  brand: string;
  model: string;
  year: number;
  color?: string;
  vin?: string;
}

export interface UpdateVehiclePayload {
  dealer_id: string;
  plate_number: string;
  brand: string;
  model: string;
  year: number;
  color?: string;
  vin?: string;
}
