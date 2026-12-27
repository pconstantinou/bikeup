"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { AppShell } from "@/components/AppShell";
import { useUnits } from "@/components/UnitsProvider";
import { api, clearSession, getUser, User } from "@/lib/api";
import { DistanceUnit } from "@/lib/units";

function formatCreatedAt(value?: string) {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return date.toLocaleDateString(undefined, { year: "numeric", month: "long", day: "numeric" });
}

function AccountSettings() {
  const router = useRouter();
  const { unit, setUnit, name } = useUnits();
  const [account, setAccount] = useState<User | null>(getUser());
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [confirmSignOut, setConfirmSignOut] = useState(false);

  useEffect(() => {
    api<User>("/api/account")
      .then((user) => setAccount(user))
      .catch((err) => setError(err instanceof Error ? err.message : "Could not load account"))
      .finally(() => setLoading(false));
  }, []);

  function choose(next: DistanceUnit) {
    setUnit(next);
  }

  function signOut() {
    clearSession();
    router.replace("/login");
  }

  return (
    <>
      <section className="hero">
        <h1>Account</h1>
        <p>{account?.email || "Your BikeUp profile and preferences."}</p>
      </section>
      {error ? <div className="error">{error}</div> : null}
      <section className="card stack">
        <h2>Profile</h2>
        {loading && !account?.email ? <p className="muted">Loading account…</p> : (
          <dl className="profile-fields">
            <div>
              <dt>Email</dt>
              <dd>{account?.email || "—"}</dd>
            </div>
            <div>
              <dt>Account created</dt>
              <dd>{formatCreatedAt(account?.created_at)}</dd>
            </div>
          </dl>
        )}
      </section>
      <section className="card stack">
        <h2>Distance units</h2>
        <p className="muted">
          Choose how BikeUp shows distance. The service always stores and calculates in miles.
        </p>
        <p className="muted">Current preference: {name}.</p>
        <div className="unit-toggle" role="group" aria-label="Distance units">
          <button
            className={`btn ${unit === "mi" ? "btn-primary" : "btn-ghost"}`}
            type="button"
            aria-pressed={unit === "mi"}
            onClick={() => choose("mi")}
          >
            Miles
          </button>
          <button
            className={`btn ${unit === "km" ? "btn-primary" : "btn-ghost"}`}
            type="button"
            aria-pressed={unit === "km"}
            onClick={() => choose("km")}
          >
            Kilometers
          </button>
        </div>
      </section>
      <button className="btn btn-ghost" type="button" onClick={() => setConfirmSignOut(true)}>
        Sign out
      </button>
      {confirmSignOut ? (
        <div className="confirm-backdrop" onClick={() => setConfirmSignOut(false)}>
          <div
            className="card confirm-dialog"
            role="dialog"
            aria-modal="true"
            aria-labelledby="confirm-sign-out-title"
            onClick={(e) => e.stopPropagation()}
          >
            <h2 id="confirm-sign-out-title">Sign out?</h2>
            <p>You will need to log in again to use BikeUp.</p>
            <div className="actions">
              <button className="btn btn-primary" type="button" onClick={signOut}>
                Confirm
              </button>
              <button className="btn btn-ghost" type="button" onClick={() => setConfirmSignOut(false)}>
                Cancel
              </button>
            </div>
          </div>
        </div>
      ) : null}
    </>
  );
}

export default function AccountPage() {
  return (
    <AppShell>
      <AccountSettings />
    </AppShell>
  );
}
