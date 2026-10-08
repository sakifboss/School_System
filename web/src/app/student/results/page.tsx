"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { StudentShell } from "@/components/student-shell";
import { apiRequest } from "@/lib/api";

type StudentDashboard = { profile: { id: number; name: string } };
type Result = { id: number; exam_name: string; subject_name: string; marks: number; grade: string };
type ResultsResponse = { data: { results: Result[] } };
type StoredUser = { name: string; role: string };

export default function StudentResultsPage() {
  const router = useRouter();
  const [token, setToken] = useState("");
  const [studentName, setStudentName] = useState("");
  const [records, setRecords] = useState<Result[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    const savedToken = sessionStorage.getItem("school_token");
    const savedUser = sessionStorage.getItem("school_user");
    if (!savedToken || !savedUser) { router.replace("/login"); return; }
    try {
      const user = JSON.parse(savedUser) as StoredUser;
      if (user.role !== "STUDENT") { router.replace("/login"); return; }
      queueMicrotask(() => setStudentName(user.name));
    } catch { router.replace("/login"); return; }
    queueMicrotask(() => setToken(savedToken));
  }, [router]);

  useEffect(() => {
    if (!token) return;
    let active = true;
    async function load() {
      try {
        const dashboard = await apiRequest<{ data: StudentDashboard }>("/api/v1/dashboard/student", token);
        const response = await apiRequest<ResultsResponse>(`/api/v1/results/student/${dashboard.data.profile.id}?page=1&limit=100`, token);
        if (active) { setStudentName(dashboard.data.profile.name); setRecords(response.data.results); }
      } catch (requestError) {
        const message = requestError instanceof Error ? requestError.message : "Could not load results.";
        if (message.includes("token") || message.includes("authentication")) {
          sessionStorage.removeItem("school_token");
          sessionStorage.removeItem("school_user");
          router.replace("/login");
        } else if (active) setError(message);
      } finally { if (active) setLoading(false); }
    }
    void load();
    return () => { active = false; };
  }, [router, token]);

  function signOut() {
    sessionStorage.removeItem("school_token");
    sessionStorage.removeItem("school_user");
    router.replace("/login");
  }

  if (!token || loading) return <main className="loading">Loading results…</main>;
  if (error) return <main className="link-pending-screen"><section className="panel link-pending-card"><span className="eyebrow">Student account</span><h1 className="page-title">Results unavailable</h1><p className="page-subtitle">{error}</p><button className="text-button" onClick={signOut}>Sign out</button></section></main>;

  return <StudentShell active="results" studentName={studentName} onSignOut={signOut}><section className="content"><span className="eyebrow">My school record</span><h1 className="page-title">Results</h1><p className="page-subtitle">Your exam marks and grades.</p><section className="panel student-record-panel"><div className="panel-heading"><h2 className="panel-title">Exam results</h2><span className="panel-note">{records.length} results</span></div>{records.length === 0 ? <div className="empty-state">No results have been entered yet.</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Exam</th><th>Subject</th><th>Marks</th><th>Grade</th></tr></thead><tbody>{records.map((record) => <tr key={record.id}><td>{record.exam_name}</td><td>{record.subject_name}</td><td>{record.marks}</td><td><span className="id-badge">{record.grade}</span></td></tr>)}</tbody></table></div>}</section></section></StudentShell>;
}
