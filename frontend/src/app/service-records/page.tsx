"use client";

import { ServiceRecordTable } from "@/features/service-records/components/service-record-table";
import { PageHeader } from "@/components/shared/page-header";

export default function ServiceRecordsPage() {
  return (
    <div className="flex flex-col gap-6 p-6">
      <PageHeader
        title="Service Records"
        description="History of all services performed in the workshop."
      />
      <div className="rounded-md border p-4 bg-background">
          <ServiceRecordTable />
      </div>
    </div>
  );
}
