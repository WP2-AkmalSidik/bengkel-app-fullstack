"use client";

import { useState } from "react";
import { useMechanics } from "../hooks/use-mechanics";
import { useMechanicMutations } from "../hooks/use-mechanic-mutations";
import { useDebounce } from "@/hooks/use-debounce";
import { DataTable } from "@/components/shared/data-table";
import { ColumnDef } from "@tanstack/react-table";
import { Mechanic } from "@/types/mechanic";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Plus, Trash2, Edit } from "lucide-react";
import Link from "next/link";
import { StatusBadge } from "@/components/shared/status-badge";
import { FormDialog } from "@/components/shared/form-dialog";
import { MechanicForm } from "./mechanic-form";

export function MechanicTable() {
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const debouncedSearch = useDebounce(search);
  const { deleteMechanic } = useMechanicMutations();

  const [isCreateOpen, setIsCreateOpen] = useState(false);
  const [editingItem, setEditingItem] = useState<Mechanic | null>(null);

  const { data, isLoading } = useMechanics({
    page,
    per_page: 10,
    search: debouncedSearch,
  });

  const columns: ColumnDef<Mechanic>[] = [
    {
      accessorKey: "name",
      header: "Name",
    },
    {
      accessorKey: "specialization",
      header: "Specialization",
      cell: ({ row }) => row.original.specialization || "-",
    },
    {
      accessorKey: "available",
      header: "Status",
      cell: ({ row }) => (
          <StatusBadge 
            status={row.original.available ? "active" : "inactive"} 
            label={row.original.available ? "Available" : "Busy/Unavailable"}
          />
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
                    if (confirm("Are you sure you want to delete this mechanic?")) {
                        deleteMechanic.mutate(row.original.id);
                    }
                }}
            >
                <Trash2 className="h-4 w-4 text-red-500" />
            </Button>
        </div>
      ),
    },
  ];

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <Input
          placeholder="Search mechanics..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="max-w-sm"
        />
        <Button onClick={() => setIsCreateOpen(true)}>
          <Plus className="mr-2 h-4 w-4" />
          Add Mechanic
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
        title="Add New Mechanic"
        description="Register a new mechanic."
      >
        <MechanicForm 
            onSuccess={() => setIsCreateOpen(false)}
            onCancel={() => setIsCreateOpen(false)}
        />
      </FormDialog>

      <FormDialog
         open={!!editingItem}
         onOpenChange={(open) => !open && setEditingItem(null)}
         title="Edit Mechanic"
         description="Update mechanic details."
       >
         {editingItem && (
             <MechanicForm 
                 initialData={editingItem} 
                 onSuccess={() => setEditingItem(null)}
                 onCancel={() => setEditingItem(null)}
             />
         )}
       </FormDialog>
    </div>
  );
}
