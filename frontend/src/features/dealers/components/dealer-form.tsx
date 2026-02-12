"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { dealerSchema, DealerFormValues } from "../schemas/dealer-schema";
import { useDealerMutations } from "../hooks/use-dealer-mutations";
import { Button } from "@/components/ui/button";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { Loader2 } from "lucide-react";
import { useRouter } from "next/navigation";

interface DealerFormProps {
    initialData?: any;
    onSuccess?: () => void;
    onCancel?: () => void;
}

export function DealerForm({ initialData, onSuccess, onCancel }: DealerFormProps) {
  const { createDealer, updateDealer } = useDealerMutations();

  const form = useForm<DealerFormValues>({
    resolver: zodResolver(dealerSchema) as any,
    defaultValues: initialData || {
      name: "",
      location: "",
      contact_number: "",
      is_active: true,
    },
  });

  const onSubmit = (data: DealerFormValues) => {
    if (initialData) {
        const updatePayload = {
            ...data,
            is_active: initialData.is_active ?? true
        };
        updateDealer.mutate({ id: initialData.id, data: updatePayload }, {
            onSuccess: () => onSuccess?.()
        });
    } else {
        createDealer.mutate(data, {
            onSuccess: () => onSuccess?.()
        });
    }
  };

  const isLoading = createDealer.isPending || (updateDealer && updateDealer.isPending);

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
        
        <FormField
          control={form.control}
          name="name"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Name</FormLabel>
              <FormControl>
                <Input placeholder="Dealer Name" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="location"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Location</FormLabel>
              <FormControl>
                <Input placeholder="Jakarta" {...field} />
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
              <FormLabel>Contact Number</FormLabel>
              <FormControl>
                <Input placeholder="0812..." {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <div className="flex justify-end gap-2 pt-4">
            <Button type="button" variant="outline" onClick={onCancel}>
                Cancel
            </Button>
            <Button type="submit" disabled={isLoading}>
                {isLoading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                {initialData ? "Update Dealer" : "Create Dealer"}
            </Button>
        </div>
      </form>
    </Form>
  );
}
