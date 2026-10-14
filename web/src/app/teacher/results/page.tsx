"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { TeacherShell } from "@/components/teacher-shell";
import { apiRequest } from "@/lib/api";

type SchoolClass = { id: number; name: string; section: string };
type Exam = { id: number; name: string; class_id: number; exam_date: string };
type Result = { id: number; student_id: number; student_name: string; exam_id: number; exam_name: string; subject_id: number; subject_name: string; marks: number; grade: string };
type StoredUser = { name: string; role: string };

export default function TeacherResultsPage() {
  const router = useRouter();
  const [token, setToken] = useState("");
  const [teacherName, setTeacherName] = useState("");
  const [classes, setClasses] = useState<SchoolClass[]>([]);
  const [exams, setExams] = useState<Exam[]>([]);
  const [results, setResults] = useState<Result[]>([]);
  const [selectedClass, setSelectedClass] = useState("");
  const [selectedExam, setSelectedExam] = useState("");
  const [loading, setLoading] = useState(true);
  const [resultsLoading, setResultsLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    const savedToken = sessionStorage.getItem("school_token");
    const savedUser = sessionStorage.getItem("school_user");
    if (!savedToken || !savedUser) { router.replace("/login"); return; }
    try {
      const user = JSON.parse(savedUser) as StoredUser;
      if (user.role !== "TEACHER") { router.replace("/login"); return; }
      queueMicrotask(() => { setTeacherName(user.name); setToken(savedToken); });
    } catch { router.replace("/login"); }
  }, [router]);

  useEffect(() => {
    if (!token) return;
    let active = true;
    void Promise.all([
      apiRequest<{ data: { classes: SchoolClass[] } }>("/api/v1/teacher/classes?page=1&limit=100", token),
      apiRequest<{ data: { exams: Exam[] } }>("/api/v1/exams?page=1&limit=100", token),
    ]).then(([classResponse, examResponse]) => {
      if (!active) return;
      const classList = classResponse.data.classes;
      const examList = examResponse.data.exams;
      setClasses(classList); setExams(examList);
      if (classList.length) {
        const firstClassID = String(classList[0].id);
        setSelectedClass(firstClassID);
        const firstExam = examList.find((exam) => String(exam.class_id) === firstClassID);
        if (firstExam) setSelectedExam(String(firstExam.id));
      }
    }).catch((requestError: unknown) => {
      const message = requestError instanceof Error ? requestError.message : "Could not load your classes and exams.";
      if (message.includes("token") || message.includes("authentication")) { sessionStorage.removeItem("school_token"); sessionStorage.removeItem("school_user"); router.replace("/login"); }
      else if (active) setError(message);
    }).finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [router, token]);

  useEffect(() => {
    if (!token || !selectedExam) { queueMicrotask(() => setResults([])); return; }
    let active = true;
    queueMicrotask(() => {
      setResultsLoading(true);
      void apiRequest<{ data: { results: Result[] } }>(`/api/v1/results/exam/${selectedExam}?page=1&limit=100`, token)
        .then((response) => { if (active) { setResults(response.data.results); setError(""); } })
        .catch((requestError: unknown) => { if (active) setError(requestError instanceof Error ? requestError.message : "Could not load exam results."); })
        .finally(() => { if (active) setResultsLoading(false); });
    });
    return () => { active = false; };
  }, [selectedExam, token]);

  function signOut() { sessionStorage.removeItem("school_token"); sessionStorage.removeItem("school_user"); router.replace("/login"); }

  const classExams = exams.filter((exam) => String(exam.class_id) === selectedClass);
  const selected = exams.find((exam) => String(exam.id) === selectedExam);
  const resultRows = results.filter((result) => !selected || result.exam_id === selected.id);
  const className = (classID: number) => { const schoolClass = classes.find((item) => item.id === classID); return schoolClass ? `${schoolClass.name}${schoolClass.section ? ` - ${schoolClass.section}` : ""}` : ""; };

  if (!token) return <main className="loading">Loading results...</main>;
  return <TeacherShell active="results" name={teacherName} onSignOut={signOut}><section className="content"><span className="eyebrow">Assigned classes</span><h1 className="page-title">Results</h1><p className="page-subtitle">Review marks and grades for exams in your assigned classes.</p>{error && <div className="form-error" role="alert">{error}</div>}
    <section className="panel student-record-panel"><div className="teacher-attendance-controls"><label className="field"><span>Class</span><select value={selectedClass} onChange={(event) => { setSelectedClass(event.target.value); setSelectedExam(""); setResults([]); }}><option value="">Select class</option>{classes.map((schoolClass) => <option key={schoolClass.id} value={schoolClass.id}>{schoolClass.name}{schoolClass.section ? ` - ${schoolClass.section}` : ""}</option>)}</select></label><label className="field"><span>Exam</span><select value={selectedExam} onChange={(event) => { setSelectedExam(event.target.value); setResults([]); }}><option value="">Select exam</option>{classExams.map((exam) => <option key={exam.id} value={exam.id}>{exam.name} · {exam.exam_date}</option>)}</select></label><span className="panel-note">{selected ? `${className(selected.class_id)} · ${resultRows.length} marks` : "Choose a class and exam"}</span></div>
      {loading || resultsLoading ? <div className="empty-state">Loading results...</div> : classes.length === 0 ? <div className="empty-state">No classes assigned. Ask the Admin to assign your classes.</div> : !selectedExam ? <div className="empty-state">No exam selected for this class.</div> : resultRows.length === 0 ? <div className="empty-state">No marks have been entered for this exam yet.</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Student</th><th>Subject</th><th>Marks</th><th>Grade</th></tr></thead><tbody>{resultRows.map((result) => <tr key={result.id}><td>{result.student_name}</td><td>{result.subject_name}</td><td>{result.marks}</td><td><span className="id-badge">{result.grade}</span></td></tr>)}</tbody></table></div>}
    </section>
  </section></TeacherShell>;
}
