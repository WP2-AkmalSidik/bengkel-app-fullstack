import { z } from "zod";

export const serviceRecordSchema = z.object({
  vehicle_id: z.string().uuid({ message: "Vehicle is required" }),
  mechanic_id: z.string().uuid({ message: "Mechanic is required" }),
  dealer_id: z.string().uuid({ message: "Dealer is required" }),
  odometer: z.coerce.number().int().min(0, "Odometer must be positive"),
  service_type: z.enum(["routine", "repair", "inspection", "emergency", "overhaul"], { 
      message: "Service type is required" 
  }),
  description: z.string().max(1000).optional(),
  cost: z.coerce.number().min(0, "Cost must be positive"),
  service_date: z.string().refine((val) => !isNaN(Date.parse(val)), {
      message: "Invalid date format",
  }),
  notes: z.string().max(1000).optional(),
});

export type ServiceRecordFormValues = z.infer<typeof serviceRecordSchema>;
