export interface Mechanic {
  id: string;
  dealer_id: string;
  name: string;
  phone: string;
  specialization: string;
  is_active: boolean;
  available: boolean;
  dealer_name?: string;
  created_at: string;
  updated_at: string;
}

export interface CreateMechanicPayload {
  dealer_id: string;
  name: string;
  phone?: string;
  specialization?: string;
}

export interface UpdateMechanicPayload {
  dealer_id: string;
  name: string;
  phone?: string;
  specialization?: string;
  is_active: boolean;
}
