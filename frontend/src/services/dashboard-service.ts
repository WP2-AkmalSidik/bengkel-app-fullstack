import { fetchApi } from "@/lib/api-client";
import { DashboardStats } from "@/types/dashboard";

export const dashboardService = {
  getStats: () => fetchApi<DashboardStats>("/dashboard/stats"),
};
