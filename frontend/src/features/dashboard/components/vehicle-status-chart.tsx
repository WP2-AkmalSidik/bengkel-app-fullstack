"use client";

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { DashboardStats } from "@/types/dashboard";
import { Skeleton } from "@/components/ui/skeleton";
import { StatusBadge } from "@/components/shared/status-badge";

interface VehicleStatusChartProps {
  stats?: DashboardStats;
  isLoading: boolean;
}

export function VehicleStatusChart({ stats, isLoading }: VehicleStatusChartProps) {
  if (isLoading) {
    return <Skeleton className="h-[300px] w-full rounded-xl" />;
  }

  if (!stats) return null;

  const total = stats.total_vehicles || 1; 

  const getPercentage = (count: number) => Math.round((count / total) * 100);

  const statuses = [
    { key: "healthy", label: "Healthy", count: stats.vehicles_by_status?.healthy || 0 },
    { key: "needs_service", label: "Needs Service", count: stats.vehicles_by_status?.needs_service || 0 },
    { key: "in_service", label: "In Service", count: stats.vehicles_by_status?.in_service || 0 },
    { key: "critical", label: "Critical", count: stats.vehicles_by_status?.critical || 0 },
  ];

  return (
    <Card className="col-span-2">
      <CardHeader>
        <CardTitle>Vehicle Health Status</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="space-y-4">
          {statuses.map((status) => (
            <div key={status.key} className="flex items-center">
              <div className="w-32 flex-shrink-0">
                  <StatusBadge status={status.key} />
              </div>
              <div className="w-16 text-right text-sm font-medium mr-4">
                  {status.count}
              </div>
              <div className="flex-1 h-3 bg-muted rounded-full overflow-hidden">
                <div
                  className={`h-full ${getStatusColor(status.key)}`}
                  style={{ width: `${getPercentage(status.count)}%` }}
                />
              </div>
              <div className="w-12 text-right text-xs text-muted-foreground ml-2">
                {getPercentage(status.count)}%
              </div>
            </div>
          ))}
        </div>
      </CardContent>
    </Card>
  );
}

function getStatusColor(status: string) {
  switch (status) {
    case "healthy": return "bg-green-500";
    case "needs_service": return "bg-amber-500";
    case "in_service": return "bg-blue-500";
    case "critical": return "bg-red-500";
    default: return "bg-gray-500";
  }
}
