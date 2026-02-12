"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { mechanicSchema, MechanicFormValues } from "../schemas/mechanic-schema";
import { useMechanicMutations } from "../hooks/use-mechanic-mutations";
import { Button } from "@/components/ui/button";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
  FormDescription
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { Checkbox } from "@/components/ui/checkbox";
import { Loader2 } from "lucide-react";
import { useRouter } from "next/navigation";

interface MechanicFormProps {
  initialData?: any;
  onSuccess?: () => void;
  onCancel?: () => void;
}

export function MechanicForm({ initialData, onSuccess, onCancel }: MechanicFormProps) {
  const { createMechanic, updateMechanic } = useMechanicMutations();

  const form = useForm<MechanicFormValues>({
    resolver: zodResolver(mechanicSchema) as any,
    defaultValues: initialData || {
      name: "",
      specialization: "",
      contact_number: "",
      available: true,
      dealer_id: "",
      is_active: true,
    },
  });

  const onSubmit = (data: MechanicFormValues) => {
    if (initialData) {
      // Ensure is_active is included for updates, defaulting to true if not present
      const updatePayload = {
        ...data,
        is_active: initialData.is_active ?? true
      };
      updateMechanic.mutate({ id: initialData.id, data: updatePayload }, {
        onSuccess: () => onSuccess?.()
      });
    } else {
      createMechanic.mutate(data, {
        onSuccess: () => onSuccess?.()
      });
    }
  };

  const isLoading = createMechanic.isPending || (updateMechanic && updateMechanic.isPending);

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6 max-w-md bg-card p-6 rounded-xl border shadow-sm">

        <FormField
          control={form.control}
          name="dealer_id"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Dealer</FormLabel>
              {/* ToDo: Add Dealer Select here. For now input string */}
              <FormControl>
                <Input placeholder="Dealer ID" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="name"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Name</FormLabel>
              <FormControl>
                <Input placeholder="Mechanic Name" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="specialization"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Specialization</FormLabel>
              <FormControl>
                <Input placeholder="General, Engine, Transmission..." {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="contact_number"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Contact Number (Optional)</FormLabel>
              <FormControl>
                <Input placeholder="0812..." {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="available"
          render={({ field }) => (
            <FormItem className="flex flex-row items-start space-x-3 space-y-0 rounded-md border p-4 shadow-sm">
              <FormControl>
                <Checkbox
                  checked={field.value}
                  onCheckedChange={field.onChange}
                />
              </FormControl>
              <div className="space-y-1 leading-none">
                <FormLabel>
                  Available
                </FormLabel>
                <FormDescription>
                  Is the mechanic currently available for new jobs?
                </FormDescription>
              </div>
            </FormItem>
          )}
        />

        <div className="flex justify-end gap-2 pt-4">
          <Button type="button" variant="outline" onClick={onCancel}>
            Cancel
          </Button>
          <Button type="submit" disabled={isLoading}>
            {isLoading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
            {initialData ? "Update Mechanic" : "Create Mechanic"}
          </Button>
        </div>
      </form>
    </Form>
  );
}
