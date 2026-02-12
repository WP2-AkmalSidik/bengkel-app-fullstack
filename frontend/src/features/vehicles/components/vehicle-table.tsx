"use client";

import { useState } from "react";
import { useVehicles } from "../hooks/use-vehicles";
import { useDebounce } from "@/hooks/use-debounce";
import { DataTable } from "@/components/shared/data-table";
import { ColumnDef } from "@tanstack/react-table";
import { Vehicle } from "@/types/vehicle";
import { StatusBadge } from "@/components/shared/status-badge";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { Trash2, Edit, Plus } from "lucide-react";
import { format } from "date-fns";
import { useVehicleMutations } from "../hooks/use-vehicle-mutations";
import { FormDialog } from "@/components/shared/form-dialog";
import { VehicleForm } from "./vehicle-form";

export function VehicleTable() {
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const debouncedSearch = useDebounce(search);
  const { deleteVehicle } = useVehicleMutations();

  const [isCreateOpen, setIsCreateOpen] = useState(false);
  const [editingItem, setEditingItem] = useState<Vehicle | null>(null);

  const { data, isLoading } = useVehicles({
    page,
    per_page: 10,
    search: debouncedSearch,
  });

  const columns: ColumnDef<Vehicle>[] = [
    {
      accessorKey: "plate_number",
      header: "Plate Number",
      cell: ({ row }) => (
        <span className="font-medium text-primary">
          {row.original.plate_number}
        </span>
      )
    },
    {
      accessorKey: "brand",
      header: "Brand",
    },
    {
      accessorKey: "model",
      header: "Model",
    },
    {
      accessorKey: "year",
      header: "Year",
    },
    {
      accessorKey: "last_odometer",
      header: "Odometer",
      cell: ({ row }) => `${row.original.last_odometer.toLocaleString()} km`,
    },
    {
      accessorKey: "health_status",
      header: "Status",
      cell: ({ row }) => <StatusBadge status={row.original.health_status} />,
    },
    {
      accessorKey: "updated_at",
      header: "Last Updated",
      cell: ({ row }) => format(new Date(row.original.updated_at), "MMM d, yyyy"),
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
              if (confirm("Are you sure you want to delete this vehicle?")) {
                deleteVehicle.mutate(row.original.id);
              }
            }}
          >
            <Trash2 className="h-4 w-4 text-red-500" />
          </Button>
        </div>
      ),
    }
  ];

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <Input
          placeholder="Search vehicles..."
          value={search}
          onChange={(e) => {
            setSearch(e.target.value);
            setPage(1); // Reset page on search
          }}
          className="max-w-sm"
        />
        <Button onClick={() => setIsCreateOpen(true)}>
          <Plus className="mr-2 h-4 w-4" />
          Add Vehicle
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
        title="Add New Vehicle"
        description="Register a new vehicle."
      >
        <VehicleForm
          onSuccess={() => setIsCreateOpen(false)}
          onCancel={() => setIsCreateOpen(false)}
        />
      </FormDialog>

      <FormDialog
        open={!!editingItem}
        onOpenChange={(open) => !open && setEditingItem(null)}
        title="Edit Vehicle"
        description="Update vehicle details."
      >
        {editingItem && (
          <VehicleForm
            initialData={editingItem}
            onSuccess={() => setEditingItem(null)}
            onCancel={() => setEditingItem(null)}
          />
        )}
      </FormDialog>
    </div>
  );
}
