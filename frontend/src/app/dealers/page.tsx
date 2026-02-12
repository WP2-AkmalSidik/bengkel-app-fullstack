"use client";

import { Suspense } from "react";
import { DealerTable } from "@/features/dealers/components/dealer-table";
import { SkeletonTable } from "@/components/shared/skeleton-table";
import { PageHeader } from "@/components/shared/page-header";

export default function DealersPage() {
  return (
    <div className="space-y-6">
      <PageHeader
        title="Dealers"
        description="Manage your partner dealers."
      />
      
      <Suspense fallback={<SkeletonTable />}>
        <DealerTable />
      </Suspense>
    </div>
  );
}
