"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { AppShell } from "@/components/AppShell";
import { useUnits } from "@/components/UnitsProvider";
import { api, Bike, UpcomingItem } from "@/lib/api";

function todayLocal() {
  const now = new Date();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${now.getFullYear()}-${month}-${day}`;
}

function prefersReducedMotion() {
  return typeof window !== "undefined" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

export default function BikeDetailPage() {
  const params = useParams<{ bikeId: string }>();
  const { formatDistance, formatNumber, suffix } = useUnits();
  const [bike, setBike] = useState<Bike | null>(null);
  const [items, setItems] = useState<UpcomingItem[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [pending, setPending] = useState<UpcomingItem | null>(null);
  const [logging, setLogging] = useState(false);
  const flipFrom = useRef<Map<string, DOMRect> | null>(null);

  function itemElements() {
    return [...document.querySelectorAll<HTMLButtonElement>("[data-component-id]")];
  }

  function capturePositions() {
    const positions = new Map<string, DOMRect>();
    itemElements().forEach((el) => {
      const id = el.dataset.componentId;
      if (id) positions.set(id, el.getBoundingClientRect());
    });
    flipFrom.current = positions;
  }

  async function load(showLoading = true) {
    if (showLoading) setLoading(true);
    try {
      const list = await api<{ bikes: Bike[] }>("/api/bikes");
      const found = (list.bikes || []).find((b) => b.id === params.bikeId) || null;
      const upcoming = await api<{ items: UpcomingItem[] }>(`/api/bikes/${params.bikeId}/upcoming`);
      setBike(found);
      setItems(upcoming.items || []);
    } catch (err) {
      flipFrom.current = null;
      setError(err instanceof Error ? err.message : "Could not load bike");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
  }, [params.bikeId]);

  useEffect(() => {
    if (!pending) return;
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape" && !logging) setPending(null);
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [pending, logging]);

  useLayoutEffect(() => {
    const from = flipFrom.current;
    if (!from) return;
    flipFrom.current = null;
    if (prefersReducedMotion()) return;

    const moving: HTMLButtonElement[] = [];
    itemElements().forEach((el) => {
      const id = el.dataset.componentId;
      const first = id ? from.get(id) : undefined;
      if (!first) return;
      const last = el.getBoundingClientRect();
      const dx = first.left - last.left;
      const dy = first.top - last.top;
      if (Math.abs(dx) < 1 && Math.abs(dy) < 1) return;
      el.classList.add("item-sliding");
      el.style.transition = "none";
      el.style.transform = `translate(${dx}px, ${dy}px)`;
      moving.push(el);
    });
    if (moving.length === 0) return;

    let frame = 0;
    frame = requestAnimationFrame(() => {
      frame = requestAnimationFrame(() => {
        moving.forEach((el) => {
          el.style.transition = "transform 480ms cubic-bezier(0.22, 1, 0.36, 1)";
          el.style.transform = "translate(0, 0)";
        });
      });
    });
    const timer = window.setTimeout(() => {
      moving.forEach((el) => {
        el.classList.remove("item-sliding");
        el.style.transition = "";
        el.style.transform = "";
      });
    }, 520);

    return () => {
      cancelAnimationFrame(frame);
      window.clearTimeout(timer);
    };
  }, [items]);

  async function confirmLog() {
    if (!bike || !pending || logging) return;
    setError("");
    setLogging(true);
    try {
      await api(`/api/bikes/${bike.id}/maintenance`, {
        method: "POST",
        body: JSON.stringify({
          component_id: pending.component_id,
          miles: bike.current_miles,
          performed_at: todayLocal(),
        }),
      });
      if (pending.due) capturePositions();
      setPending(null);
      await load(false);
    } catch (err) {
      flipFrom.current = null;
      setError(err instanceof Error ? err.message : "Could not log maintenance");
    } finally {
      setLogging(false);
    }
  }

  const due = items.filter((i) => i.due);
  const upcoming = items.filter((i) => !i.due);

  return (
    <AppShell>
      {error ? <p className="error">{error}</p> : null}
      {loading ? <div className="card muted">Loading bike…</div> : null}
      {!loading && bike ? (
        <>
          <section className="hero">
            <h1>{bike.name}</h1>
            <p>{bike.brand}</p>
            <div className="miles" style={{ marginTop: 12 }}>{formatDistance(bike.current_miles)}</div>
          </section>
          <div className="actions" style={{ marginBottom: 16 }}>
            <Link className="btn btn-primary" href={`/bikes/${bike.id}/maintenance/new`}>Log maintenance</Link>
            <Link className="btn btn-ghost" href={`/bikes/${bike.id}/mileage`}>Update odometer</Link>
            <Link className="btn btn-ghost" href={`/bikes/${bike.id}/edit`}>Edit bike</Link>
            <Link className="btn btn-ghost" href={`/bikes/${bike.id}/history`}>History</Link>
          </div>
          <div className="grid-2">
            <section>
              <h2>Service due</h2>
              {due.length === 0 ? <div className="card muted">Nothing overdue.</div> : null}
              {due.map((item) => (
                <button
                  className="card due-item item-action"
                  key={item.component_id}
                  data-component-id={item.component_id}
                  type="button"
                  disabled={logging}
                  onClick={() => setPending(item)}
                >
                  <div className="row">
                    <strong>{item.component}</strong>
                    <span className="badge badge-due">Due</span>
                  </div>
                  <div className="muted">Last {formatNumber(item.last_service_miles)} · Next {formatNumber(item.next_service_miles)}</div>
                  <div>Amount overdue: {formatDistance(item.amount_overdue)}</div>
                  <div className="muted">Tap to log at {formatDistance(bike.current_miles)} today.</div>
                </button>
              ))}
            </section>
            <section>
              <h2>Upcoming</h2>
              {upcoming.map((item) => (
                <button
                  className="card item-action"
                  key={item.component_id}
                  data-component-id={item.component_id}
                  type="button"
                  disabled={logging}
                  onClick={() => setPending(item)}
                >
                  <div className="row">
                    <strong>{item.component}</strong>
                    <span className="muted">{formatNumber(item.miles_remaining)} {suffix} left</span>
                  </div>
                  <div className="muted">Last {formatNumber(item.last_service_miles)} · Next {formatNumber(item.next_service_miles)}</div>
                  <div className="muted">Tap to log at {formatDistance(bike.current_miles)} today.</div>
                </button>
              ))}
            </section>
          </div>
        </>
      ) : null}
      {pending && bike ? (
        <div className="confirm-backdrop" onClick={() => { if (!logging) setPending(null); }}>
          <div
            className="card confirm-dialog"
            role="dialog"
            aria-modal="true"
            aria-labelledby="confirm-log-title"
            onClick={(e) => e.stopPropagation()}
          >
            <h2 id="confirm-log-title">Log maintenance?</h2>
            <p>
              Record <strong>{pending.component}</strong> at {formatDistance(bike.current_miles)} on {todayLocal()}.
            </p>
            <div className="actions">
              <button className="btn btn-primary" type="button" disabled={logging} onClick={confirmLog}>
                {logging ? "Logging…" : "Confirm"}
              </button>
              <button className="btn btn-ghost" type="button" disabled={logging} onClick={() => setPending(null)}>
                Cancel
              </button>
            </div>
          </div>
        </div>
      ) : null}
    </AppShell>
  );
}
