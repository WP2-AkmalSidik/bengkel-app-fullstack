import { z } from "zod";

export const vehicleSchema = z.object({
  dealer_id: z.string().uuid({ message: "Dealer is required" }),
  plate_number: z.string().min(2, "Plate number must be at least 2 characters").max(20, "Plate number must be at most 20 characters"),
  brand: z.string().min(1, "Brand is required").max(100),
  model: z.string().min(1, "Model is required").max(100),
  year: z.coerce.number().int().min(1900, "Year must be valid").max(new Date().getFullYear() + 1, "Year cannot be in the far future"),
  color: z.string().max(50).optional(),
  vin: z.string().max(50).optional(),
});

export type VehicleFormValues = z.infer<typeof vehicleSchema>;
