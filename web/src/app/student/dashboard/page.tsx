"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { apiRequest } from "@/lib/api";

type Dashboard = {
  profile: { student_id: string; name: string; email: string; phone: string; gender: string; address: string; class_id: number };
  attendance_count: number;
  present_count: number;
  attendance_percentage: number;
  recent_results: { exam_name: string; subject: string; marks: number; grade: string; created_at: string }[];
  recent_notices: { id: number; title: string; created_at: string }[];
};
type DashboardResponse = { data: Dashboard };
type User = { name: string; role: string };

const dateLabel = (value: string) => new Intl.DateTimeFormat("en", { dateStyle: "medium" }).format(new Date(value));

export default function StudentDashboardPage() {
  const router = useRouter();
  const token = useRef("");
  const [user, setUser] = useState<User | null>(null);
  const [dashboard, setDashboard] = useState<Dashboard | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const loadDashboard = useCallback(async (accessToken: string) => {
    await Promise.resolve();
    try {
      const response = await apiRequest<DashboardResponse>("/api/v1/dashboard/student", accessToken);
      setDashboard(response.data);
      setError("");
    } catch (requestError) {
      const message = requestError instanceof Error ? requestError.message : "Could not load your dashboard.";
      if (message.includes("token") || message.includes("authentication")) {
        sessionStorage.removeItem("school_token");
        sessionStorage.removeItem("school_user");
        router.replace("/login");
        return;
      }
      setError(message);
    } finally {
      setLoading(false);
    }
  }, [router]);

  useEffect(() => {
    const savedToken = sessionStorage.getItem("school_token");
    const savedUser = sessionStorage.getItem("school_user");
    if (!savedToken || !savedUser) { router.replace("/login"); return; }
    try {
      const parsedUser = JSON.parse(savedUser) as User;
      if (parsedUser.role !== "STUDENT") { router.replace("/login"); return; }
      queueMicrotask(() => setUser(parsedUser));
    } catch {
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

  if (loading) return <main className="loading">Loading your student dashboard…</main>;
  if (error && !dashboard) {
    return (
      <main className="link-pending-screen">
        <section className="panel link-pending-card">
          <span className="brand-mark">S</span>
          <span className="eyebrow">Student account</span>
          <h1 className="page-title">Your profile needs to be linked</h1>
          <p className="page-subtitle">{error}</p>
          <p className="pending-help">Ask the school Admin to open Students, find your school record, and link your account. Make sure the email on your login matches your school record.</p>
          <button className="logout-button" onClick={() => token.current && void loadDashboard(token.current)}>Check again</button>
          <button className="text-button" onClick={signOut}>Sign out</button>
        </section>
      </main>
    );
  }

  if (!dashboard) return <main className="loading">Could not load your dashboard. Please sign in again.</main>;

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand"><span className="brand-mark">S</span><span>SchoolDesk</span></div>
        <div className="nav-label">My school</div>
        <nav><Link className="nav-item active" href="/student/dashboard"><span className="nav-icon">O</span>Overview</Link><Link className="nav-item" href="/student/profile"><span className="nav-icon">P</span>My profile</Link><Link className="nav-item" href="/student/attendance"><span className="nav-icon">A</span>Attendance</Link><Link className="nav-item" href="/student/results"><span className="nav-icon">R</span>Results</Link><Link className="nav-item" href="/student/fees"><span className="nav-icon">$</span>Fees</Link><Link className="nav-item" href="/student/notices"><span className="nav-icon">!</span>Notices</Link></nav>
        <div className="sidebar-bottom">Student portal<br />Your school information</div>
      </aside>
      <main className="main-panel">
        <header className="topbar"><span className="topbar-title">Student / Overview</span><div className="user-chip"><span className="avatar">{dashboard.profile.name.slice(0, 1).toUpperCase()}</span><span>{dashboard.profile.name || user?.name}</span><button className="logout-button" onClick={signOut}>Sign out</button></div></header>
        <section className="content">
          <span className="eyebrow">Student overview</span>
          <h1 className="page-title">Welcome, {dashboard.profile.name.split(" ")[0]}</h1>
          <p className="page-subtitle">Your profile, attendance, results and school notices.</p>
          <div className="stats-grid student-stats">
            <article className="stat-card"><div className="stat-label">Student ID</div><div className="student-stat-text">{dashboard.profile.student_id}</div><div className="stat-foot">Your school identifier</div></article>
            <article className="stat-card"><div className="stat-label">Class</div><div className="student-stat-text">{dashboard.profile.class_id ? `Class #${dashboard.profile.class_id}` : "Not assigned"}</div><div className="stat-foot">Ask the office if this is incorrect</div></article>
            <article className="stat-card"><div className="stat-label">Attendance</div><div className="stat-value">{dashboard.attendance_percentage.toFixed(1)}%</div><div className="stat-foot">{dashboard.present_count} of {dashboard.attendance_count} recorded days present</div></article>
            <article className="stat-card"><div className="stat-label">Email</div><div className="student-stat-text student-email">{dashboard.profile.email}</div><div className="stat-foot">Your linked school profile</div></article>
          </div>
          <div className="dashboard-lower">
            <section className="panel">
              <div className="panel-heading"><h2 className="panel-title">Recent results</h2><Link className="panel-link" href="/student/results">View all</Link></div>
              {dashboard.recent_results.length === 0 ? <div className="empty-state">No results have been entered yet.</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Exam</th><th>Subject</th><th>Marks</th><th>Grade</th></tr></thead><tbody>{dashboard.recent_results.map((result, index) => <tr key={`${result.exam_name}-${result.subject}-${index}`}><td>{result.exam_name}</td><td>{result.subject}</td><td>{result.marks}</td><td><span className="id-badge">{result.grade}</span></td></tr>)}</tbody></table></div>}
            </section>
            <section className="panel">
              <div className="panel-heading"><h2 className="panel-title">School notices</h2><span className="panel-note">Latest updates</span></div>
              {dashboard.recent_notices.length === 0 ? <div className="empty-state">No notices have been published yet.</div> : dashboard.recent_notices.map((notice) => <article className="notice-row" key={notice.id}><span className="notice-dot" /><div><div className="notice-title">{notice.title}</div><div className="notice-date">{dateLabel(notice.created_at)}</div></div></article>)}
            </section>
          </div>
        </section>
      </main>
    </div>
  );
}
