"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { AppShell } from "@/components/AppShell";
import { useUnits } from "@/components/UnitsProvider";
import { api, Bike, UpcomingItem } from "@/lib/api";

type BikeCard = Bike & { dueCount: number };

export default function BikesPage() {
  const { formatDistance } = useUnits();
  const [bikes, setBikes] = useState<BikeCard[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function load() {
      try {
        const data = await api<{ bikes: Bike[] }>("/api/bikes");
        const cards = await Promise.all(
          (data.bikes || []).map(async (bike) => {
            const upcoming = await api<{ items: UpcomingItem[] }>(`/api/bikes/${bike.id}/upcoming`);
            return { ...bike, dueCount: (upcoming.items || []).filter((i) => i.due).length };
          })
        );
        setBikes(cards);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Could not load bikes");
      } finally {
        setLoading(false);
      }
    }
    load();
  }, []);

  return (
    <AppShell>
      <section className="hero">
        <h1>Your bikes</h1>
        <p>Mileage, due work, and the next service at a glance.</p>
      </section>
      <div className="actions" style={{ marginBottom: 16 }}>
        <Link className="btn btn-primary" href="/bikes/new">Add bike</Link>
      </div>
      {error ? <p className="error">{error}</p> : null}
      {loading ? <div className="card muted">Loading bikes…</div> : null}
      {!loading && bikes.length === 0 && !error ? (
        <div className="card">
          <h3>No bikes yet</h3>
          <p className="muted">Add your first bike to start tracking maintenance.</p>
        </div>
      ) : null}
      {bikes.map((bike) => (
        <Link key={bike.id} href={`/bikes/${bike.id}`} className="card bike-card">
          <div className="row">
            <div>
              <h3>{bike.name}</h3>
              <div className="muted">{bike.brand}</div>
            </div>
            {bike.dueCount > 0 ? (
              <span className="badge badge-due">{bike.dueCount} due</span>
            ) : (
              <span className="badge badge-ok">On track</span>
            )}
          </div>
          <div className="miles">{formatDistance(bike.current_miles)}</div>
        </Link>
      ))}
    </AppShell>
  );
}
