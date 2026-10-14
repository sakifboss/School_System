"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { apiRequest } from "@/lib/api";

type SchoolClass = { id: number; name: string; section: string };
type Exam = { id: number; name: string; class_id: number; class_name: string; exam_date: string; created_at: string };
type StoredUser = { role: string };

export default function AdminExamsPage() {
  const router = useRouter();
  const token = useRef("");
  const [classes, setClasses] = useState<SchoolClass[]>([]);
  const [exams, setExams] = useState<Exam[]>([]);
  const [classID, setClassID] = useState("");
  const [name, setName] = useState("");
  const [examDate, setExamDate] = useState("");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const loadPage = useCallback(async (accessToken: string) => {
    try {
      const [classResponse, examResponse] = await Promise.all([
        apiRequest<{ data: { classes: SchoolClass[] } }>("/api/v1/classes?page=1&limit=100", accessToken),
        apiRequest<{ data: { exams: Exam[] } }>("/api/v1/exams?page=1&limit=100", accessToken),
      ]);
      setClasses(classResponse.data.classes); setExams(examResponse.data.exams); setError("");
    } catch (requestError) {
      const message = requestError instanceof Error ? requestError.message : "Could not load exams.";
      if (message.includes("token") || message.includes("authentication")) { sessionStorage.removeItem("school_token"); sessionStorage.removeItem("school_user"); router.replace("/login"); }
      else setError(message);
    } finally { setLoading(false); }
  }, [router]);

  useEffect(() => {
    const savedToken = sessionStorage.getItem("school_token"); const savedUser = sessionStorage.getItem("school_user");
    if (!savedToken || !savedUser) { router.replace("/login"); return; }
    try { if ((JSON.parse(savedUser) as StoredUser).role !== "ADMIN") { router.replace("/login"); return; } }
    catch { router.replace("/login"); return; }
    token.current = savedToken; let active = true;
    queueMicrotask(() => { if (active) void loadPage(savedToken); });
    return () => { active = false; };
  }, [loadPage, router]);

  async function createExam(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault(); setSaving(true); setError(""); setSuccess("");
    try {
      const response = await apiRequest<{ data: Exam }>("/api/v1/exams", token.current, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ name: name.trim(), class_id: Number(classID), exam_date: examDate }) });
      setExams((current) => [response.data, ...current]); setName(""); setExamDate(""); setSuccess("Exam created.");
    } catch (requestError) { setError(requestError instanceof Error ? requestError.message : "Could not create exam."); }
    finally { setSaving(false); }
  }

  function signOut() { sessionStorage.removeItem("school_token"); sessionStorage.removeItem("school_user"); router.replace("/login"); }
  const classLabel = (id: number) => { const schoolClass = classes.find((item) => item.id === id); return schoolClass ? `${schoolClass.name}${schoolClass.section ? ` - ${schoolClass.section}` : ""}` : "Class"; };

  return <div className="app-shell"><aside className="sidebar"><div className="brand"><span className="brand-mark">S</span><span>SchoolDesk</span></div><div className="nav-label">Workspace</div><nav>
    <Link className="nav-item" href="/admin/dashboard">Overview</Link><Link className="nav-item" href="/admin/students">Students</Link><Link className="nav-item" href="/admin/teachers">Teachers</Link><Link className="nav-item" href="/admin/classes">Classes</Link><Link className="nav-item" href="/admin/subjects">Subjects</Link><Link className="nav-item active" href="/admin/exams">Exams</Link><Link className="nav-item" href="/admin/results">Results</Link><Link className="nav-item" href="/admin/fees">Fees</Link><Link className="nav-item" href="/admin/notices">Notices</Link>
  </nav><div className="sidebar-bottom">School Management System<br />Admin workspace</div></aside><main className="main-panel"><header className="topbar"><span className="topbar-title">Admin / Exams</span><div className="user-chip"><span className="avatar">A</span><span>Administrator</span><button className="logout-button" onClick={signOut}>Sign out</button></div></header>
    <section className="content"><span className="eyebrow">Academic records</span><h1 className="page-title">Exams</h1><p className="page-subtitle">Schedule exams for school classes.</p>{error && <div className="form-error" role="alert">{error}</div>}{success && <div className="form-success" role="status">{success}</div>}
      <section className="panel student-record-panel"><div className="panel-heading"><div><h2 className="panel-title">Create an exam</h2><p className="attendance-help">Choose a class and exam date. Marks are entered on the Results page.</p></div></div><form className="teacher-assessment-form" onSubmit={(event) => void createExam(event)}><label className="field"><span>Class</span><select required value={classID} onChange={(event) => setClassID(event.target.value)}><option value="">Select class</option>{classes.map((schoolClass) => <option key={schoolClass.id} value={schoolClass.id}>{schoolClass.name}{schoolClass.section ? ` - ${schoolClass.section}` : ""}</option>)}</select></label><label className="field"><span>Exam name</span><input required maxLength={120} value={name} onChange={(event) => setName(event.target.value)} placeholder="Midterm exam" /></label><label className="field"><span>Exam date</span><input required type="date" value={examDate} onChange={(event) => setExamDate(event.target.value)} /></label><button className="primary-button" disabled={saving || classes.length === 0}>{saving ? "Saving..." : "Create exam"}</button></form>{!loading && classes.length === 0 && <p className="attendance-help">Add a class before creating an exam.</p>}</section>
      <section className="panel student-record-panel"><div className="panel-heading"><h2 className="panel-title">Exam schedule</h2><span className="panel-note">{exams.length} exams</span></div>{loading ? <div className="empty-state">Loading exams...</div> : exams.length === 0 ? <div className="empty-state">No exams yet.</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Exam</th><th>Class</th><th>Date</th><th>Results</th></tr></thead><tbody>{exams.map((exam) => <tr key={exam.id}><td>{exam.name}</td><td>{exam.class_name || classLabel(exam.class_id)}</td><td>{exam.exam_date}</td><td><Link className="table-action" href={`/admin/results?exam=${exam.id}`}>Enter marks</Link></td></tr>)}</tbody></table></div>}</section>
    </section></main></div>;
}
