"use client";

import { useVehicles } from "@/features/vehicles/hooks/use-vehicles";
import { VehicleTable } from "@/features/vehicles/components/vehicle-table";
import { PageHeader } from "@/components/shared/page-header";
import { Skeleton } from "@/components/ui/skeleton";

function VehicleTableSkeleton() {
  return <Skeleton className="w-full h-[400px]" />;
}

export default function VehiclesPage() {
  return (
    <div className="flex flex-col gap-6 p-6">
      <PageHeader
        title="Vehicles"
        description="Manage registered vehicles and view their service history."
      />
      <div className="rounded-md border p-4 bg-background">
          <VehicleTable />
      </div>
    </div>
  );
}
