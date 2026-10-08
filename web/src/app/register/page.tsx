"use client";

import { useState } from "react";
import type { FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";

type RegisterResponse = {
  data?: { token?: string; user?: { id: number; name: string; email: string; role: string } };
  error?: { message?: string };
};

export default function RegisterPage() {
  const router = useRouter();
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setLoading(true);
    try {
      const response = await fetch("/api/v1/auth/register", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name, email, password }),
      });
      const body = (await response.json()) as RegisterResponse;
      if (!response.ok || !body.data?.token || !body.data.user) {
        throw new Error(body.error?.message ?? "Could not create account.");
      }
      sessionStorage.setItem("school_token", body.data.token);
      sessionStorage.setItem("school_user", JSON.stringify(body.data.user));
      router.replace(body.data.user.role === "ADMIN" ? "/admin/dashboard" : "/student/dashboard");
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Could not create account.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="login-screen">
      <section className="login-aside">
        <div className="brand"><span className="brand-mark">S</span><span>SchoolDesk</span></div>
        <div className="login-copy"><h1>Your school updates, in one place.</h1><p>Create your school login, then ask the school Admin to link it to your student or teacher record.</p></div>
        <div className="login-foot">School Management System · School portal</div>
      </section>
      <section className="login-main">
        <div className="login-form-wrap">
          <span className="eyebrow">School account</span>
          <h2>Create your school login</h2>
          <p className="login-intro">Use the email address on your school record. An Admin links your login to your student or teacher profile.</p>
          <form onSubmit={submit}>
            <label className="field"><span>Full name</span><input required maxLength={150} autoComplete="name" value={name} onChange={(event) => setName(event.target.value)} placeholder="Your full name" /></label>
            <label className="field"><span>Email address</span><input required type="email" maxLength={255} autoComplete="email" value={email} onChange={(event) => setEmail(event.target.value)} placeholder="you@example.com" /></label>
            <label className="field"><span>Password</span><input required type="password" minLength={8} maxLength={72} autoComplete="new-password" value={password} onChange={(event) => setPassword(event.target.value)} placeholder="At least 8 characters" /></label>
            {error && <div className="form-error" role="alert">{error}</div>}
            <button className="primary-button" type="submit" disabled={loading}>{loading ? "Creating account…" : "Create account"}</button>
          </form>
          <p className="auth-switch">Already have an account? <Link href="/login">Sign in</Link></p>
        </div>
      </section>
    </main>
  );
}
