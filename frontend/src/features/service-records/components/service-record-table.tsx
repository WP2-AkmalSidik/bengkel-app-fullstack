"use client";

import { useState } from "react";
import { useServiceRecords } from "../hooks/use-service-records";
import { useDebounce } from "@/hooks/use-debounce";
import { DataTable } from "@/components/shared/data-table";
import { ColumnDef } from "@tanstack/react-table";
import { ServiceRecord } from "@/types/service-record";
import { StatusBadge } from "@/components/shared/status-badge";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { Trash2, Edit, Plus } from "lucide-react";
import Link from "next/link";
import { format } from "date-fns";
import { FormDialog } from "@/components/shared/form-dialog";
import { ServiceRecordForm } from "./service-record-form";
import { useServiceRecordMutations } from "../hooks/use-service-record-mutations";

export function ServiceRecordTable() {
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const debouncedSearch = useDebounce(search);
  const { deleteServiceRecord } = useServiceRecordMutations();

  const [isCreateOpen, setIsCreateOpen] = useState(false);
  const [editingItem, setEditingItem] = useState<ServiceRecord | null>(null);

  const { data, isLoading } = useServiceRecords({
    page,
    per_page: 10,
    // search: debouncedSearch, 
  });

  const columns: ColumnDef<ServiceRecord>[] = [
    {
      accessorKey: "service_date",
      header: "Date",
      cell: ({ row }) => format(new Date(row.original.service_date), "MMM d, yyyy"),
    },
    {
      accessorKey: "vehicle.plate_number", 
      header: "Vehicle",
      cell: ({ row }) => row.original.vehicle_info || "N/A",
    },
    {
        accessorKey: "service_type",
        header: "Type",
        cell: ({ row }) => <StatusBadge status={row.original.service_type} />,
    },
    {
        accessorKey: "status",
        header: "Status",
        cell: ({ row }) => <StatusBadge status={row.original.status} />,
    },
    {
      accessorKey: "mechanic_name",
      header: "Mechanic",
      cell: ({ row }) => row.original.mechanic_name || "N/A",
    },
    {
      accessorKey: "cost",
      header: "Cost",
      cell: ({ row }) => 
        new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR" }).format(
          row.original.cost
        ),
    },
    {
        id: "actions",
        cell: ({ row }) => (
            <div className="flex gap-2">
                <Button variant="ghost" size="icon" onClick={() => setEditingItem(row.original)}>
                    <Edit className="h-4 w-4 text-blue-500" />
                </Button>
                 <Button 
                    variant="ghost" 
                    size="icon" 
                    onClick={() => {
                        if (confirm("Are you sure you want to delete this record?")) {
                             deleteServiceRecord.mutate(row.original.id);
                        }
                    }}
                >
                    <Trash2 className="h-4 w-4 text-red-500" />
                </Button>
            </div>
            // <Link href={`/service-records/${row.original.id}`} className="text-primary hover:underline text-sm">
            //     View
            // </Link>
        )
    }
  ];

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <div className="w-full"></div> 
        <Button onClick={() => setIsCreateOpen(true)}>
             <Plus className="mr-2 h-4 w-4" />
             Add Record
        </Button>
      </div>

      <DataTable
        columns={columns}
        data={data?.data || []}
        meta={data?.meta}
        onPageChange={setPage}
        isLoading={isLoading}
      />

      <FormDialog
         open={isCreateOpen}
         onOpenChange={setIsCreateOpen}
         title="Add New Service Record"
         description="Log a new service record."
       >
         <ServiceRecordForm 
             onSuccess={() => setIsCreateOpen(false)}
             onCancel={() => setIsCreateOpen(false)}
         />
       </FormDialog>
 
       <FormDialog
          open={!!editingItem}
          onOpenChange={(open) => !open && setEditingItem(null)}
          title="Edit Service Record"
          description="Update service record details."
        >
          {editingItem && (
              <ServiceRecordForm 
                  initialData={editingItem} 
                  onSuccess={() => setEditingItem(null)}
                  onCancel={() => setEditingItem(null)}
              />
          )}
        </FormDialog>
    </div>
  );
}
