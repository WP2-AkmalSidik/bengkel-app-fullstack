import { z } from "zod";

export const dealerSchema = z.object({
  name: z.string().min(2, "Name must be at least 2 characters"),
  location: z.string().min(3, "Location must be at least 3 characters"),
  contact_number: z.string().min(8, "Contact number must be valid"), // Basic Validation
  // Add other fields if DTO has them, but currently DTO is Name, Location, ContactNumber
});

export type DealerFormValues = z.infer<typeof dealerSchema>;
