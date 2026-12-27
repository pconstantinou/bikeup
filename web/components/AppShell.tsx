"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { getUser } from "@/lib/api";

export function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const [email, setEmail] = useState<string>("");

  useEffect(() => {
    const user = getUser();
    if (!user) {
      router.replace("/login");
      return;
    }
    setEmail(user.email);
  }, [router]);

  return (
    <div className="app-shell">
      <header className="topbar">
        <Link href="/bikes" className="brand">
          <span className="brand-mark">B</span>
          BikeUp
        </Link>
        <nav className="top-links">
          <Link className={pathname.startsWith("/bikes") ? "active" : ""} href="/bikes">Bikes</Link>
          <Link className={pathname.startsWith("/catalog") ? "active" : ""} href="/catalog">Catalog</Link>
          <Link className={pathname.startsWith("/account") ? "active" : ""} href="/account">Account</Link>
        </nav>
      </header>
      <main className="page">{children}</main>
      <nav className="tabbar">
        <Link className={pathname.startsWith("/bikes") ? "active" : ""} href="/bikes">Bikes</Link>
        <Link className={pathname.startsWith("/catalog") ? "active" : ""} href="/catalog">Catalog</Link>
        <Link className={pathname.startsWith("/account") ? "active" : ""} href="/account">Account</Link>
      </nav>
      <span className="muted" style={{ display: "none" }}>{email}</span>
    </div>
  );
}
