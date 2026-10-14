"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { TeacherShell } from "@/components/teacher-shell";
import { apiRequest } from "@/lib/api";

type TeacherDashboard = {
  profile: { teacher_id: string; name: string; email: string; phone: string; subject: string };
  total_students: number;
  total_classes: number;
  assigned_classes: { id: number; name: string; section: string; student_count: number }[];
  today_attendance: { total_count: number; present_count: number; absent_count: number };
  recent_exams: { id: number; name: string; class_name: string; section: string; exam_date: string }[];
};
type StoredUser = { name: string; role: string };

export default function TeacherDashboardPage() {
  const router = useRouter();
  const [token, setToken] = useState("");
  const [teacher, setTeacher] = useState<TeacherDashboard | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const savedToken = sessionStorage.getItem("school_token");
    const savedUser = sessionStorage.getItem("school_user");
    if (!savedToken || !savedUser) { router.replace("/login"); return; }
    try {
      const user = JSON.parse(savedUser) as StoredUser;
      if (user.role !== "TEACHER") { router.replace("/login"); return; }
    } catch { router.replace("/login"); return; }
    queueMicrotask(() => setToken(savedToken));
  }, [router]);

  useEffect(() => {
    if (!token) return;
    let active = true;
    async function load() {
      try {
        const response = await apiRequest<{ data: TeacherDashboard }>("/api/v1/dashboard/teacher", token);
        if (active) { setTeacher(response.data); setError(""); }
      } catch (requestError) {
        const message = requestError instanceof Error ? requestError.message : "Could not load your teacher dashboard.";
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

  if (!token || loading) return <main className="loading">Loading teacher dashboard…</main>;
  if (error || !teacher) return <main className="link-pending-screen"><section className="panel link-pending-card"><span className="brand-mark">S</span><span className="eyebrow">Teacher account</span><h1 className="page-title">Your profile needs to be linked</h1><p className="page-subtitle">{error || "Ask the school Admin to link your login to your teacher record."}</p><p className="pending-help">The Admin can open Teachers, find your staff record, and link the account with the same email. After linking, sign out and sign in again.</p><button className="text-button" onClick={signOut}>Sign out</button></section></main>;

  return (
    <TeacherShell active="dashboard" name={teacher.profile.name} onSignOut={signOut}>
      <section className="content">
        <span className="eyebrow">Teacher overview</span>
        <h1 className="page-title">Welcome, {teacher.profile.name.split(" ")[0]}</h1>
        <p className="page-subtitle">Your assigned classes, students and school profile.</p>
        <div className="stats-grid student-stats teacher-dashboard-stats">
          <article className="stat-card"><div className="stat-label">Teacher ID</div><div className="student-stat-text">{teacher.profile.teacher_id}</div><div className="stat-foot">Your school identifier</div></article>
          <article className="stat-card"><div className="stat-label">Subject</div><div className="student-stat-text">{teacher.profile.subject || "Not specified"}</div><div className="stat-foot">Teaching subject</div></article>
          <article className="stat-card"><div className="stat-label">My students</div><div className="stat-value">{teacher.total_students}</div><div className="stat-foot">In your assigned classes</div></article>
          <article className="stat-card"><div className="stat-label">My classes</div><div className="stat-value">{teacher.total_classes}</div><div className="stat-foot">Assigned by the Admin</div></article>
          <article className="stat-card"><div className="stat-label">Today&apos;s attendance</div><div className="stat-value">{teacher.today_attendance.total_count}</div><div className="stat-foot">{teacher.today_attendance.present_count} present · {teacher.today_attendance.absent_count} absent</div></article>
        </div>
        <div className="dashboard-lower teacher-dashboard-lower">
          <section className="panel">
            <div className="panel-heading"><h2 className="panel-title">My classes</h2><span className="panel-note">{teacher.assigned_classes.length} assigned</span></div>
            {teacher.assigned_classes.length === 0 ? <div className="empty-state">No classes are assigned yet. Ask the Admin to assign your classes from Admin → Classes.</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Class</th><th>Section</th><th>Students</th></tr></thead><tbody>{teacher.assigned_classes.map((schoolClass) => <tr key={schoolClass.id}><td>{schoolClass.name}</td><td>{schoolClass.section || "—"}</td><td>{schoolClass.student_count}</td></tr>)}</tbody></table></div>}
          </section>
          <section className="panel"><div className="panel-heading"><h2 className="panel-title">Recent exams</h2><Link className="panel-link" href="/teacher/results">View results</Link></div>{teacher.recent_exams.length === 0 ? <div className="empty-state">No exams have been scheduled for your classes.</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Exam</th><th>Class</th><th>Date</th></tr></thead><tbody>{teacher.recent_exams.map((exam) => <tr key={exam.id}><td>{exam.name}</td><td>{exam.class_name}{exam.section ? ` - ${exam.section}` : ""}</td><td>{exam.exam_date}</td></tr>)}</tbody></table></div>}</section>
          <section className="panel"><div className="panel-heading"><h2 className="panel-title">My teacher profile</h2></div><div className="teacher-profile-grid teacher-profile-stack"><div><span className="stat-label">Name</span><strong>{teacher.profile.name}</strong></div><div><span className="stat-label">Email</span><strong>{teacher.profile.email}</strong></div><div><span className="stat-label">Phone</span><strong>{teacher.profile.phone || "Not provided"}</strong></div></div></section>
        </div>
      </section>
    </TeacherShell>
  );
}
