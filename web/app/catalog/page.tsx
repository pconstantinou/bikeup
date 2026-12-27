"use client";

import { FormEvent, useEffect, useState } from "react";
import { AppShell } from "@/components/AppShell";
import { useUnits } from "@/components/UnitsProvider";
import { api, CatalogItem } from "@/lib/api";

export default function CatalogPage() {
  const { formatDistance, fromMiles, toMiles, suffix } = useUnits();
  const [items, setItems] = useState<CatalogItem[]>([]);
  const [component, setComponent] = useState("");
  const [frequency, setFrequency] = useState("");
  const [editing, setEditing] = useState<CatalogItem | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);

  async function load() {
    const data = await api<{ items: CatalogItem[] }>("/api/recommended-maintenance");
    setItems(data.items || []);
  }

  useEffect(() => {
    load()
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  function startEdit(item: CatalogItem) {
    setEditing(item);
    setComponent(item.component);
    setFrequency(String(fromMiles(item.miles_frequency)));
    setError("");
  }

  useEffect(() => {
    if (editing) setFrequency(String(fromMiles(editing.miles_frequency)));
  }, [editing, fromMiles]);

  function cancelEdit() {
    setEditing(null);
    setComponent("");
    setFrequency("");
    setError("");
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    setSaving(true);
    try {
      await api("/api/recommended-maintenance", {
        method: "PUT",
        body: JSON.stringify({
          component: editing ? editing.component : component,
          miles_frequency: toMiles(Number(frequency), editing?.miles_frequency),
        }),
      });
      cancelEdit();
      await load();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not save interval");
    } finally {
      setSaving(false);
    }
  }

  return (
    <AppShell>
      <section className="hero">
        <h1>Recommended maintenance</h1>
        <p>One catalog for every bike you own. Tap a component to edit its interval.</p>
      </section>
      <form className="card stack" onSubmit={onSubmit}>
        <h2>{editing ? `Edit ${editing.component}` : "Add interval"}</h2>
        <label>
          Component
          <input
            value={component}
            onChange={(e) => setComponent(e.target.value)}
            required
            readOnly={Boolean(editing)}
          />
        </label>
        <label>
          {suffix === "km" ? "Kilometer frequency" : "Miles frequency"}
          <input
            value={frequency}
            onChange={(e) => setFrequency(e.target.value)}
            type="number"
            min={suffix === "km" ? "0.2" : "0.1"}
            step="0.1"
            required
          />
        </label>
        {error ? <div className="error">{error}</div> : null}
        <div className="actions">
          <button className="btn btn-primary" type="submit" disabled={saving}>
            {saving ? "Saving…" : editing ? "Save interval" : "Add interval"}
          </button>
          {editing ? (
            <button className="btn btn-ghost" type="button" disabled={saving} onClick={cancelEdit}>
              Cancel
            </button>
          ) : null}
        </div>
      </form>
      {loading ? <div className="card muted">Loading catalog…</div> : null}
      {items.map((item) => (
        <button
          className="card row item-action"
          key={item.id}
          type="button"
          disabled={saving}
          onClick={() => startEdit(item)}
        >
          <strong>{item.component}</strong>
          <span>{formatDistance(item.miles_frequency)}</span>
        </button>
      ))}
    </AppShell>
  );
}
