"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { apiRequest } from "@/lib/api";

type Teacher = { id: number; teacher_id: string; name: string; email: string; phone: string; subject: string };
type TeachersResponse = { data: { teachers: Teacher[]; page: number; limit: number } };
type CreatedTeacherResponse = { data: Teacher };
const emptyForm = { teacher_id: "", name: "", email: "", phone: "", subject: "" };

export default function AdminTeachersPage() {
  const router = useRouter();
  const token = useRef("");
  const [teachers, setTeachers] = useState<Teacher[]>([]);
  const [search, setSearch] = useState("");
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState(emptyForm);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const loadTeachers = useCallback(async (accessToken: string) => {
    await Promise.resolve();
    try {
      const response = await apiRequest<TeachersResponse>("/api/v1/teachers?page=1&limit=100", accessToken);
      setTeachers(response.data.teachers);
      setError("");
    } catch (requestError) {
      const message = requestError instanceof Error ? requestError.message : "Could not load teacher records.";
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
    if (!savedToken) { router.replace("/login"); return; }
    token.current = savedToken;
    let active = true;
    queueMicrotask(() => { if (active) void loadTeachers(savedToken); });
    return () => { active = false; };
  }, [loadTeachers, router]);

  const filteredTeachers = useMemo(() => {
    const term = search.trim().toLowerCase();
    if (!term) return teachers;
    return teachers.filter((teacher) => [teacher.teacher_id, teacher.name, teacher.email, teacher.phone, teacher.subject].some((value) => value.toLowerCase().includes(term)));
  }, [teachers, search]);

  async function createTeacher(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true);
    setError("");
    setSuccess("");
    try {
      await apiRequest<CreatedTeacherResponse>("/api/v1/teachers", token.current, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(form),
      });
      setForm(emptyForm);
      setShowForm(false);
      setSuccess("Teacher added successfully.");
      await loadTeachers(token.current);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Could not add teacher.");
    } finally {
      setSaving(false);
    }
  }

  function signOut() {
    sessionStorage.removeItem("school_token");
    sessionStorage.removeItem("school_user");
    router.replace("/login");
  }

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand"><span className="brand-mark">S</span><span>SchoolDesk</span></div>
        <div className="nav-label">Workspace</div>
        <nav>
          <Link className="nav-item" href="/admin/dashboard"><span className="nav-icon">▦</span>Overview</Link>
          <Link className="nav-item" href="/admin/students"><span className="nav-icon">♙</span>Students</Link>
          <Link className="nav-item active" href="/admin/teachers"><span className="nav-icon">♧</span>Teachers</Link>
          <Link className="nav-item" href="/admin/classes"><span className="nav-icon">▤</span>Classes</Link>
        </nav>
        <div className="sidebar-bottom">School Management System<br />Admin workspace</div>
      </aside>
      <main className="main-panel">
        <header className="topbar"><span className="topbar-title">Admin / Teachers</span><div className="user-chip"><span className="avatar">A</span><span>Administrator</span><button className="logout-button" onClick={signOut}>Sign out</button></div></header>
        <section className="content">
          <div className="students-heading">
            <div><span className="eyebrow">School records</span><h1 className="page-title">Teachers</h1><p className="page-subtitle">View and manage teacher profiles.</p></div>
            <button className="add-button" onClick={() => { setShowForm((value) => !value); setError(""); setSuccess(""); }}>{showForm ? "Close form" : "+ Add teacher"}</button>
          </div>
          {error && <div className="form-error" role="alert">{error}</div>}
          {success && <div className="form-success" role="status">{success}</div>}
          {showForm && <form className="panel student-form" onSubmit={createTeacher}>
            <div className="panel-heading"><h2 className="panel-title">Add a teacher</h2><span className="panel-note">Fields marked * are required</span></div>
            <div className="student-form-grid">
              <label className="field"><span>Teacher ID *</span><input required maxLength={50} value={form.teacher_id} onChange={(event) => setForm({ ...form, teacher_id: event.target.value })} placeholder="TCH-001" /></label>
              <label className="field"><span>Full name *</span><input required maxLength={150} value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} placeholder="Teacher name" /></label>
              <label className="field"><span>Email *</span><input required type="email" maxLength={255} value={form.email} onChange={(event) => setForm({ ...form, email: event.target.value })} placeholder="teacher@school.edu" /></label>
              <label className="field"><span>Phone</span><input maxLength={30} value={form.phone} onChange={(event) => setForm({ ...form, phone: event.target.value })} placeholder="01XXXXXXXXX" /></label>
              <label className="field"><span>Subject</span><input maxLength={100} value={form.subject} onChange={(event) => setForm({ ...form, subject: event.target.value })} placeholder="Mathematics" /></label>
            </div>
            <div className="student-form-actions"><button className="secondary-button" type="button" onClick={() => { setShowForm(false); setForm(emptyForm); }}>Cancel</button><button className="add-button" type="submit" disabled={saving}>{saving ? "Saving…" : "Save teacher"}</button></div>
          </form>}
          <section className="panel student-list-panel">
            <div className="student-list-heading"><div><h2 className="panel-title">All teachers</h2><span className="panel-note">{teachers.length} shown · first 100 records</span></div><input className="search-input" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search teachers" aria-label="Search teachers" /></div>
            {loading ? <div className="empty-state">Loading teachers…</div> : filteredTeachers.length === 0 ? <div className="empty-state">{search ? "No teachers match your search." : "No teachers yet. Add the first teacher to get started."}</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Teacher</th><th>Teacher ID</th><th>Subject</th><th>Phone</th><th>Email</th></tr></thead><tbody>{filteredTeachers.map((teacher) => <tr key={teacher.id}><td><div className="student-name-cell"><span className="student-avatar">{teacher.name.slice(0, 1).toUpperCase()}</span><span>{teacher.name}</span></div></td><td><span className="id-badge">{teacher.teacher_id}</span></td><td>{teacher.subject || "—"}</td><td>{teacher.phone || "—"}</td><td>{teacher.email}</td></tr>)}</tbody></table></div>}
          </section>
        </section>
      </main>
    </div>
  );
}
