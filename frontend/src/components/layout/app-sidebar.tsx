"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { cn } from "@/lib/utils";
import { Button } from "@/components/ui/button";
import { Sheet, SheetContent, SheetTrigger } from "@/components/ui/sheet";
import { Menu, LayoutDashboard, Car, Wrench, Users, Store, LogOut } from "lucide-react";
import { useState } from "react";

const routes = [
  {
    label: "Dashboard",
    icon: LayoutDashboard,
    href: "/",
    color: "text-sky-500",
  },
  {
    label: "Vehicles",
    icon: Car,
    href: "/vehicles",
    color: "text-violet-500",
  },
  {
    label: "Service Records",
    icon: Wrench,
    href: "/service-records",
    color: "text-pink-700",
  },
  {
    label: "Dealers",
    icon: Store,
    href: "/dealers",
    color: "text-orange-700",
  },
  {
    label: "Mechanics",
    icon: Users,
    href: "/mechanics",
    color: "text-emerald-500",
  },
];

export function AppSidebar() {
  const pathname = usePathname();
  const [open, setOpen] = useState(false);

  return (
    <>
      {/* Mobile Trigger */}
      <div className="md:hidden p-4 border-b flex items-center justify-between bg-white dark:bg-zinc-900">
        <div className="font-bold text-xl">Bengkel App</div>
        <Sheet open={open} onOpenChange={setOpen}>
          <SheetTrigger asChild>
            <Button variant="ghost" size="icon">
              <Menu />
            </Button>
          </SheetTrigger>
          <SheetContent side="left" className="p-0">
            <SidebarContent pathname={pathname} onNavigate={() => setOpen(false)} />
          </SheetContent>
        </Sheet>
      </div>

      {/* Desktop Sidebar */}
      <div className="hidden md:flex h-full w-72 flex-col fixed inset-y-0 z-50">
        <div className="h-full border-r bg-gray-900 text-white">
           <SidebarContent pathname={pathname} isDesktop />
        </div>
      </div>
    </>
  );
}

function SidebarContent({ pathname, onNavigate, isDesktop }: { pathname: string; onNavigate?: () => void; isDesktop?: boolean }) {
  return (
    <div className="space-y-4 py-4 flex flex-col h-full bg-gray-900 text-white">
      <div className="px-3 py-2 flex-1">
        <Link href="/" className="flex items-center pl-3 mb-14" onClick={onNavigate}>
          <div className="relative w-8 h-8 mr-4">
             {/* Logo placeholder */}
             <div className="bg-white rounded-md w-full h-full flex items-center justify-center text-black font-bold">B</div>
          </div>
          <h1 className="text-2xl font-bold">Bengkel PMS</h1>
        </Link>
        <div className="space-y-1">
          {routes.map((route) => (
            <Link
              key={route.href}
              href={route.href}
              onClick={onNavigate}
              className={cn(
                "text-sm group flex p-3 w-full justify-start font-medium cursor-pointer hover:text-white hover:bg-white/10 rounded-lg transition",
                pathname === route.href ? "text-white bg-white/10" : "text-zinc-400"
              )}
            >
              <div className="flex items-center flex-1">
                <route.icon className={cn("h-5 w-5 mr-3", route.color)} />
                {route.label}
              </div>
            </Link>
          ))}
        </div>
      </div>
      <div className="px-3 py-2">
           <div className="p-3 bg-white/5 rounded-lg mb-4">
               <p className="text-xs text-zinc-400 mb-2">Logged in as Admin</p>
               <div className="flex items-center text-sm font-medium">
                   <div className="w-2 h-2 rounded-full bg-green-500 mr-2"></div>
                   Online
               </div>
           </div>
      </div>
    </div>
  );
}
