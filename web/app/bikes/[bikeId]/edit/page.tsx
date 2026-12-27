"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { FormEvent, useEffect, useState } from "react";
import { AppShell } from "@/components/AppShell";
import { api, Bike } from "@/lib/api";

export default function EditBikePage() {
  const params = useParams<{ bikeId: string }>();
  const router = useRouter();
  const [name, setName] = useState("");
  const [brand, setBrand] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api<{ bikes: Bike[] }>("/api/bikes").then((data) => {
      const bike = (data.bikes || []).find((b) => b.id === params.bikeId);
      if (bike) {
        setName(bike.name);
        setBrand(bike.brand);
      } else {
        setError("Bike not found");
      }
    }).catch((err) => setError(err.message)).finally(() => setLoading(false));
  }, [params.bikeId]);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    try {
      await api(`/api/bikes/${params.bikeId}`, {
        method: "PATCH",
        body: JSON.stringify({ name, brand }),
      });
      router.push(`/bikes/${params.bikeId}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not update bike");
    }
  }

  return (
    <AppShell>
      <section className="hero">
        <h1>Edit bike</h1>
        <p>Update the name and brand / model for this bike.</p>
      </section>
      {loading ? <div className="card muted">Loading bike…</div> : (
        <form className="card stack" onSubmit={onSubmit}>
          <label>Name<input value={name} onChange={(e) => setName(e.target.value)} required /></label>
          <label>Brand / model<input value={brand} onChange={(e) => setBrand(e.target.value)} required /></label>
          {error ? <div className="error">{error}</div> : null}
          <div className="actions">
            <button className="btn btn-primary" type="submit">Save bike</button>
            <Link className="btn btn-ghost" href={`/bikes/${params.bikeId}`}>Cancel</Link>
          </div>
        </form>
      )}
    </AppShell>
  );
}
