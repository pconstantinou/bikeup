"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { validateSession } from "@/lib/api";

export default function HomePage() {
  const router = useRouter();
  const [ready, setReady] = useState(false);

  useEffect(() => {
    let cancelled = false;
    validateSession().then((valid) => {
      if (cancelled) return;
      if (valid) {
        router.replace("/bikes");
        return;
      }
      setReady(true);
    });
    return () => {
      cancelled = true;
    };
  }, [router]);

  if (!ready) {
    return (
      <main className="page">
        <p className="muted">Loading…</p>
      </main>
    );
  }

  return (
    <main className="page">
      <section className="hero">
        <div className="brand" style={{ marginBottom: 16 }}>
          <span className="brand-mark">B</span>
          BikeUp
        </div>
        <h1>Know what your bike needs next.</h1>
        <p>Track distance, log component service, and see overdue work before the next ride.</p>
      </section>
      <div className="stack">
        <Link className="btn btn-primary btn-block" href="/signup">Create account</Link>
        <Link className="btn btn-ghost btn-block" href="/login">Log in</Link>
      </div>
    </main>
  );
}
