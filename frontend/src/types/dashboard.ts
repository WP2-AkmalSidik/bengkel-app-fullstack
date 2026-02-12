export interface MonthlyCount {
  month: string;
  count: number;
}

export interface MechanicStats {
  mechanic_id: string;
  mechanic_name: string;
  total_jobs: number;
}

export interface MonthlyRevenue {
  month: string;
  revenue: number;
}

export interface DashboardStats {
  total_vehicles: number;
  total_mechanics: number;
  total_service_records: number;
  total_dealers: number;
  vehicles_by_status: Record<string, number>;
  services_by_status: Record<string, number>;
  monthly_services: MonthlyCount[];
  top_mechanics: MechanicStats[];
  monthly_revenue: MonthlyRevenue[];
}
