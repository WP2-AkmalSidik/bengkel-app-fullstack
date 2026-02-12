import { z } from "zod";

export const mechanicSchema = z.object({
  name: z.string().min(2, "Name must be at least 2 characters"),
  specialization: z.string().min(2, "Specialization must be at least 2 characters").optional(), 
  contact_number: z.string().optional(),
  available: z.boolean().default(true).optional(),
  dealer_id: z.string().min(1, "Dealer is required"),
});

export type MechanicFormValues = z.infer<typeof mechanicSchema>;
