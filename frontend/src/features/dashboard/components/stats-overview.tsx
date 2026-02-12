"use client";

import { Car, Wrench, Users, Store } from "lucide-react";
import { StatCard } from "@/components/shared/stat-card";
import { DashboardStats } from "@/types/dashboard";
import { Skeleton } from "@/components/ui/skeleton";

interface StatsOverviewProps {
  stats?: DashboardStats;
  isLoading: boolean;
}

export function StatsOverview({ stats, isLoading }: StatsOverviewProps) {
  if (isLoading) {
    return (
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        {Array.from({ length: 4 }).map((_, i) => (
          <Skeleton key={i} className="h-32 rounded-xl" />
        ))}
      </div>
    );
  }

  if (!stats) return null;

  return (
    <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
      <StatCard
        title="Total Vehicles"
        value={stats.total_vehicles}
        icon={Car}
        description="Registered in system"
      />
      <StatCard
        title="Active Services"
        value={stats.total_service_records} // This might need to be filtered for active ones if backend supported it, using total for now
        icon={Wrench}
        description="All time records"
      />
      <StatCard
        title="Total Mechanics"
        value={stats.total_mechanics}
        icon={Users}
        description="Active mechanics"
      />
      <StatCard
        title="Partner Dealers"
        value={stats.total_dealers}
        icon={Store}
        description="Registered dealers"
      />
    </div>
  );
}
