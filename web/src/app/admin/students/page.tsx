"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { storedToken, clearAuth } from "@/lib/auth";
import type { FormEvent } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { apiRequest, fetchAllPages } from "@/lib/api";
import { PaginationControls } from "@/components/pagination-controls";

type Student = {
  id: number;
  student_id: string;
  name: string;
  email: string;
  phone: string;
  date_of_birth: string;
  gender: string;
  address: string;
  class_id: number;
  account_linked: boolean;
};
type SchoolClass = { id: number; name: string; section: string };
type StudentAccount = { id: number; name: string; email: string; created_at: string };
type StudentsResponse = { data: { students: Student[]; page: number; limit: number; total: number } };
type AccountsResponse = { data: { accounts: StudentAccount[] } };
type CreatedStudentResponse = { data: Student };

const PAGE_SIZE = 20;
const emptyForm = { student_id: "", name: "", email: "", phone: "", date_of_birth: "", gender: "", address: "", class_id: "" };

export default function AdminStudentsPage() {
  const router = useRouter();
  const token = useRef("");
  const [students, setStudents] = useState<Student[]>([]);
  const [classes, setClasses] = useState<SchoolClass[]>([]);
  const [accounts, setAccounts] = useState<StudentAccount[]>([]);
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState(emptyForm);
  const [linkingStudent, setLinkingStudent] = useState<Student | null>(null);
  const [selectedAccountID, setSelectedAccountID] = useState("");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [linking, setLinking] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const loadPage = useCallback(async (accessToken: string, pageToLoad: number, searchTerm: string) => {
    await Promise.resolve();
    try {
      const query = new URLSearchParams({ page: String(pageToLoad), limit: String(PAGE_SIZE) });
      if (searchTerm.trim()) query.set("search", searchTerm.trim());
      const [studentResponse, classList, accountResponse] = await Promise.all([
        apiRequest<StudentsResponse>(`/api/v1/students?${query.toString()}`, accessToken),
        fetchAllPages<SchoolClass>("/api/v1/classes", accessToken, "classes"),
        apiRequest<AccountsResponse>("/api/v1/student-accounts", accessToken),
      ]);
      setStudents(studentResponse.data.students);
      setTotal(studentResponse.data.total ?? studentResponse.data.students.length);
      setClasses(classList);
      setAccounts(accountResponse.data.accounts);
      setError("");
    } catch (requestError) {
      const message = requestError instanceof Error ? requestError.message : "Could not load student records.";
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
    queueMicrotask(() => { if (active) void loadPage(savedToken, 1, ""); });
    return () => { active = false; };
  }, [loadPage, router]);

  const firstSearchRun = useRef(true);
  useEffect(() => {
    if (firstSearchRun.current) { firstSearchRun.current = false; return; }
    if (!token.current) return;
    const timer = setTimeout(() => {
      setPage(1);
      void loadPage(token.current, 1, search);
    }, 300);
    return () => clearTimeout(timer);
  }, [search, loadPage]);

  function goToPage(nextPage: number) {
    setPage(nextPage);
    void loadPage(token.current, nextPage, search);
  }

  async function createStudent(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true);
    setError("");
    setSuccess("");
    try {
      await apiRequest<CreatedStudentResponse>("/api/v1/students", token.current, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          student_id: form.student_id,
          name: form.name,
          email: form.email,
          phone: form.phone,
          date_of_birth: form.date_of_birth,
          gender: form.gender,
          address: form.address,
          class_id: form.class_id ? Number(form.class_id) : null,
        }),
      });
      setForm(emptyForm);
      setShowForm(false);
      setSuccess("Student added successfully.");
      await loadPage(token.current, page, search);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Could not add student.");
    } finally {
      setSaving(false);
    }
  }

  async function linkStudentAccount() {
    if (!linkingStudent || !selectedAccountID) return;
    setLinking(true);
    setError("");
    setSuccess("");
    try {
      await apiRequest(`/api/v1/students/${linkingStudent.id}/account`, token.current, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ user_id: Number(selectedAccountID) }),
      });
      setLinkingStudent(null);
      setSelectedAccountID("");
      setSuccess(`Login linked to ${linkingStudent.name}.`);
      await loadPage(token.current, page, search);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Could not link this login.");
    } finally {
      setLinking(false);
    }
  }

  function signOut() {
    clearAuth();
    router.replace("/login");
  }

  function className(classID: number) {
    const selectedClass = classes.find((item) => item.id === classID);
    return selectedClass ? `${selectedClass.name}${selectedClass.section ? ` - ${selectedClass.section}` : ""}` : "Not assigned";
  }

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand"><span className="brand-mark">S</span><span>SchoolDesk</span></div>
        <div className="nav-label">Workspace</div>
        <nav>
          <Link className="nav-item" href="/admin/dashboard"><span className="nav-icon">▦</span>Overview</Link>
          <Link className="nav-item active" href="/admin/students"><span className="nav-icon">♙</span>Students</Link>
          <Link className="nav-item" href="/admin/teachers"><span className="nav-icon">♧</span>Teachers</Link>
          <Link className="nav-item" href="/admin/classes"><span className="nav-icon">▤</span>Classes</Link><Link className="nav-item" href="/admin/subjects"><span className="nav-icon">▧</span>Subjects</Link><Link className="nav-item" href="/admin/exams"><span className="nav-icon">E</span>Exams</Link><Link className="nav-item" href="/admin/results"><span className="nav-icon">R</span>Results</Link>
          <Link className="nav-item" href="/admin/fees"><span className="nav-icon">$</span>Fees</Link><Link className="nav-item" href="/admin/notices"><span className="nav-icon">!</span>Notices</Link>
        </nav>
        <div className="sidebar-bottom">School Management System<br />Admin workspace</div>
      </aside>
      <main className="main-panel">
        <header className="topbar"><span className="topbar-title">Admin / Students</span><div className="user-chip"><span className="avatar">A</span><span>Administrator</span><button className="logout-button" onClick={signOut}>Sign out</button></div></header>
        <section className="content">
          <div className="students-heading">
            <div><span className="eyebrow">School records</span><h1 className="page-title">Students</h1><p className="page-subtitle">View and manage student profiles.</p></div>
            <button className="add-button" onClick={() => { setShowForm((value) => !value); setError(""); setSuccess(""); }}>{showForm ? "Close form" : "+ Add student"}</button>
          </div>
          {error && <div className="form-error" role="alert">{error}</div>}
          {success && <div className="form-success" role="status">{success}</div>}
          {linkingStudent && <div className="link-modal-overlay"><section className="panel link-modal" role="dialog" aria-modal="true" aria-labelledby="link-title">
            <span className="eyebrow">Student access</span>
            <h2 className="panel-title" id="link-title">Link login to {linkingStudent.name}</h2>
            <p className="page-subtitle">Select the student login with the same email address: <strong>{linkingStudent.email}</strong>.</p>
            <p className="pending-help">Only link this account after confirming the student’s identity with the school. The email address must match.</p>
            <label className="field"><span>Unlinked student login</span><select value={selectedAccountID} onChange={(event) => setSelectedAccountID(event.target.value)}><option value="">Choose an account</option>{accounts.map((account) => <option key={account.id} value={account.id}>{account.name} · {account.email}</option>)}</select></label>
            {accounts.length === 0 && <div className="empty-state">There are no unlinked student logins yet. The student must create an account first.</div>}
            {error && <div className="form-error" role="alert">{error}</div>}
            <div className="student-form-actions"><button className="secondary-button" onClick={() => { setLinkingStudent(null); setSelectedAccountID(""); }}>Cancel</button><button className="add-button" disabled={linking || !selectedAccountID} onClick={() => void linkStudentAccount()}>{linking ? "Linking…" : "Link account"}</button></div>
          </section></div>}
          {showForm && <form className="panel student-form" onSubmit={createStudent}>
            <div className="panel-heading"><h2 className="panel-title">Add a student</h2><span className="panel-note">Fields marked * are required</span></div>
            <div className="student-form-grid">
              <label className="field"><span>Student ID *</span><input required maxLength={50} value={form.student_id} onChange={(event) => setForm({ ...form, student_id: event.target.value })} placeholder="STU-002" /></label>
              <label className="field"><span>Full name *</span><input required maxLength={150} value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} placeholder="Student name" /></label>
              <label className="field"><span>Email *</span><input required type="email" maxLength={255} value={form.email} onChange={(event) => setForm({ ...form, email: event.target.value })} placeholder="student@school.edu" /></label>
              <label className="field"><span>Phone</span><input maxLength={30} value={form.phone} onChange={(event) => setForm({ ...form, phone: event.target.value })} placeholder="01XXXXXXXXX" /></label>
              <label className="field"><span>Date of birth</span><input type="date" value={form.date_of_birth} onChange={(event) => setForm({ ...form, date_of_birth: event.target.value })} /></label>
              <label className="field"><span>Gender</span><select value={form.gender} onChange={(event) => setForm({ ...form, gender: event.target.value })}><option value="">Choose gender</option><option>Female</option><option>Male</option><option>Other</option></select></label>
              <label className="field"><span>Class</span><select value={form.class_id} onChange={(event) => setForm({ ...form, class_id: event.target.value })}><option value="">Not assigned</option>{classes.map((schoolClass) => <option key={schoolClass.id} value={schoolClass.id}>{schoolClass.name}{schoolClass.section ? ` - ${schoolClass.section}` : ""}</option>)}</select></label>
              <label className="field"><span>Address</span><input maxLength={2000} value={form.address} onChange={(event) => setForm({ ...form, address: event.target.value })} placeholder="Address" /></label>
            </div>
            <div className="student-form-actions"><button className="secondary-button" type="button" onClick={() => { setShowForm(false); setForm(emptyForm); }}>Cancel</button><button className="add-button" type="submit" disabled={saving}>{saving ? "Saving…" : "Save student"}</button></div>
          </form>}
          <section className="panel student-list-panel">
            <div className="student-list-heading"><div><h2 className="panel-title">All students</h2><span className="panel-note">{total} students</span></div><input className="search-input" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search students" aria-label="Search students" /></div>
            {loading ? <div className="empty-state">Loading students…</div> : students.length === 0 ? <div className="empty-state">{search ? "No students match your search." : "No students yet. Add the first student to get started."}</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Student</th><th>Student ID</th><th>Class</th><th>Phone</th><th>Email</th><th>Login</th></tr></thead><tbody>{students.map((student) => <tr key={student.id}><td><div className="student-name-cell"><span className="student-avatar">{student.name.slice(0, 1).toUpperCase()}</span><span>{student.name}</span></div></td><td><span className="id-badge">{student.student_id}</span></td><td>{className(student.class_id)}</td><td>{student.phone || "—"}</td><td>{student.email}</td><td>{student.account_linked ? <span className="id-badge">Linked</span> : <button className="table-action" onClick={() => { setLinkingStudent(student); setSelectedAccountID(""); setError(""); }}>Link login</button>}</td></tr>)}</tbody></table></div>}
            <PaginationControls page={page} limit={PAGE_SIZE} total={total} onPage={goToPage} />
          </section>
        </section>
      </main>
    </div>
  );
}
