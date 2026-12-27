"use client";

import { useParams, useRouter } from "next/navigation";
import { FormEvent, useEffect, useState } from "react";
import { AppShell } from "@/components/AppShell";
import { useUnits } from "@/components/UnitsProvider";
import { api, Bike, CatalogItem } from "@/lib/api";

export default function LogMaintenancePage() {
  const params = useParams<{ bikeId: string }>();
  const router = useRouter();
  const { suffix, fromMiles, toMiles } = useUnits();
  const [catalog, setCatalog] = useState<CatalogItem[]>([]);
  const [componentId, setComponentId] = useState("");
  const [miles, setMiles] = useState("");
  const [originalMiles, setOriginalMiles] = useState<number | null>(null);
  const [date, setDate] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    Promise.all([
      api<{ items: CatalogItem[] }>("/api/recommended-maintenance"),
      api<{ bikes: Bike[] }>("/api/bikes"),
    ]).then(([cat, bikes]) => {
      setCatalog(cat.items || []);
      if (cat.items?.[0]) setComponentId(cat.items[0].id);
      const bike = (bikes.bikes || []).find((b) => b.id === params.bikeId);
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
      await api(`/api/bikes/${params.bikeId}/maintenance`, {
        method: "POST",
        body: JSON.stringify({
          component_id: componentId,
          miles: toMiles(Number(miles), originalMiles),
          performed_at: date || undefined,
        }),
      });
      router.push(`/bikes/${params.bikeId}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not log maintenance");
    }
  }

  return (
    <AppShell>
      <section className="hero">
        <h1>Log maintenance</h1>
        <p>Record the component, {suffix === "km" ? "kilometers" : "miles"}, and optional date.</p>
      </section>
      {loading ? <div className="card muted">Loading maintenance form…</div> : (
        <form className="card stack" onSubmit={onSubmit}>
          <label>
            Component
            <select value={componentId} onChange={(e) => setComponentId(e.target.value)}>
              {catalog.map((item) => (
                <option key={item.id} value={item.id}>{item.component}</option>
              ))}
            </select>
          </label>
          <label>{suffix === "km" ? "Kilometers" : "Miles"}<input value={miles} onChange={(e) => setMiles(e.target.value)} type="number" min="0" step="0.1" required /></label>
          <label>Date optional<input value={date} onChange={(e) => setDate(e.target.value)} type="date" /></label>
          {error ? <div className="error">{error}</div> : null}
          <button className="btn btn-primary" type="submit">Save maintenance</button>
        </form>
      )}
    </AppShell>
  );
}
