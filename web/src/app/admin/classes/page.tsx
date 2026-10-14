"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { apiRequest } from "@/lib/api";

type SchoolClass = { id: number; name: string; section: string; teacher_id: number };
type Teacher = { id: number; name: string; subject: string };
type ClassesResponse = { data: { classes: SchoolClass[]; page: number; limit: number } };
type TeachersResponse = { data: { teachers: Teacher[]; page: number; limit: number } };
type ClassResponse = { data: SchoolClass };
const emptyForm = { name: "", section: "" };

export default function AdminClassesPage() {
  const router = useRouter();
  const token = useRef("");
  const [classes, setClasses] = useState<SchoolClass[]>([]);
  const [teachers, setTeachers] = useState<Teacher[]>([]);
  const [search, setSearch] = useState("");
  const [showForm, setShowForm] = useState(false);
  const [editingID, setEditingID] = useState<number | null>(null);
  const [form, setForm] = useState(emptyForm);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const loadClasses = useCallback(async (accessToken: string) => {
    await Promise.resolve();
    try {
      const [response, teacherResponse] = await Promise.all([
        apiRequest<ClassesResponse>("/api/v1/classes?page=1&limit=100", accessToken),
        apiRequest<TeachersResponse>("/api/v1/teachers?page=1&limit=100", accessToken),
      ]);
      setClasses(response.data.classes);
      setTeachers(teacherResponse.data.teachers);
      setError("");
    } catch (requestError) {
      const message = requestError instanceof Error ? requestError.message : "Could not load classes.";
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
    queueMicrotask(() => { if (active) void loadClasses(savedToken); });
    return () => { active = false; };
  }, [loadClasses, router]);

  const filteredClasses = useMemo(() => {
    const term = search.trim().toLowerCase();
    if (!term) return classes;
    return classes.filter((schoolClass) => `${schoolClass.name} ${schoolClass.section}`.toLowerCase().includes(term));
  }, [classes, search]);

  function startCreate() {
    setEditingID(null);
    setForm(emptyForm);
    setShowForm(true);
    setError("");
    setSuccess("");
  }

  async function assignTeacher(classID: number, value: string) {
    setError("");
    setSuccess("");
    try {
      if (!value) {
        await apiRequest(`/api/v1/classes/${classID}/teacher`, token.current, { method: "DELETE" });
      } else {
        await apiRequest(`/api/v1/classes/${classID}/teacher`, token.current, {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ teacher_id: Number(value) }),
        });
      }
      setSuccess("Class teacher assignment updated.");
      await loadClasses(token.current);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Could not assign the teacher.");
    }
  }

  function startEdit(schoolClass: SchoolClass) {
    setEditingID(schoolClass.id);
    setForm({ name: schoolClass.name, section: schoolClass.section });
    setShowForm(true);
    setError("");
    setSuccess("");
  }

  async function saveClass(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true);
    setError("");
    setSuccess("");
    const isEditing = editingID !== null;
    const path = isEditing ? `/api/v1/classes/${editingID}` : "/api/v1/classes";
    try {
      await apiRequest<ClassResponse>(path, token.current, {
        method: isEditing ? "PUT" : "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(form),
      });
      setForm(emptyForm);
      setEditingID(null);
      setShowForm(false);
      setSuccess(isEditing ? "Class updated successfully." : "Class added successfully.");
      await loadClasses(token.current);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Could not save class.");
    } finally {
      setSaving(false);
    }
  }

  async function deleteClass(schoolClass: SchoolClass) {
    if (!window.confirm(`Delete ${schoolClass.name}${schoolClass.section ? ` - ${schoolClass.section}` : ""}?`)) return;
    setError("");
    setSuccess("");
    try {
      await apiRequest<{ data: { message: string } }>(`/api/v1/classes/${schoolClass.id}`, token.current, { method: "DELETE" });
      setSuccess("Class deleted successfully.");
      await loadClasses(token.current);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Could not delete class.");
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
          <Link className="nav-item" href="/admin/teachers"><span className="nav-icon">♧</span>Teachers</Link>
          <Link className="nav-item active" href="/admin/classes"><span className="nav-icon">▤</span>Classes</Link><Link className="nav-item" href="/admin/subjects"><span className="nav-icon">▧</span>Subjects</Link><Link className="nav-item" href="/admin/exams"><span className="nav-icon">E</span>Exams</Link><Link className="nav-item" href="/admin/results"><span className="nav-icon">R</span>Results</Link>
          <Link className="nav-item" href="/admin/fees"><span className="nav-icon">$</span>Fees</Link><Link className="nav-item" href="/admin/notices"><span className="nav-icon">!</span>Notices</Link>
        </nav>
        <div className="sidebar-bottom">School Management System<br />Admin workspace</div>
      </aside>
      <main className="main-panel">
        <header className="topbar"><span className="topbar-title">Admin / Classes</span><div className="user-chip"><span className="avatar">A</span><span>Administrator</span><button className="logout-button" onClick={signOut}>Sign out</button></div></header>
        <section className="content">
          <div className="students-heading">
            <div><span className="eyebrow">School setup</span><h1 className="page-title">Classes</h1><p className="page-subtitle">Organize students into class groups and sections.</p></div>
            <button className="add-button" onClick={startCreate}>+ Add class</button>
          </div>
          {error && <div className="form-error" role="alert">{error}</div>}
          {success && <div className="form-success" role="status">{success}</div>}
          {showForm && <form className="panel student-form" onSubmit={saveClass}>
            <div className="panel-heading"><h2 className="panel-title">{editingID ? "Edit class" : "Add a class"}</h2><span className="panel-note">Class name is required</span></div>
            <div className="student-form-grid">
              <label className="field"><span>Class name *</span><input required maxLength={80} value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} placeholder="Class 6" /></label>
              <label className="field"><span>Section</span><input maxLength={30} value={form.section} onChange={(event) => setForm({ ...form, section: event.target.value })} placeholder="A" /></label>
            </div>
            <div className="student-form-actions"><button className="secondary-button" type="button" onClick={() => { setShowForm(false); setEditingID(null); setForm(emptyForm); }}>Cancel</button><button className="add-button" type="submit" disabled={saving}>{saving ? "Saving…" : editingID ? "Save changes" : "Save class"}</button></div>
          </form>}
          <section className="panel student-list-panel">
            <div className="student-list-heading"><div><h2 className="panel-title">All classes</h2><span className="panel-note">{classes.length} shown · first 100 records</span></div><input className="search-input" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search classes" aria-label="Search classes" /></div>
            {loading ? <div className="empty-state">Loading classes…</div> : filteredClasses.length === 0 ? <div className="empty-state">{search ? "No classes match your search." : "No classes yet. Add the first class to get started."}</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Class</th><th>Section</th><th>Teacher</th><th>Actions</th></tr></thead><tbody>{filteredClasses.map((schoolClass) => <tr key={schoolClass.id}><td><div className="student-name-cell"><span className="student-avatar">{schoolClass.name.slice(0, 1).toUpperCase()}</span><span>{schoolClass.name}</span></div></td><td>{schoolClass.section || "—"}</td><td><select className="assignment-select" aria-label={`Teacher for ${schoolClass.name}`} value={schoolClass.teacher_id || ""} onChange={(event) => void assignTeacher(schoolClass.id, event.target.value)}><option value="">No teacher assigned</option>{teachers.map((teacher) => <option key={teacher.id} value={teacher.id}>{teacher.name}{teacher.subject ? ` · ${teacher.subject}` : ""}</option>)}</select></td><td><div className="row-actions"><button className="table-action" onClick={() => startEdit(schoolClass)}>Edit</button><button className="table-action danger" onClick={() => void deleteClass(schoolClass)}>Delete</button></div></td></tr>)}</tbody></table></div>}
          </section>
        </section>
      </main>
    </div>
  );
}
