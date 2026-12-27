"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { AppShell } from "@/components/AppShell";
import { useUnits } from "@/components/UnitsProvider";
import { api, MaintenanceEvent } from "@/lib/api";

export default function HistoryPage() {
  const params = useParams<{ bikeId: string }>();
  const { formatNumber, suffix } = useUnits();
  const [events, setEvents] = useState<MaintenanceEvent[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api<{ events: MaintenanceEvent[] }>(`/api/bikes/${params.bikeId}/maintenance`)
      .then((data) => setEvents(data.events || []))
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, [params.bikeId]);

  return (
    <AppShell>
      <section className="hero">
        <h1>Maintenance history</h1>
        <p>Every recorded service for this bike.</p>
      </section>
      <div className="actions" style={{ marginBottom: 16 }}>
        <Link className="btn btn-ghost" href={`/bikes/${params.bikeId}`}>Back to bike</Link>
      </div>
      {error ? <p className="error">{error}</p> : null}
      {loading ? <div className="card muted">Loading history…</div> : (
        <div className="card">
          <table className="table">
            <thead>
              <tr>
                <th>Component</th>
                <th>{suffix === "km" ? "Kilometers" : "Miles"}</th>
                <th>Next</th>
                <th>Date</th>
              </tr>
            </thead>
            <tbody>
              {events.map((event) => (
                <tr key={event.id}>
                  <td>{event.component}</td>
                  <td>{formatNumber(event.miles)}</td>
                  <td>{formatNumber(event.next_service_miles)}</td>
                  <td>{event.performed_at || "—"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </AppShell>
  );
}
