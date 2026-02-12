"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { serviceRecordSchema, ServiceRecordFormValues } from "@/features/service-records/schemas/service-record-schema";
import { useServiceRecordMutations } from "@/features/service-records/hooks/use-service-record-mutations";
import { useVehicles } from "@/features/vehicles/hooks/use-vehicles";
import { useMechanics } from "@/features/mechanics/hooks/use-mechanics";
import { useDealers } from "@/features/dealers/hooks/use-dealers";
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
import { Textarea } from "@/components/ui/textarea";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Loader2 } from "lucide-react";
import { useRouter } from "next/navigation";
import { format } from "date-fns";

interface ServiceRecordFormProps {
    initialData?: any;
    onSuccess?: () => void;
    onCancel?: () => void;
}

export function ServiceRecordForm({ initialData, onSuccess, onCancel }: ServiceRecordFormProps) {
  // const router = useRouter(); // Removed router
  const { createServiceRecord, updateServiceRecord } = useServiceRecordMutations();
  
  // Fetch lists for dropdowns
  const { data: vehiclesData, isLoading: isLoadingVehicles } = useVehicles({ per_page: 100 });
  const { data: mechanicsData, isLoading: isLoadingMechanics } = useMechanics({ per_page: 100 });
  const { data: dealersData, isLoading: isLoadingDealers } = useDealers({ per_page: 100 });

  const form = useForm<ServiceRecordFormValues>({
    resolver: zodResolver(serviceRecordSchema) as any,
    defaultValues: {
      vehicle_id: "",
      mechanic_id: "",
      dealer_id: "",
      service_type: "routine",
      service_date: format(new Date(), "yyyy-MM-dd"),
      odometer: 0,
      cost: 0,
      description: "",
      notes: "",
      ...initialData
    },
  });

  const onSubmit = (data: ServiceRecordFormValues) => {
      if (initialData) {
        // Only include status if we are updating, defaulting to existing status or 'pending'
        const updatePayload = {
            ...data,
            status: initialData.status || 'pending'
        };
        updateServiceRecord.mutate({ id: initialData.id, data: updatePayload }, {
            onSuccess: () => onSuccess?.()
        });
      } else {
        createServiceRecord.mutate(data, {
            onSuccess: () => onSuccess?.()
        });
      }
  };

  const isLoading = createServiceRecord.isPending || (updateServiceRecord && updateServiceRecord.isPending);

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6 max-w-2xl bg-card p-6 rounded-xl border shadow-sm">
        
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <FormField
            control={form.control}
            name="vehicle_id"
            render={({ field }) => (
                <FormItem>
                <FormLabel>Vehicle</FormLabel>
                <Select onValueChange={field.onChange} defaultValue={field.value} disabled={isLoadingVehicles}>
                    <FormControl>
                    <SelectTrigger>
                        <SelectValue placeholder="Select vehicle" />
                    </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                    {vehiclesData?.data?.map((vehicle) => (
                        <SelectItem key={vehicle.id} value={vehicle.id}>
                        {vehicle.plate_number} - {vehicle.model}
                        </SelectItem>
                    ))}
                    </SelectContent>
                </Select>
                <FormMessage />
                </FormItem>
            )}
            />

            <FormField
            control={form.control}
            name="dealer_id"
            render={({ field }) => (
                <FormItem>
                <FormLabel>Dealer</FormLabel>
                <Select onValueChange={field.onChange} defaultValue={field.value} disabled={isLoadingDealers}>
                    <FormControl>
                    <SelectTrigger>
                        <SelectValue placeholder="Select dealer" />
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
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <FormField
            control={form.control}
            name="mechanic_id"
            render={({ field }) => (
                <FormItem>
                <FormLabel>Mechanic</FormLabel>
                <Select onValueChange={field.onChange} defaultValue={field.value} disabled={isLoadingMechanics}>
                    <FormControl>
                    <SelectTrigger>
                        <SelectValue placeholder="Select mechanic" />
                    </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                    {mechanicsData?.data?.map((mechanic) => (
                        <SelectItem key={mechanic.id} value={mechanic.id}>
                        {mechanic.name}
                        </SelectItem>
                    ))}
                    </SelectContent>
                </Select>
                <FormMessage />
                </FormItem>
            )}
            />

            <FormField
            control={form.control}
            name="service_type"
            render={({ field }) => (
                <FormItem>
                <FormLabel>Service Type</FormLabel>
                <Select onValueChange={field.onChange} defaultValue={field.value}>
                    <FormControl>
                    <SelectTrigger>
                        <SelectValue placeholder="Select type" />
                    </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                        <SelectItem value="routine">Routine</SelectItem>
                        <SelectItem value="repair">Repair</SelectItem>
                        <SelectItem value="inspection">Inspection</SelectItem>
                        <SelectItem value="emergency">Emergency</SelectItem>
                        <SelectItem value="overhaul">Overhaul</SelectItem>
                    </SelectContent>
                </Select>
                <FormMessage />
                </FormItem>
            )}
            />
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <FormField
            control={form.control}
            name="service_date"
            render={({ field }) => (
                <FormItem>
                <FormLabel>Date</FormLabel>
                <FormControl>
                    <Input type="date" {...field} />
                </FormControl>
                <FormMessage />
                </FormItem>
            )}
            />

            <FormField
            control={form.control}
            name="odometer"
            render={({ field }) => (
                <FormItem>
                <FormLabel>Odometer (km)</FormLabel>
                <FormControl>
                    <Input type="number" {...field} />
                </FormControl>
                <FormMessage />
                </FormItem>
            )}
            />
        </div>

        <FormField
          control={form.control}
          name="cost"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Cost (IDR)</FormLabel>
              <FormControl>
                <Input type="number" {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="description"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Description</FormLabel>
              <FormControl>
                <Textarea placeholder="Describe the service details..." {...field} />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />

        <FormField
          control={form.control}
          name="notes"
          render={({ field }) => (
            <FormItem>
              <FormLabel>Notes (Optional)</FormLabel>
              <FormControl>
                <Textarea placeholder="Additional notes..." {...field} />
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
                {initialData ? "Update Record" : "Create Record"}
            </Button>
        </div>
      </form>
    </Form>
  );
}
