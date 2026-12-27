"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { FormEvent, useEffect, useState } from "react";
import { AppShell } from "@/components/AppShell";
import { useUnits } from "@/components/UnitsProvider";
import { api, Bike } from "@/lib/api";

export default function MileagePage() {
  const params = useParams<{ bikeId: string }>();
  const router = useRouter();
  const { name, suffix, fromMiles, toMiles } = useUnits();
  const [miles, setMiles] = useState("");
  const [originalMiles, setOriginalMiles] = useState<number | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api<{ bikes: Bike[] }>("/api/bikes").then((data) => {
      const bike = (data.bikes || []).find((b) => b.id === params.bikeId);
      if (bike) setOriginalMiles(bike.current_miles);
      else setError("Bike not found");
    }).catch((err) => setError(err.message)).finally(() => setLoading(false));
  }, [params.bikeId]);

  useEffect(() => {
    if (originalMiles !== null) setMiles(String(fromMiles(originalMiles)));
  }, [originalMiles, fromMiles]);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    try {
      await api(`/api/bikes/${params.bikeId}/mileage`, {
        method: "PATCH",
        body: JSON.stringify({ miles: toMiles(Number(miles), originalMiles) }),
      });
      router.push(`/bikes/${params.bikeId}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not update odometer");
    }
  }

  return (
    <AppShell>
      <section className="hero">
        <h1>Update odometer</h1>
        <p>Set the current {name} for this bike.</p>
      </section>
      {loading ? <div className="card muted">Loading odometer…</div> : (
        <form className="card stack" onSubmit={onSubmit}>
          <label>{suffix === "km" ? "Kilometers" : "Miles"}<input value={miles} onChange={(e) => setMiles(e.target.value)} type="number" min="0" step="0.1" required /></label>
          {error ? <div className="error">{error}</div> : null}
          <div className="actions">
            <button className="btn btn-primary" type="submit">Save odometer</button>
            <Link className="btn btn-ghost" href={`/bikes/${params.bikeId}`}>Cancel</Link>
          </div>
        </form>
      )}
    </AppShell>
  );
}
