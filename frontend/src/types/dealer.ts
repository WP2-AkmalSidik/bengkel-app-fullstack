export interface Dealer {
  id: string;
  name: string;
  address: string;
  phone: string;
  email: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface CreateDealerPayload {
  name: string;
  address?: string;
  phone?: string;
  email?: string;
}

export interface UpdateDealerPayload {
  name: string;
  address?: string;
  phone?: string;
  email?: string;
  is_active: boolean;
}
