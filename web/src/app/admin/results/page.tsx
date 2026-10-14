"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { apiRequest } from "@/lib/api";

type SchoolClass = { id: number; name: string; section: string };
type Student = { id: number; student_id: string; name: string; class_id: number };
type Subject = { id: number; name: string };
type Exam = { id: number; name: string; class_id: number; exam_date: string };
type Result = { id: number; student_id: number; student_name: string; subject_id: number; subject_name: string; marks: number; grade: string };
type StoredUser = { role: string };

export default function AdminResultsPage() {
  const router = useRouter();
  const token = useRef("");
  const [classes, setClasses] = useState<SchoolClass[]>([]);
  const [students, setStudents] = useState<Student[]>([]);
  const [subjects, setSubjects] = useState<Subject[]>([]);
  const [exams, setExams] = useState<Exam[]>([]);
  const [results, setResults] = useState<Result[]>([]);
  const [selectedExam, setSelectedExam] = useState("");
  const [selectedSubject, setSelectedSubject] = useState("");
  const [draftMarks, setDraftMarks] = useState<Record<number, string>>({});
  const [loading, setLoading] = useState(true);
  const [resultsLoading, setResultsLoading] = useState(false);
  const [savingStudent, setSavingStudent] = useState<number | null>(null);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const loadPage = useCallback(async (accessToken: string) => {
    try {
      const [classResponse, studentResponse, subjectResponse, examResponse] = await Promise.all([
        apiRequest<{ data: { classes: SchoolClass[] } }>("/api/v1/classes?page=1&limit=100", accessToken),
        apiRequest<{ data: { students: Student[] } }>("/api/v1/students?page=1&limit=100", accessToken),
        apiRequest<{ data: { subjects: Subject[] } }>("/api/v1/subjects?page=1&limit=100", accessToken),
        apiRequest<{ data: { exams: Exam[] } }>("/api/v1/exams?page=1&limit=100", accessToken),
      ]);
      setClasses(classResponse.data.classes); setStudents(studentResponse.data.students); setSubjects(subjectResponse.data.subjects); setExams(examResponse.data.exams);
      if (subjectResponse.data.subjects.length) setSelectedSubject(String(subjectResponse.data.subjects[0].id));
      const requestedExam = new URLSearchParams(window.location.search).get("exam");
      const selected = requestedExam && examResponse.data.exams.some((item) => String(item.id) === requestedExam) ? requestedExam : String(examResponse.data.exams[0]?.id ?? "");
      setSelectedExam(selected);
      setError("");
    } catch (requestError) {
      const message = requestError instanceof Error ? requestError.message : "Could not load result entry.";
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

  const loadResults = useCallback(async (accessToken: string, examID: string) => {
    const response = await apiRequest<{ data: { results: Result[] } }>(`/api/v1/results/exam/${examID}?page=1&limit=100`, accessToken);
    setResults(response.data.results); setDraftMarks({});
  }, []);

  useEffect(() => {
    if (!token.current || !selectedExam) { queueMicrotask(() => setResults([])); return; }
    let active = true;
    queueMicrotask(() => { setResultsLoading(true); void loadResults(token.current, selectedExam).catch((requestError: unknown) => { if (active) setError(requestError instanceof Error ? requestError.message : "Could not load results."); }).finally(() => { if (active) setResultsLoading(false); }); });
    return () => { active = false; };
  }, [loadResults, selectedExam]);

  async function saveMarks(student: Student) {
    const exam = exams.find((item) => String(item.id) === selectedExam);
    const subjectID = Number(selectedSubject);
    const existing = results.find((result) => result.student_id === student.id && result.subject_id === subjectID);
    const markInput = draftMarks[student.id] ?? (existing ? String(existing.marks) : "");
    const marks = Number(markInput);
    if (!exam || !subjectID || markInput === "" || !Number.isFinite(marks) || marks < 0 || marks > 100) { setError("Enter marks from 0 to 100 and choose an exam and subject."); return; }
    setSavingStudent(student.id); setError(""); setSuccess("");
    try {
      if (existing) await apiRequest(`/api/v1/results/${existing.id}`, token.current, { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ marks }) });
      else await apiRequest("/api/v1/results", token.current, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ student_id: student.id, exam_id: exam.id, subject_id: subjectID, marks }) });
      await loadResults(token.current, selectedExam); setSuccess(`Marks saved for ${student.name}.`);
    } catch (requestError) { setError(requestError instanceof Error ? requestError.message : "Could not save marks."); }
    finally { setSavingStudent(null); }
  }

  function signOut() { sessionStorage.removeItem("school_token"); sessionStorage.removeItem("school_user"); router.replace("/login"); }

  const exam = exams.find((item) => String(item.id) === selectedExam);
  const className = (classID: number) => { const schoolClass = classes.find((item) => item.id === classID); return schoolClass ? `${schoolClass.name}${schoolClass.section ? ` - ${schoolClass.section}` : ""}` : ""; };
  const examStudents = students.filter((student) => student.class_id === exam?.class_id);
  const resultFor = (studentID: number) => results.find((result) => result.student_id === studentID && result.subject_id === Number(selectedSubject));

  return <div className="app-shell"><aside className="sidebar"><div className="brand"><span className="brand-mark">S</span><span>SchoolDesk</span></div><div className="nav-label">Workspace</div><nav>
    <Link className="nav-item" href="/admin/dashboard">Overview</Link><Link className="nav-item" href="/admin/students">Students</Link><Link className="nav-item" href="/admin/teachers">Teachers</Link><Link className="nav-item" href="/admin/classes">Classes</Link><Link className="nav-item" href="/admin/subjects">Subjects</Link><Link className="nav-item" href="/admin/exams">Exams</Link><Link className="nav-item active" href="/admin/results">Results</Link><Link className="nav-item" href="/admin/fees">Fees</Link><Link className="nav-item" href="/admin/notices">Notices</Link>
  </nav><div className="sidebar-bottom">School Management System<br />Admin workspace</div></aside><main className="main-panel"><header className="topbar"><span className="topbar-title">Admin / Results</span><div className="user-chip"><span className="avatar">A</span><span>Administrator</span><button className="logout-button" onClick={signOut}>Sign out</button></div></header>
    <section className="content"><span className="eyebrow">Academic records</span><h1 className="page-title">Results</h1><p className="page-subtitle">Enter or update student marks. Grades are calculated automatically.</p>{error && <div className="form-error" role="alert">{error}</div>}{success && <div className="form-success" role="status">{success}</div>}
      <section className="panel student-record-panel"><div className="teacher-attendance-controls"><label className="field"><span>Exam</span><select value={selectedExam} onChange={(event) => { const nextExam = event.target.value; setSelectedExam(nextExam); setResults([]); setDraftMarks({}); setResultsLoading(Boolean(nextExam)); }}><option value="">Select exam</option>{exams.map((item) => <option key={item.id} value={item.id}>{item.name} · {className(item.class_id)} · {item.exam_date}</option>)}</select></label><label className="field"><span>Subject</span><select value={selectedSubject} onChange={(event) => { setSelectedSubject(event.target.value); setDraftMarks({}); }}><option value="">Select subject</option>{subjects.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}</select></label><span className="panel-note">{exam ? `${className(exam.class_id)} · ${examStudents.length} students` : "Select an exam to enter results"}</span></div>
        {loading || resultsLoading ? <div className="empty-state">Loading results...</div> : exams.length === 0 ? <div className="empty-state">Create an exam before entering marks. <Link href="/admin/exams">Go to Exams</Link>.</div> : subjects.length === 0 ? <div className="empty-state">Add a subject before entering marks. <Link href="/admin/subjects">Go to Subjects</Link>.</div> : !selectedExam ? <div className="empty-state">Select an exam to enter results.</div> : examStudents.length === 0 ? <div className="empty-state">No students are assigned to this class.</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Student</th><th>Student ID</th><th>Marks (0–100)</th><th>Grade</th><th>Action</th></tr></thead><tbody>{examStudents.map((student) => { const result = resultFor(student.id); return <tr key={student.id}><td>{student.name}</td><td><span className="id-badge">{student.student_id}</span></td><td><input className="marks-input" type="number" min="0" max="100" step="0.01" value={draftMarks[student.id] ?? (result ? String(result.marks) : "")} onChange={(event) => setDraftMarks((current) => ({ ...current, [student.id]: event.target.value }))} aria-label={`Marks for ${student.name}`} /></td><td>{result ? <span className="id-badge">{result.grade}</span> : <span className="panel-note">Not entered</span>}</td><td><button className="table-action" disabled={savingStudent !== null || !selectedSubject} onClick={() => void saveMarks(student)}>{savingStudent === student.id ? "Saving..." : result ? "Update marks" : "Save marks"}</button></td></tr>; })}</tbody></table></div>}
      </section>
    </section></main></div>;
}
