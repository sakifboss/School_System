"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { apiRequest } from "@/lib/api";

type Subject = { id: number; name: string; created_at: string; updated_at: string };
type StoredUser = { role: string };

export default function AdminSubjectsPage() {
  const router = useRouter();
  const token = useRef("");
  const [subjects, setSubjects] = useState<Subject[]>([]);
  const [search, setSearch] = useState("");
  const [newName, setNewName] = useState("");
  const [editingID, setEditingID] = useState<number | null>(null);
  const [editingName, setEditingName] = useState("");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const loadSubjects = useCallback(async (accessToken: string) => {
    try {
      const response = await apiRequest<{ data: { subjects: Subject[] } }>("/api/v1/subjects?page=1&limit=100", accessToken);
      setSubjects(response.data.subjects); setError("");
    } catch (requestError) {
      const message = requestError instanceof Error ? requestError.message : "Could not load subjects.";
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
    queueMicrotask(() => { if (active) void loadSubjects(savedToken); });
    return () => { active = false; };
  }, [loadSubjects, router]);

  async function createSubject(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault(); setSaving(true); setError(""); setSuccess("");
    try {
      const response = await apiRequest<{ data: Subject }>("/api/v1/subjects", token.current, {
        method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ name: newName.trim() }),
      });
      setSubjects((current) => [...current, response.data].sort((a, b) => a.name.localeCompare(b.name)));
      setNewName(""); setSuccess(`${response.data.name} added.`);
    } catch (requestError) { setError(requestError instanceof Error ? requestError.message : "Could not create subject."); }
    finally { setSaving(false); }
  }

  async function updateSubject(subject: Subject) {
    if (!editingName.trim()) { setError("Subject name is required."); return; }
    setSaving(true); setError(""); setSuccess("");
    try {
      const response = await apiRequest<{ data: Subject }>(`/api/v1/subjects/${subject.id}`, token.current, {
        method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ name: editingName.trim() }),
      });
      setSubjects((current) => current.map((item) => item.id === subject.id ? response.data : item).sort((a, b) => a.name.localeCompare(b.name)));
      setEditingID(null); setEditingName(""); setSuccess("Subject updated.");
    } catch (requestError) { setError(requestError instanceof Error ? requestError.message : "Could not update subject."); }
    finally { setSaving(false); }
  }

  async function deleteSubject(subject: Subject) {
    if (!window.confirm(`Delete ${subject.name}? Subjects already used in results cannot be deleted.`)) return;
    setError(""); setSuccess("");
    try {
      await apiRequest(`/api/v1/subjects/${subject.id}`, token.current, { method: "DELETE" });
      setSubjects((current) => current.filter((item) => item.id !== subject.id)); setSuccess(`${subject.name} deleted.`);
    } catch (requestError) { setError(requestError instanceof Error ? requestError.message : "Could not delete subject."); }
  }

  function signOut() { sessionStorage.removeItem("school_token"); sessionStorage.removeItem("school_user"); router.replace("/login"); }

  const filteredSubjects = useMemo(() => {
    const term = search.trim().toLowerCase();
    return term ? subjects.filter((subject) => subject.name.toLowerCase().includes(term)) : subjects;
  }, [search, subjects]);

  return <div className="app-shell"><aside className="sidebar"><div className="brand"><span className="brand-mark">S</span><span>SchoolDesk</span></div><div className="nav-label">Workspace</div><nav>
    <Link className="nav-item" href="/admin/dashboard"><span className="nav-icon">▦</span>Overview</Link><Link className="nav-item" href="/admin/students"><span className="nav-icon">♙</span>Students</Link><Link className="nav-item" href="/admin/teachers"><span className="nav-icon">♧</span>Teachers</Link><Link className="nav-item" href="/admin/classes"><span className="nav-icon">▤</span>Classes</Link><Link className="nav-item active" href="/admin/subjects"><span className="nav-icon">▧</span>Subjects</Link><Link className="nav-item" href="/admin/exams"><span className="nav-icon">E</span>Exams</Link><Link className="nav-item" href="/admin/results"><span className="nav-icon">R</span>Results</Link><Link className="nav-item" href="/admin/fees"><span className="nav-icon">$</span>Fees</Link><Link className="nav-item" href="/admin/notices"><span className="nav-icon">!</span>Notices</Link>
  </nav><div className="sidebar-bottom">School Management System<br />Admin workspace</div></aside><main className="main-panel"><header className="topbar"><span className="topbar-title">Admin / Subjects</span><div className="user-chip"><span className="avatar">A</span><span>Administrator</span><button className="logout-button" onClick={signOut}>Sign out</button></div></header>
    <section className="content"><div className="students-heading"><div><span className="eyebrow">School setup</span><h1 className="page-title">Subjects</h1><p className="page-subtitle">Manage the subjects used for exams and student results.</p></div></div>
      {error && <div className="form-error" role="alert">{error}</div>}{success && <div className="form-success" role="status">{success}</div>}
      <section className="panel student-record-panel"><div className="panel-heading"><div><h2 className="panel-title">Add a subject</h2><p className="attendance-help">Subject names must be unique.</p></div></div><form className="subject-form" onSubmit={(event) => void createSubject(event)}><label className="field"><span>Subject name</span><input required maxLength={100} value={newName} onChange={(event) => setNewName(event.target.value)} placeholder="Mathematics" /></label><button className="primary-button" disabled={saving}>{saving ? "Saving..." : "Add subject"}</button></form></section>
      <section className="panel student-list-panel"><div className="student-list-heading"><div><h2 className="panel-title">All subjects</h2><span className="panel-note">{filteredSubjects.length} shown · first 100 records</span></div><input className="search-input" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search subjects" aria-label="Search subjects" /></div>
        {loading ? <div className="empty-state">Loading subjects...</div> : filteredSubjects.length === 0 ? <div className="empty-state">{search ? "No subjects match your search." : "No subjects yet. Add the first subject above."}</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Subject</th><th>Actions</th></tr></thead><tbody>{filteredSubjects.map((subject) => <tr key={subject.id}><td>{editingID === subject.id ? <input className="subject-edit-input" autoFocus maxLength={100} value={editingName} onChange={(event) => setEditingName(event.target.value)} aria-label={`Edit ${subject.name}`} onKeyDown={(event) => { if (event.key === "Enter") void updateSubject(subject); if (event.key === "Escape") setEditingID(null); }} /> : <div className="student-name-cell"><span className="student-avatar">{subject.name.slice(0, 1).toUpperCase()}</span><span>{subject.name}</span></div>}</td><td><div className="row-actions">{editingID === subject.id ? <><button className="table-action" disabled={saving} onClick={() => void updateSubject(subject)}>Save</button><button className="table-action danger" onClick={() => { setEditingID(null); setEditingName(""); }}>Cancel</button></> : <><button className="table-action" onClick={() => { setEditingID(subject.id); setEditingName(subject.name); }}>Edit</button><button className="table-action danger" onClick={() => void deleteSubject(subject)}>Delete</button></>}</div></td></tr>)}</tbody></table></div>}
      </section>
    </section></main></div>;
}
