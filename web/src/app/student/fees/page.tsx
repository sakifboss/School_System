"use client";

import { useEffect, useState } from "react";
import { storedToken, storedUserRaw, clearAuth } from "@/lib/auth";
import { useRouter } from "next/navigation";
import { StudentShell } from "@/components/student-shell";
import { apiRequest } from "@/lib/api";

type Fee = { id: number; amount: number; status: "PAID" | "UNPAID"; payment_date: string; due_date: string; payment_method: string; description: string; created_at: string };
type StoredUser = { name: string; role: string };
const taka = new Intl.NumberFormat("en-BD", { style: "currency", currency: "BDT", maximumFractionDigits: 2 });

export default function StudentFeesPage() {
  const router = useRouter();
  const [token, setToken] = useState("");
  const [studentName, setStudentName] = useState("");
  const [fees, setFees] = useState<Fee[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    const savedToken = storedToken();
    const savedUser = storedUserRaw();
    if (!savedToken || !savedUser) { router.replace("/login"); return; }
    try {
      const user = JSON.parse(savedUser) as StoredUser;
      if (user.role !== "STUDENT") { router.replace("/login"); return; }
      queueMicrotask(() => setStudentName(user.name));
    } catch { router.replace("/login"); return; }
    queueMicrotask(() => setToken(savedToken));
  }, [router]);

  useEffect(() => {
    if (!token) return;
    let active = true;
    void apiRequest<{ data: { fees: Fee[] } }>("/api/v1/student/fees?page=1&limit=100", token)
      .then((response) => { if (active) setFees(response.data.fees); })
      .catch((requestError: unknown) => {
        const message = requestError instanceof Error ? requestError.message : "Could not load your fees.";
        if (message.includes("token") || message.includes("authentication")) {
          clearAuth(); router.replace("/login");
        } else if (active) setError(message);
      })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [router, token]);

  function signOut() { clearAuth(); router.replace("/login"); }

  const unpaidTotal = fees.filter((fee) => fee.status === "UNPAID").reduce((sum, fee) => sum + fee.amount, 0);
  const paidTotal = fees.filter((fee) => fee.status === "PAID").reduce((sum, fee) => sum + fee.amount, 0);

  if (!token || loading) return <main className="loading">Loading fees...</main>;
  return <StudentShell active="fees" studentName={studentName} onSignOut={signOut}><section className="content"><span className="eyebrow">My school record</span><h1 className="page-title">Fees</h1><p className="page-subtitle">View your fee records and payment status.</p>
    {error && <div className="form-error" role="alert">{error}</div>}
    <div className="stats-grid"><article className="stat-card"><span className="stat-label">Unpaid balance</span><strong className="stat-value">{taka.format(unpaidTotal)}</strong><span className="stat-caption">Please contact the school office to pay.</span></article><article className="stat-card"><span className="stat-label">Paid</span><strong className="stat-value">{taka.format(paidTotal)}</strong><span className="stat-caption">Total recorded payments</span></article></div>
    <section className="panel student-record-panel"><div className="panel-heading"><h2 className="panel-title">Fee records</h2><span className="panel-note">{fees.length} records</span></div>{fees.length === 0 ? <div className="empty-state">No fee records have been added yet.</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Description</th><th>Amount</th><th>Status</th><th>Due date</th><th>Payment date</th><th>Method</th></tr></thead><tbody>{fees.map((fee) => <tr key={fee.id}><td>{fee.description}</td><td>{taka.format(fee.amount)}</td><td><span className={`attendance-status ${fee.status === "PAID" ? "present" : "absent"}`}>{fee.status}</span></td><td>{fee.due_date || "—"}</td><td>{fee.payment_date || "—"}</td><td>{fee.payment_method || "—"}</td></tr>)}</tbody></table></div>}</section>
  </section></StudentShell>;
}
