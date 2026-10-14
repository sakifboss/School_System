"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { NoticeList, type Notice } from "@/components/notice-list";
import { apiRequest } from "@/lib/api";

type StoredUser = { role: string };
type NoticeForm = { title: string; content: string };
const emptyForm: NoticeForm = { title: "", content: "" };

export default function AdminNoticesPage() {
  const router = useRouter();
  const token = useRef("");
  const [notices, setNotices] = useState<Notice[]>([]);
  const [form, setForm] = useState<NoticeForm>(emptyForm);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const loadNotices = useCallback(async (accessToken: string) => {
    try {
      const response = await apiRequest<{ data: { notices: Notice[] } }>("/api/v1/notices?page=1&limit=100", accessToken);
      setNotices(response.data.notices); setError("");
    } catch (requestError) {
      const message = requestError instanceof Error ? requestError.message : "Could not load notices.";
      if (message.includes("token") || message.includes("authentication")) {
        sessionStorage.removeItem("school_token"); sessionStorage.removeItem("school_user"); router.replace("/login");
      } else setError(message);
    } finally { setLoading(false); }
  }, [router]);

  useEffect(() => {
    const savedToken = sessionStorage.getItem("school_token");
    const savedUser = sessionStorage.getItem("school_user");
    if (!savedToken || !savedUser) { router.replace("/login"); return; }
    try { if ((JSON.parse(savedUser) as StoredUser).role !== "ADMIN") { router.replace("/login"); return; } }
    catch { router.replace("/login"); return; }
    token.current = savedToken;
    let active = true;
    queueMicrotask(() => { if (active) void loadNotices(savedToken); });
    return () => { active = false; };
  }, [loadNotices, router]);

  async function publish(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault(); setSaving(true); setError(""); setSuccess("");
    try {
      const response = await apiRequest<{ data: Notice }>("/api/v1/notices", token.current, {
        method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ title: form.title.trim(), content: form.content.trim() }),
      });
      setNotices((current) => [response.data, ...current]); setForm(emptyForm); setSuccess("Notice published for students and teachers.");
    } catch (requestError) { setError(requestError instanceof Error ? requestError.message : "Could not publish the notice."); }
    finally { setSaving(false); }
  }

  function signOut() { sessionStorage.removeItem("school_token"); sessionStorage.removeItem("school_user"); router.replace("/login"); }

  return <div className="app-shell"><aside className="sidebar"><div className="brand"><span className="brand-mark">S</span><span>SchoolDesk</span></div><div className="nav-label">Workspace</div><nav>
    <Link className="nav-item" href="/admin/dashboard"><span className="nav-icon">▦</span>Overview</Link><Link className="nav-item" href="/admin/students"><span className="nav-icon">♙</span>Students</Link><Link className="nav-item" href="/admin/teachers"><span className="nav-icon">♧</span>Teachers</Link><Link className="nav-item" href="/admin/classes"><span className="nav-icon">▤</span>Classes</Link><Link className="nav-item" href="/admin/subjects"><span className="nav-icon">▧</span>Subjects</Link><Link className="nav-item" href="/admin/exams"><span className="nav-icon">E</span>Exams</Link><Link className="nav-item" href="/admin/results"><span className="nav-icon">R</span>Results</Link><Link className="nav-item" href="/admin/fees"><span className="nav-icon">$</span>Fees</Link><Link className="nav-item active" href="/admin/notices"><span className="nav-icon">!</span>Notices</Link>
  </nav><div className="sidebar-bottom">School Management System<br />Admin workspace</div></aside><main className="main-panel"><header className="topbar"><span className="topbar-title">Admin / Notices</span><div className="user-chip"><span className="avatar">A</span><span>Administrator</span><button className="logout-button" onClick={signOut}>Sign out</button></div></header>
    <section className="content"><div className="students-heading"><div><span className="eyebrow">School communication</span><h1 className="page-title">Notices</h1><p className="page-subtitle">Publish updates for students and teachers.</p></div></div>
      {error && <div className="form-error" role="alert">{error}</div>}{success && <div className="form-success" role="status">{success}</div>}
      <section className="panel student-record-panel"><div className="panel-heading"><div><h2 className="panel-title">Publish a notice</h2><p className="attendance-help">Notices are visible to all signed-in students and teachers.</p></div></div><form className="notice-form" onSubmit={(event) => void publish(event)}><label className="field"><span>Title</span><input required maxLength={200} value={form.title} onChange={(event) => setForm((current) => ({ ...current, title: event.target.value }))} placeholder="e.g. School holiday" /></label><label className="field"><span>Message</span><textarea required maxLength={20000} rows={5} value={form.content} onChange={(event) => setForm((current) => ({ ...current, content: event.target.value }))} placeholder="Write the announcement..." /></label><button className="primary-button" disabled={saving}>{saving ? "Publishing..." : "Publish notice"}</button></form></section>
      <section className="panel student-record-panel"><div className="panel-heading"><h2 className="panel-title">Published notices</h2><span className="panel-note">{notices.length} notices</span></div>{loading ? <div className="empty-state">Loading notices...</div> : <NoticeList notices={notices} />}</section>
    </section></main></div>;
}
