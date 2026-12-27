"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { FormEvent, useEffect, useState } from "react";
import { api, saveSession, Session, validateSession } from "@/lib/api";

export default function LoginPage() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [googleEmail, setGoogleEmail] = useState("");
  const [error, setError] = useState("");
  const googleClientId = process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID;

  useEffect(() => {
    validateSession().then((valid) => {
      if (valid) router.replace("/bikes");
    });
  }, [router]);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    try {
      const session = await api<Session>("/api/login", {
        method: "POST",
        body: JSON.stringify({ email, password }),
      });
      saveSession(session);
      router.push("/bikes");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Login failed");
    }
  }

  async function onGoogle(e: FormEvent) {
    e.preventDefault();
    setError("");
    try {
      const idToken = googleClientId ? googleEmail : `dev:${googleEmail}`;
      const session = await api<Session>("/api/login/google", {
        method: "POST",
        body: JSON.stringify({ idToken }),
      });
      saveSession(session);
      router.push("/bikes");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Google login failed");
    }
  }

  return (
    <main className="page auth-wrap">
      <section className="hero">
        <h1>Log in</h1>
        <p>Use your BikeUp account or Google.</p>
      </section>
      <form className="card stack" onSubmit={onSubmit}>
        <label>Email<input value={email} onChange={(e) => setEmail(e.target.value)} type="email" required /></label>
        <label>Password<input value={password} onChange={(e) => setPassword(e.target.value)} type="password" required /></label>
        {error ? <div className="error">{error}</div> : null}
        <button className="btn btn-primary btn-block" type="submit">Log in</button>
      </form>
      <form className="card stack" onSubmit={onGoogle}>
        <h3>Login with Google</h3>
        <p className="muted">
          {googleClientId
            ? "Paste a Google ID token for this client, or use the configured Google button flow."
            : "Local demo mode accepts a Google email and issues a BikeUp session."}
        </p>
        <label>
          {googleClientId ? "Google ID token" : "Google email"}
          <input value={googleEmail} onChange={(e) => setGoogleEmail(e.target.value)} required />
        </label>
        <button className="btn btn-ghost btn-block" type="submit">Login with Google</button>
      </form>
      <p className="muted">Need an account? <Link href="/signup">Create one</Link></p>
    </main>
  );
}
