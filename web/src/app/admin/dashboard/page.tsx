"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { apiRequest } from "@/lib/api";

type Dashboard = {
  total_students: number;
  total_teachers: number;
  total_classes: number;
  total_subjects: number;
  pending_fee_count: number;
  pending_fee_amount: number;
  recent_notices: { id: number; title: string; created_at: string }[];
};

type DashboardResponse = { data: Dashboard };

const dateLabel = (value: string) => new Intl.DateTimeFormat("en", { dateStyle: "medium" }).format(new Date(value));
const moneyLabel = (value: number) => new Intl.NumberFormat("en-BD", { style: "currency", currency: "BDT", maximumFractionDigits: 2 }).format(value);

export default function AdminDashboardPage() {
  const router = useRouter();
  const token = useRef("");
  const [dashboard, setDashboard] = useState<Dashboard | null>(null);
  const [error, setError] = useState("");

  const loadDashboard = useCallback(async (accessToken: string) => {
    await Promise.resolve();
    try {
      const response = await apiRequest<DashboardResponse>("/api/v1/dashboard/admin", accessToken);
      setDashboard(response.data);
      setError("");
    } catch (requestError) {
      const message = requestError instanceof Error ? requestError.message : "Could not load dashboard.";
      if (message.includes("token") || message.includes("authentication")) {
        sessionStorage.removeItem("school_token");
        sessionStorage.removeItem("school_user");
        router.replace("/login");
        return;
      }
      setError(message);
    }
  }, [router]);

  useEffect(() => {
    const savedToken = sessionStorage.getItem("school_token");
    if (!savedToken || !sessionStorage.getItem("school_user")) {
      router.replace("/login");
      return;
    }
    token.current = savedToken;
    let active = true;
    queueMicrotask(() => { if (active) void loadDashboard(savedToken); });
    return () => { active = false; };
  }, [loadDashboard, router]);

  function signOut() {
    sessionStorage.removeItem("school_token");
    sessionStorage.removeItem("school_user");
    router.replace("/login");
  }

  if (!dashboard) {
    return <main className="loading">{error ? <div className="form-error">{error} <button className="logout-button" onClick={() => token.current && void loadDashboard(token.current)}>Retry</button></div> : "Loading your dashboard…"}</main>;
  }

  const cards = [
    { label: "Total students", value: dashboard.total_students.toLocaleString(), foot: "Registered student profiles" },
    { label: "Total teachers", value: dashboard.total_teachers.toLocaleString(), foot: "Teaching staff profiles" },
    { label: "Classes", value: dashboard.total_classes.toLocaleString(), foot: "Active class groups" },
    { label: "Subjects", value: dashboard.total_subjects.toLocaleString(), foot: "Subjects in the system" },
  ];

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand"><span className="brand-mark">S</span><span>SchoolDesk</span></div>
        <div className="nav-label">Workspace</div>
        <nav><Link className="nav-item active" href="/admin/dashboard"><span className="nav-icon">▦</span>Overview</Link><Link className="nav-item" href="/admin/students"><span className="nav-icon">♙</span>Students</Link><Link className="nav-item" href="/admin/teachers"><span className="nav-icon">♧</span>Teachers</Link><Link className="nav-item" href="/admin/classes"><span className="nav-icon">▤</span>Classes</Link><Link className="nav-item" href="/admin/subjects"><span className="nav-icon">▧</span>Subjects</Link><Link className="nav-item" href="/admin/exams"><span className="nav-icon">E</span>Exams</Link><Link className="nav-item" href="/admin/results"><span className="nav-icon">R</span>Results</Link><Link className="nav-item" href="/admin/fees"><span className="nav-icon">$</span>Fees</Link><Link className="nav-item" href="/admin/notices"><span className="nav-icon">!</span>Notices</Link></nav>
        <div className="sidebar-bottom">School Management System<br />Admin workspace</div>
      </aside>
      <main className="main-panel">
        <header className="topbar">
          <span className="topbar-title">Admin / Overview</span>
          <div className="user-chip"><span className="avatar">A</span><span>Administrator</span><button className="logout-button" onClick={signOut}>Sign out</button></div>
        </header>
        <section className="content">
          <span className="eyebrow">School overview</span>
          <h1 className="page-title">School overview</h1>
          <p className="page-subtitle">Here’s a snapshot of what’s happening across your school.</p>
          {error && <div className="form-error" role="alert">{error}</div>}
          <div className="stats-grid">
            {cards.map((card) => <article className="stat-card" key={card.label}><div className="stat-label">{card.label}</div><div className="stat-value">{card.value}</div><div className="stat-foot">{card.foot}</div></article>)}
          </div>
          <div className="dashboard-lower">
            <section className="panel">
              <div className="panel-heading"><h2 className="panel-title">Pending fees</h2><span className="panel-note">Unpaid balances</span></div>
              <div className="fee-total">{moneyLabel(dashboard.pending_fee_amount)}</div>
              <div className="fee-caption">Across {dashboard.pending_fee_count.toLocaleString()} unpaid fee records</div>
            </section>
            <section className="panel">
              <div className="panel-heading"><h2 className="panel-title">Recent notices</h2><span className="panel-note">Latest updates</span></div>
              {dashboard.recent_notices.length === 0 ? <div className="empty-state">No notices have been published yet.</div> : dashboard.recent_notices.map((notice) => <article className="notice-row" key={notice.id}><span className="notice-dot" /><div><div className="notice-title">{notice.title}</div><div className="notice-date">{dateLabel(notice.created_at)}</div></div></article>)}
            </section>
          </div>
        </section>
      </main>
    </div>
  );
}
