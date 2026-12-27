"use client";

import { UnitsProvider } from "@/components/UnitsProvider";

export function Providers({ children }: { children: React.ReactNode }) {
  return <UnitsProvider>{children}</UnitsProvider>;
}
