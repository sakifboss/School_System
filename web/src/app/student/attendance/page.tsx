"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { StudentShell } from "@/components/student-shell";
import { apiRequest } from "@/lib/api";

type StudentDashboard = { profile: { id: number; name: string } };
type Attendance = { id: number; date: string; status: string };
type AttendanceResponse = { data: { attendance: Attendance[] } };
type StoredUser = { name: string; role: string };

const dateLabel = (value: string) => new Intl.DateTimeFormat("en", { dateStyle: "medium" }).format(new Date(`${value}T00:00:00`));

export default function StudentAttendancePage() {
  const router = useRouter();
  const [token, setToken] = useState("");
  const [studentName, setStudentName] = useState("");
  const [records, setRecords] = useState<Attendance[]>([]);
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
        const response = await apiRequest<AttendanceResponse>(`/api/v1/attendance/student/${dashboard.data.profile.id}?page=1&limit=100`, token);
        if (active) { setStudentName(dashboard.data.profile.name); setRecords(response.data.attendance); }
      } catch (requestError) {
        const message = requestError instanceof Error ? requestError.message : "Could not load attendance.";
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

  if (!token || loading) return <main className="loading">Loading attendance…</main>;
  if (error) return <main className="link-pending-screen"><section className="panel link-pending-card"><span className="eyebrow">Student account</span><h1 className="page-title">Attendance unavailable</h1><p className="page-subtitle">{error}</p><button className="text-button" onClick={signOut}>Sign out</button></section></main>;

  return <StudentShell active="attendance" studentName={studentName} onSignOut={signOut}><section className="content"><span className="eyebrow">My school record</span><h1 className="page-title">Attendance</h1><p className="page-subtitle">Your latest attendance records.</p><section className="panel student-record-panel"><div className="panel-heading"><h2 className="panel-title">Attendance history</h2><span className="panel-note">{records.length} records</span></div>{records.length === 0 ? <div className="empty-state">No attendance records have been entered yet.</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Date</th><th>Status</th></tr></thead><tbody>{records.map((record) => <tr key={record.id}><td>{dateLabel(record.date)}</td><td><span className={`attendance-status ${record.status === "PRESENT" ? "present" : "absent"}`}>{record.status}</span></td></tr>)}</tbody></table></div>}</section></section></StudentShell>;
}
