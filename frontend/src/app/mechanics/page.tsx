"use client";

import { Suspense } from "react";
import { MechanicTable } from "@/features/mechanics/components/mechanic-table";
import { SkeletonTable } from "@/components/shared/skeleton-table";
import { PageHeader } from "@/components/shared/page-header";

export default function MechanicsPage() {
  return (
    <div className="space-y-6">
      <PageHeader
        title="Mechanics"
        description="Manage your workshop mechanics."
      />
      
      <Suspense fallback={<SkeletonTable />}>
        <MechanicTable />
      </Suspense>
    </div>
  );
}
