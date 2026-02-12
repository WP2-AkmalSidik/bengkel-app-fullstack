"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { vehicleSchema, VehicleFormValues } from "../schemas/vehicle-schema";
import { useDealers } from "@/features/dealers/hooks/use-dealers";
import { useVehicleMutations } from "../hooks/use-vehicle-mutations";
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Loader2 } from "lucide-react";
import { useRouter } from "next/navigation";

interface VehicleFormProps {
    initialData?: any;
    onSuccess?: () => void;
    onCancel?: () => void;
}

export function VehicleForm({ initialData, onSuccess, onCancel }: VehicleFormProps) {
  const router = useRouter();
  const { createVehicle, updateVehicle } = useVehicleMutations();
  const { data: dealersData, isLoading: isLoadingDealers } = useDealers({ per_page: 100 }); // Fetch all dealers

  const form = useForm<VehicleFormValues>({
    resolver: zodResolver(vehicleSchema) as any,
    defaultValues: {
      plate_number: "",
      brand: "",
      model: "",
      year: new Date().getFullYear(),
      color: "",
      vin: "",
      dealer_id: "",
      ...initialData
    },
  });

  const onSubmit = (data: VehicleFormValues) => {
    if (initialData) {
        // updateVehicle.mutate({ id: initialData.id, data }, { onSuccess: () => onSuccess?.() });
    } else {
        createVehicle.mutate(data, {
             onSuccess: () => onSuccess?.()
        });
    }
  };

  const isLoading = createVehicle.isPending || (updateVehicle && updateVehicle.isPending);

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6 max-w-2xl bg-card p-6 rounded-xl border shadow-sm">
        
        <FormField
          control={form.control}
          name="dealer_id"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Dealer</FormLabel>
              <Select onValueChange={field.onChange} defaultValue={field.value} disabled={isLoadingDealers}>
                <FormControl>
                  <SelectTrigger>
                    <SelectValue placeholder="Select a dealer" />
                  </SelectTrigger>
                </FormControl>
                <SelectContent>
                  {dealersData?.data?.map((dealer) => (
                    <SelectItem key={dealer.id} value={dealer.id}>
                      {dealer.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <FormMessage />
            </FormItem>
          )}
        />

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <FormField
            control={form.control}
            name="plate_number"
            render={({ field }) => (
                <FormItem>
                <FormLabel>Plate Number</FormLabel>
                <FormControl>
                    <Input placeholder="B 1234 XYZ" {...field} />
                </FormControl>
                <FormMessage />
                </FormItem>
            )}
            />

            <FormField
            control={form.control}
            name="year"
            render={({ field }) => (
                <FormItem>
                <FormLabel>Year</FormLabel>
                <FormControl>
                    <Input type="number" {...field} />
                </FormControl>
                <FormMessage />
                </FormItem>
            )}
            />
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <FormField
            control={form.control}
            name="brand"
            render={({ field }) => (
                <FormItem>
                <FormLabel>Brand</FormLabel>
                <FormControl>
                    <Input placeholder="Toyota" {...field} />
                </FormControl>
                <FormMessage />
                </FormItem>
            )}
            />

            <FormField
            control={form.control}
            name="model"
            render={({ field }) => (
                <FormItem>
                <FormLabel>Model</FormLabel>
                <FormControl>
                    <Input placeholder="Avanza" {...field} />
                </FormControl>
                <FormMessage />
                </FormItem>
            )}
            />
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <FormField
            control={form.control}
            name="color"
            render={({ field }) => (
                <FormItem>
                <FormLabel>Color</FormLabel>
                <FormControl>
                    <Input placeholder="Silver" {...field} />
                </FormControl>
                <FormMessage />
                </FormItem>
            )}
            />

            <FormField
            control={form.control}
            name="vin"
            render={({ field }) => (
                <FormItem>
                <FormLabel>VIN (Optional)</FormLabel>
                <FormControl>
                    <Input placeholder="Chassis Number" {...field} />
                </FormControl>
                <FormMessage />
                </FormItem>
            )}
            />
        </div>

        <div className="flex justify-end gap-2 pt-4">
            <Button type="button" variant="outline" onClick={onCancel}>
                Cancel
            </Button>
            <Button type="submit" disabled={isLoading}>
                {isLoading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                {initialData ? "Update Vehicle" : "Create Vehicle"}
            </Button>
        </div>
      </form>
    </Form>
  );
}
