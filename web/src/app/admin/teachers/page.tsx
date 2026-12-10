"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { storedToken, clearAuth } from "@/lib/auth";
import type { FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { apiRequest } from "@/lib/api";
import { PaginationControls } from "@/components/pagination-controls";

type Teacher = { id: number; teacher_id: string; name: string; email: string; phone: string; subject: string; account_linked: boolean };
type TeacherAccount = { id: number; name: string; email: string };
type TeachersResponse = { data: { teachers: Teacher[]; page: number; limit: number; total: number } };
type TeacherAccountsResponse = { data: { accounts: TeacherAccount[] } };
type CreatedTeacherResponse = { data: Teacher };
const PAGE_SIZE = 20;
const emptyForm = { teacher_id: "", name: "", email: "", phone: "", subject: "" };

export default function AdminTeachersPage() {
  const router = useRouter();
  const token = useRef("");
  const [teachers, setTeachers] = useState<Teacher[]>([]);
  const [accounts, setAccounts] = useState<TeacherAccount[]>([]);
  const [linkingTeacher, setLinkingTeacher] = useState<Teacher | null>(null);
  const [selectedAccount, setSelectedAccount] = useState("");
  const [linking, setLinking] = useState(false);
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState(emptyForm);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const loadTeachers = useCallback(async (accessToken: string, pageToLoad: number, searchTerm: string) => {
    await Promise.resolve();
    try {
      const query = new URLSearchParams({ page: String(pageToLoad), limit: String(PAGE_SIZE) });
      if (searchTerm.trim()) query.set("search", searchTerm.trim());
      const [response, accountResponse] = await Promise.all([
        apiRequest<TeachersResponse>(`/api/v1/teachers?${query.toString()}`, accessToken),
        apiRequest<TeacherAccountsResponse>("/api/v1/teacher-accounts", accessToken),
      ]);
      setTeachers(response.data.teachers);
      setTotal(response.data.total ?? response.data.teachers.length);
      setAccounts(accountResponse.data.accounts);
      setError("");
    } catch (requestError) {
      const message = requestError instanceof Error ? requestError.message : "Could not load teacher records.";
      if (message.includes("token") || message.includes("authentication")) {
        clearAuth();
        router.replace("/login");
        return;
      }
      setError(message);
    } finally {
      setLoading(false);
    }
  }, [router]);

  useEffect(() => {
    const savedToken = storedToken();
    if (!savedToken) { router.replace("/login"); return; }
    token.current = savedToken;
    let active = true;
    queueMicrotask(() => { if (active) void loadTeachers(savedToken, 1, ""); });
    return () => { active = false; };
  }, [loadTeachers, router]);

  const firstSearchRun = useRef(true);
  useEffect(() => {
    if (firstSearchRun.current) { firstSearchRun.current = false; return; }
    if (!token.current) return;
    const timer = setTimeout(() => {
      setPage(1);
      void loadTeachers(token.current, 1, search);
    }, 300);
    return () => clearTimeout(timer);
  }, [search, loadTeachers]);

  function goToPage(nextPage: number) {
    setPage(nextPage);
    void loadTeachers(token.current, nextPage, search);
  }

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
      await loadTeachers(token.current, page, search);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Could not add teacher.");
    } finally {
      setSaving(false);
    }
  }

  async function linkTeacherAccount(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!linkingTeacher || !selectedAccount) return;
    setLinking(true);
    setError("");
    try {
      await apiRequest(`/api/v1/teachers/${linkingTeacher.id}/account`, token.current, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ user_id: Number(selectedAccount) }),
      });
      setLinkingTeacher(null);
      setSelectedAccount("");
      setSuccess("Teacher login linked. The teacher should sign out and sign in again.");
      await loadTeachers(token.current, page, search);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Could not link teacher login.");
    } finally { setLinking(false); }
  }

  function signOut() {
    clearAuth();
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
          <Link className="nav-item" href="/admin/classes"><span className="nav-icon">▤</span>Classes</Link><Link className="nav-item" href="/admin/subjects"><span className="nav-icon">▧</span>Subjects</Link><Link className="nav-item" href="/admin/exams"><span className="nav-icon">E</span>Exams</Link><Link className="nav-item" href="/admin/results"><span className="nav-icon">R</span>Results</Link>
          <Link className="nav-item" href="/admin/fees"><span className="nav-icon">$</span>Fees</Link><Link className="nav-item" href="/admin/notices"><span className="nav-icon">!</span>Notices</Link>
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
          {linkingTeacher && <div className="link-modal-overlay"><form className="panel link-modal" onSubmit={linkTeacherAccount}><span className="eyebrow">Teacher login</span><h2 className="panel-title">Link {linkingTeacher.name}</h2><p className="pending-help">Choose the account whose email matches {linkingTeacher.email}. Confirm the teacher’s identity first. Linking changes this account role to Teacher.</p><label className="field"><span>Registered account</span><select required value={selectedAccount} onChange={(event) => setSelectedAccount(event.target.value)}><option value="">Select a matching account</option>{accounts.filter((account) => account.email.toLowerCase() === linkingTeacher.email.toLowerCase()).map((account) => <option key={account.id} value={account.id}>{account.name} · {account.email}</option>)}</select></label>{!accounts.some((account) => account.email.toLowerCase() === linkingTeacher.email.toLowerCase()) && <div className="empty-state">No unlinked student account has this email. Ask the teacher to register first, then refresh this page.</div>}<div className="student-form-actions"><button className="secondary-button" type="button" onClick={() => { setLinkingTeacher(null); setSelectedAccount(""); }}>Cancel</button><button className="add-button" type="submit" disabled={linking || !selectedAccount}>{linking ? "Linking…" : "Link login"}</button></div></form></div>}
          <section className="panel student-list-panel">
            <div className="student-list-heading"><div><h2 className="panel-title">All teachers</h2><span className="panel-note">{total} teachers</span></div><input className="search-input" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search teachers" aria-label="Search teachers" /></div>
            {loading ? <div className="empty-state">Loading teachers…</div> : teachers.length === 0 ? <div className="empty-state">{search ? "No teachers match your search." : "No teachers yet. Add the first teacher to get started."}</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Teacher</th><th>Teacher ID</th><th>Subject</th><th>Phone</th><th>Email</th><th>Login</th></tr></thead><tbody>{teachers.map((teacher) => <tr key={teacher.id}><td><div className="student-name-cell"><span className="student-avatar">{teacher.name.slice(0, 1).toUpperCase()}</span><span>{teacher.name}</span></div></td><td><span className="id-badge">{teacher.teacher_id}</span></td><td>{teacher.subject || "—"}</td><td>{teacher.phone || "—"}</td><td>{teacher.email}</td><td>{teacher.account_linked ? <span className="id-badge">Linked</span> : <button className="table-action" onClick={() => { setLinkingTeacher(teacher); setSelectedAccount(""); }}>Link login</button>}</td></tr>)}</tbody></table></div>}
            <PaginationControls page={page} limit={PAGE_SIZE} total={total} onPage={goToPage} />
          </section>
        </section>
      </main>
    </div>
  );
}
