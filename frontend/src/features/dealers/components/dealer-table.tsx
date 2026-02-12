"use client";

import { useState } from "react";
import { useDealers } from "../hooks/use-dealers";
import { useDealerMutations } from "../hooks/use-dealer-mutations";
import { useDebounce } from "@/hooks/use-debounce";
import { DataTable } from "@/components/shared/data-table";
import { ColumnDef } from "@tanstack/react-table";
import { Dealer } from "@/types/dealer";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Plus, Trash2, Edit } from "lucide-react"; // Import Edit icon
import Link from "next/link";
import { FormDialog } from "@/components/shared/form-dialog";
import { DealerForm } from "./dealer-form";
// import {
//   AlertDialog,
//   AlertDialogAction,
//   AlertDialogCancel,
//   AlertDialogContent,
//   AlertDialogDescription,
//   AlertDialogFooter,
//   AlertDialogHeader,
//   AlertDialogTitle,
//   AlertDialogTrigger,
// } from "@/components/ui/alert-dialog"; // Can add delete confirmation later

export function DealerTable() {
  const [page, setPage] = useState(1);
  const [search, setSearch] = useState("");
  const debouncedSearch = useDebounce(search);
  const { deleteDealer } = useDealerMutations();

  const [isCreateOpen, setIsCreateOpen] = useState(false);
  const [editingItem, setEditingItem] = useState<Dealer | null>(null);

  const { data, isLoading } = useDealers({
    page,
    per_page: 10,
    search: debouncedSearch,
  });

  const columns: ColumnDef<Dealer>[] = [
    {
      accessorKey: "name",
      header: "Name",
    },
    {
      accessorKey: "location",
      header: "Location",
    },
    {
      accessorKey: "contact_number",
      header: "Contact",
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
                    if (confirm("Are you sure you want to delete this dealer?")) {
                        deleteDealer.mutate(row.original.id);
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
          placeholder="Search dealers..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="max-w-sm"
        />
        <Button onClick={() => setIsCreateOpen(true)}>
          <Plus className="mr-2 h-4 w-4" />
          Add Dealer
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
        title="Add New Dealer"
        description="Register a new dealer partner."
      >
        <DealerForm 
            onSuccess={() => setIsCreateOpen(false)}
            onCancel={() => setIsCreateOpen(false)}
        />
      </FormDialog>

      <FormDialog
        open={!!editingItem}
        onOpenChange={(open) => !open && setEditingItem(null)}
        title="Edit Dealer"
        description="Update dealer information."
      >
        {editingItem && (
            <DealerForm 
                initialData={editingItem} 
                onSuccess={() => setEditingItem(null)}
                onCancel={() => setEditingItem(null)}
            />
        )}
      </FormDialog>
    </div>
  );
}
