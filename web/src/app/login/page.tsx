"use client";

import { useState } from "react";
import type { FormEvent } from "react";
import { useRouter } from "next/navigation";

type LoginResponse = {
  data?: { token?: string; user?: { id: number; name: string; email: string; role: string } };
  error?: { message?: string };
};

export default function LoginPage() {
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setLoading(true);
    try {
      const response = await fetch("/api/v1/auth/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password }),
      });
      const body = (await response.json()) as LoginResponse;
      if (!response.ok || !body.data?.token || !body.data.user) {
        throw new Error(body.error?.message ?? "Could not sign in.");
      }
      if (body.data.user.role !== "ADMIN" && body.data.user.role !== "STUDENT") {
        throw new Error("The Teacher portal is not available yet.");
      }
      sessionStorage.setItem("school_token", body.data.token);
      sessionStorage.setItem("school_user", JSON.stringify(body.data.user));
      router.replace(body.data.user.role === "STUDENT" ? "/student/dashboard" : "/admin/dashboard");
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Could not sign in.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="login-screen">
      <section className="login-aside">
        <div className="brand"><span className="brand-mark">S</span><span>SchoolDesk</span></div>
        <div className="login-copy">
          <h1>A clearer view of your school.</h1>
          <p>Manage the essentials in one calm, simple workspace built for your school team.</p>
        </div>
        <div className="login-foot">School Management System · Student and Admin portal</div>
      </section>
      <section className="login-main">
        <div className="login-form-wrap">
          <span className="eyebrow">Welcome back</span>
          <h2>Sign in to your account</h2>
          <p className="login-intro">Sign in with your school account.</p>
          <form onSubmit={submit}>
            <label className="field"><span>Email address</span><input type="email" autoComplete="email" required value={email} onChange={(event) => setEmail(event.target.value)} placeholder="admin@school.edu" /></label>
            <label className="field"><span>Password</span><input type="password" autoComplete="current-password" required value={password} onChange={(event) => setPassword(event.target.value)} placeholder="Enter your password" /></label>
            {error && <div className="form-error" role="alert">{error}</div>}
            <button className="primary-button" type="submit" disabled={loading}>{loading ? "Signing in…" : "Sign in"}</button>
          </form>
          <p className="auth-switch">New student? <a href="/register">Create a student account</a></p>
        </div>
      </section>
    </main>
  );
}
