"use client";

import { useDashboardStats } from "@/features/dashboard/hooks/use-dashboard-stats";
import { StatsOverview } from "@/features/dashboard/components/stats-overview";
import { VehicleStatusChart } from "@/features/dashboard/components/vehicle-status-chart";
import { PageHeader } from "@/components/shared/page-header";

export default function DashboardPage() {
  const { data: stats, isLoading, error } = useDashboardStats();

  if (error) {
    return <div className="p-8 text-red-500">Failed to load dashboard stats.</div>;
  }

  return (
    <div className="flex flex-col gap-6 p-6">
      <PageHeader
        title="Dashboard"
        description="Overview of your workshop performance and vehicle status."
      />
      
      <StatsOverview stats={stats} isLoading={isLoading} />
      
      <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-7">
        <div className="col-span-4 lg:col-span-3">
          <VehicleStatusChart stats={stats} isLoading={isLoading} />
        </div>
        
        {/* Placeholder for Recent Services or Top Mechanics */}
        <div className="col-span-4 lg:col-span-4 p-6 border rounded-xl bg-card text-card-foreground shadow-sm">
             <h3 className="font-semibold mb-4">Recent Activity</h3>
             <p className="text-muted-foreground text-sm">No recent activity to display.</p>
        </div>
      </div>
    </div>
  );
}
