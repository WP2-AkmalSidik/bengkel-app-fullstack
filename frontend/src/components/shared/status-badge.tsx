import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";

type StatusType =
  | "healthy" | "needs_service" | "in_service" | "critical" // Vehicle
  | "pending" | "in_progress" | "completed" | "cancelled" // Service
  | "routine" | "repair" | "inspection" | "emergency" | "overhaul"; // Service Type

interface StatusBadgeProps {
  status: string;
  label?: string;
  className?: string;
}

const statusMap: Record<string, { label: string; color: string }> = {
  // Vehicle
  healthy: { label: "Healthy", color: "bg-green-500/15 text-green-700 hover:bg-green-500/25 border-green-200" },
  needs_service: { label: "Needs Service", color: "bg-amber-500/15 text-amber-700 hover:bg-amber-500/25 border-amber-200" },
  in_service: { label: "In Service", color: "bg-blue-500/15 text-blue-700 hover:bg-blue-500/25 border-blue-200" },
  critical: { label: "Critical", color: "bg-red-500/15 text-red-700 hover:bg-red-500/25 border-red-200" },

  // Mechanic Status
  active: { label: "Active", color: "bg-green-500/15 text-green-700 hover:bg-green-500/25 border-green-200" },
  inactive: { label: "Inactive", color: "bg-gray-500/15 text-gray-700 hover:bg-gray-500/25 border-gray-200" },

  // Service Record Status
  pending: { label: "Pending", color: "bg-slate-500/15 text-slate-700 hover:bg-slate-500/25 border-slate-200" },
  in_progress: { label: "In Progress", color: "bg-blue-500/15 text-blue-700 hover:bg-blue-500/25 border-blue-200" },
  completed: { label: "Completed", color: "bg-green-500/15 text-green-700 hover:bg-green-500/25 border-green-200" },
  cancelled: { label: "Cancelled", color: "bg-red-500/15 text-red-700 hover:bg-red-500/25 border-red-200" },

  // Service Type
  routine: { label: "Routine", color: "bg-sky-500/15 text-sky-700 hover:bg-sky-500/25 border-sky-200" },
  repair: { label: "Repair", color: "bg-orange-500/15 text-orange-700 hover:bg-orange-500/25 border-orange-200" },
  inspection: { label: "Inspection", color: "bg-indigo-500/15 text-indigo-700 hover:bg-indigo-500/25 border-indigo-200" },
  emergency: { label: "Emergency", color: "bg-rose-500/15 text-rose-700 hover:bg-rose-500/25 border-rose-200" },
  overhaul: { label: "Overhaul", color: "bg-purple-500/15 text-purple-700 hover:bg-purple-500/25 border-purple-200" },
};

export function StatusBadge({ status, label, className }: StatusBadgeProps) {
  const config = statusMap[status] || { label: status, color: "bg-gray-100 text-gray-800" };

  return (
    <Badge variant="outline" className={cn("capitalize font-normal", config.color, className)}>
      {label || config.label}
    </Badge>
  );
}
