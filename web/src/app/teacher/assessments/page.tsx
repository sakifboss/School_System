"use client";

import { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { TeacherShell } from "@/components/teacher-shell";
import { apiRequest } from "@/lib/api";

type SchoolClass = { id: number; name: string; section: string; student_count: number };
type Student = { id: number; student_id: string; name: string; class_id: number };
type Subject = { id: number; name: string };
type Exam = { id: number; name: string; class_id: number; exam_date: string };
type Result = { id: number; student_id: number; subject_id: number; marks: number; grade: string };
type StoredUser = { name: string; role: string };

export default function TeacherAssessmentsPage() {
  const router = useRouter();
  const [token, setToken] = useState("");
  const [teacherName, setTeacherName] = useState("");
  const [classes, setClasses] = useState<SchoolClass[]>([]);
  const [students, setStudents] = useState<Student[]>([]);
  const [subjects, setSubjects] = useState<Subject[]>([]);
  const [exams, setExams] = useState<Exam[]>([]);
  const [selectedClass, setSelectedClass] = useState("");
  const [selectedExam, setSelectedExam] = useState("");
  const [selectedSubject, setSelectedSubject] = useState("");
  const [examName, setExamName] = useState("");
  const [examDate, setExamDate] = useState("");
  const [draftMarks, setDraftMarks] = useState<Record<number, string>>({});
  const [results, setResults] = useState<Result[]>([]);
  const [loading, setLoading] = useState(true);
  const [savingStudent, setSavingStudent] = useState<number | null>(null);
  const [creatingExam, setCreatingExam] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");

  useEffect(() => {
    const savedToken = sessionStorage.getItem("school_token");
    const savedUser = sessionStorage.getItem("school_user");
    if (!savedToken || !savedUser) { router.replace("/login"); return; }
    try {
      const user = JSON.parse(savedUser) as StoredUser;
      if (user.role !== "TEACHER") { router.replace("/login"); return; }
      queueMicrotask(() => setTeacherName(user.name));
    } catch { router.replace("/login"); return; }
    queueMicrotask(() => setToken(savedToken));
  }, [router]);

  useEffect(() => {
    if (!token) return;
    let active = true;
    async function load() {
      try {
        const [classResponse, subjectResponse, examResponse] = await Promise.all([
          apiRequest<{ data: { classes: SchoolClass[] } }>("/api/v1/teacher/classes?page=1&limit=100", token),
          apiRequest<{ data: { subjects: Subject[] } }>("/api/v1/subjects?page=1&limit=100", token),
          apiRequest<{ data: { exams: Exam[] } }>("/api/v1/exams?page=1&limit=100", token),
        ]);
        if (!active) return;
        const classList = classResponse.data.classes;
        setClasses(classList);
        setSubjects(subjectResponse.data.subjects);
        setExams(examResponse.data.exams);
        if (classList.length) setSelectedClass(String(classList[0].id));
        if (subjectResponse.data.subjects.length) setSelectedSubject(String(subjectResponse.data.subjects[0].id));
      } catch (requestError) {
        const message = requestError instanceof Error ? requestError.message : "Could not load assessment data.";
        if (message.includes("token") || message.includes("authentication")) {
          sessionStorage.removeItem("school_token"); sessionStorage.removeItem("school_user"); router.replace("/login");
        } else if (active) setError(message);
      } finally { if (active) setLoading(false); }
    }
    void load();
    return () => { active = false; };
  }, [router, token]);

  useEffect(() => {
    if (!token || !selectedClass) return;
    let active = true;
    queueMicrotask(() => {
      void apiRequest<{ data: { students: Student[] } }>(`/api/v1/teacher/classes/${selectedClass}/students?page=1&limit=100`, token)
        .then((response) => { if (active) setStudents(response.data.students); })
        .catch((requestError: unknown) => { if (active) setError(requestError instanceof Error ? requestError.message : "Could not load students."); });
    });
    return () => { active = false; };
  }, [selectedClass, token]);

  const loadResults = useCallback(async (accessToken: string, examID: string) => {
    const response = await apiRequest<{ data: { results: Result[] } }>(`/api/v1/results/exam/${examID}?page=1&limit=100`, accessToken);
    setResults(response.data.results);
    setDraftMarks({});
  }, []);

  useEffect(() => {
    if (!token || !selectedExam) { queueMicrotask(() => { setResults([]); setDraftMarks({}); }); return; }
    let active = true;
    queueMicrotask(() => {
      void apiRequest<{ data: { results: Result[] } }>(`/api/v1/results/exam/${selectedExam}?page=1&limit=100`, token)
        .then((response) => { if (active) { setResults(response.data.results); setDraftMarks({}); } })
        .catch((requestError: unknown) => { if (active) setError(requestError instanceof Error ? requestError.message : "Could not load marks."); })
        .finally(() => { if (active) setLoading(false); });
    });
    return () => { active = false; };
  }, [selectedExam, token]);

  async function createExam(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedClass) return;
    setCreatingExam(true); setError(""); setNotice("");
    try {
      const response = await apiRequest<{ data: Exam }>("/api/v1/exams", token, {
        method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ name: examName.trim(), class_id: Number(selectedClass), exam_date: examDate }),
      });
      setExams((current) => [response.data, ...current]);
      setSelectedExam(String(response.data.id)); setExamName(""); setNotice("Exam created. You can enter marks below.");
    } catch (requestError) { setError(requestError instanceof Error ? requestError.message : "Could not create exam."); }
    finally { setCreatingExam(false); }
  }

  async function saveMarks(student: Student) {
    const exam = exams.find((item) => String(item.id) === selectedExam);
    const subjectID = Number(selectedSubject);
    const existing = results.find((result) => result.student_id === student.id && result.subject_id === subjectID);
    const markInput = draftMarks[student.id] ?? (existing ? String(existing.marks) : "");
    const marks = Number(markInput);
    if (!exam || !subjectID || markInput === "" || !Number.isFinite(marks) || marks < 0 || marks > 100) {
      setError("Enter marks from 0 to 100 and select an exam and subject."); return;
    }
    setSavingStudent(student.id); setError(""); setNotice("");
    try {
      if (existing) {
        await apiRequest(`/api/v1/results/${existing.id}`, token, { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ marks }) });
      } else {
        await apiRequest("/api/v1/results", token, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ student_id: student.id, exam_id: exam.id, subject_id: subjectID, marks }) });
      }
      await loadResults(token, selectedExam);
      setNotice(`Marks saved for ${student.name}.`);
    } catch (requestError) { setError(requestError instanceof Error ? requestError.message : "Could not save marks."); }
    finally { setSavingStudent(null); }
  }

  function signOut() { sessionStorage.removeItem("school_token"); sessionStorage.removeItem("school_user"); router.replace("/login"); }

  const classExams = exams.filter((exam) => String(exam.class_id) === selectedClass);
  const exam = exams.find((item) => String(item.id) === selectedExam);
  const subjectID = Number(selectedSubject);
  const resultFor = (studentID: number) => results.find((result) => result.student_id === studentID && result.subject_id === subjectID);

  if (!token) return <main className="loading">Loading assessments...</main>;
  return <TeacherShell active="assessments" name={teacherName} onSignOut={signOut}><section className="content"><span className="eyebrow">Assigned classes</span><h1 className="page-title">Assessments</h1><p className="page-subtitle">Create exams, enter student marks, and update grades.</p>
    {error && <div className="form-error" role="alert">{error}</div>}{notice && <div className="form-success" role="status">{notice}</div>}
    {loading ? <section className="panel"><div className="empty-state">Loading classes and exams...</div></section> : classes.length === 0 ? <section className="panel"><div className="empty-state">No classes assigned. Ask the Admin to assign your classes from Admin → Classes.</div></section> : <>
      <section className="panel student-record-panel"><div className="panel-heading"><div><h2 className="panel-title">Exam setup</h2><p className="attendance-help">Exams are created for one assigned class.</p></div></div>
        <div className="teacher-attendance-controls"><label className="field"><span>Class</span><select value={selectedClass} onChange={(event) => { setSelectedClass(event.target.value); setSelectedExam(""); setStudents([]); setResults([]); setDraftMarks({}); }}><option value="">Select class</option>{classes.map((item) => <option key={item.id} value={item.id}>{item.name}{item.section ? ` - ${item.section}` : ""}</option>)}</select></label>
          <form className="teacher-assessment-form" onSubmit={(event) => void createExam(event)}><label className="field"><span>Exam name</span><input required maxLength={120} value={examName} onChange={(event) => setExamName(event.target.value)} placeholder="e.g. Midterm exam" /></label><label className="field"><span>Exam date</span><input required type="date" value={examDate} onChange={(event) => setExamDate(event.target.value)} /></label><button className="primary-button" disabled={creatingExam || !selectedClass}>{creatingExam ? "Creating..." : "Create exam"}</button></form>
        </div>
      </section>
      <section className="panel student-record-panel"><div className="teacher-attendance-controls"><label className="field"><span>Exam</span><select value={selectedExam} onChange={(event) => { setSelectedExam(event.target.value); setResults([]); setDraftMarks({}); }}><option value="">Select exam</option>{classExams.map((item) => <option key={item.id} value={item.id}>{item.name} · {item.exam_date}</option>)}</select></label><label className="field"><span>Subject</span><select value={selectedSubject} onChange={(event) => { setSelectedSubject(event.target.value); setDraftMarks({}); }}><option value="">Select subject</option>{subjects.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}</select></label><span className="panel-note">{exam ? `${students.length} students in selected class` : "Choose an exam to enter marks"}</span></div>
        {subjects.length === 0 ? <div className="empty-state">Admin must add a subject before marks can be entered.</div> : !selectedExam ? <div className="empty-state">Create or select an exam for this class.</div> : students.length === 0 ? <div className="empty-state">No students are assigned to this class yet.</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Student</th><th>Student ID</th><th>Marks (0–100)</th><th>Grade</th><th>Action</th></tr></thead><tbody>{students.map((student) => { const result = resultFor(student.id); return <tr key={student.id}><td>{student.name}</td><td><span className="id-badge">{student.student_id}</span></td><td><input className="marks-input" type="number" min="0" max="100" step="0.01" value={draftMarks[student.id] ?? (result ? String(result.marks) : "")} onChange={(event) => setDraftMarks((current) => ({ ...current, [student.id]: event.target.value }))} aria-label={`Marks for ${student.name}`} /></td><td>{result ? <span className="id-badge">{result.grade}</span> : <span className="panel-note">Not entered</span>}</td><td><button className="table-action" disabled={savingStudent !== null || !selectedSubject} onClick={() => void saveMarks(student)}>{savingStudent === student.id ? "Saving..." : result ? "Update marks" : "Save marks"}</button></td></tr>; })}</tbody></table></div>}
      </section>
    </>}
  </section></TeacherShell>;
}
