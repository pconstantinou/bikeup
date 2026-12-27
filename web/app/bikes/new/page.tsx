"use client";

import { useRouter } from "next/navigation";
import { FormEvent, useState } from "react";
import { AppShell } from "@/components/AppShell";
import { useUnits } from "@/components/UnitsProvider";
import { api, Bike } from "@/lib/api";

export default function NewBikePage() {
  const router = useRouter();
  const { name, suffix, toMiles } = useUnits();
  const [bikeName, setBikeName] = useState("");
  const [brand, setBrand] = useState("");
  const [miles, setMiles] = useState("0");
  const [error, setError] = useState("");

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    try {
      const bike = await api<Bike>("/api/bikes", {
        method: "POST",
        body: JSON.stringify({ name: bikeName, brand, current_miles: toMiles(Number(miles)) }),
      });
      router.push(`/bikes/${bike.id}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not create bike");
    }
  }

  return (
    <AppShell>
      <section className="hero">
        <h1>Add bike</h1>
        <p>Name, brand / model, and current {name}.</p>
      </section>
      <form className="card stack" onSubmit={onSubmit}>
        <label>Name<input value={bikeName} onChange={(e) => setBikeName(e.target.value)} required /></label>
        <label>Brand / model<input value={brand} onChange={(e) => setBrand(e.target.value)} required /></label>
        <label>Current {suffix === "km" ? "kilometers" : "miles"}<input value={miles} onChange={(e) => setMiles(e.target.value)} type="number" min="0" step="0.1" required /></label>
        {error ? <div className="error">{error}</div> : null}
        <button className="btn btn-primary" type="submit">Create bike</button>
      </form>
    </AppShell>
  );
}
