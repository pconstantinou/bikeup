"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { FormEvent, useEffect, useState } from "react";
import { api, saveSession, Session, validateSession } from "@/lib/api";

export default function SignupPage() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    validateSession().then((valid) => {
      if (valid) router.replace("/bikes");
    });
  }, [router]);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setError("");
    try {
      const session = await api<Session>("/api/accounts", {
        method: "POST",
        body: JSON.stringify({ email, password }),
      });
      saveSession(session);
      router.push("/bikes");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Could not create account");
    }
  }

  return (
    <main className="page auth-wrap">
      <section className="hero">
        <h1>Create account</h1>
        <p>Start with the spreadsheet catalog already loaded.</p>
      </section>
      <form className="card stack" onSubmit={onSubmit}>
        <label>Email<input value={email} onChange={(e) => setEmail(e.target.value)} type="email" required /></label>
        <label>Password<input value={password} onChange={(e) => setPassword(e.target.value)} type="password" minLength={8} required /></label>
        {error ? <div className="error">{error}</div> : null}
        <button className="btn btn-primary btn-block" type="submit">Create account</button>
      </form>
      <p className="muted">Already riding with BikeUp? <Link href="/login">Log in</Link></p>
    </main>
  );
}
