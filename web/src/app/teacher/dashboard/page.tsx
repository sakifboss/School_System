"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { TeacherShell } from "@/components/teacher-shell";
import { apiRequest } from "@/lib/api";

type TeacherDashboard = {
  profile: { teacher_id: string; name: string; email: string; phone: string; subject: string };
  total_students: number;
  total_classes: number;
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

  return <TeacherShell name={teacher.profile.name} onSignOut={signOut}><section className="content"><span className="eyebrow">Teacher overview</span><h1 className="page-title">Welcome, {teacher.profile.name.split(" ")[0]}</h1><p className="page-subtitle">Your teacher account and school summary.</p><div className="stats-grid student-stats"><article className="stat-card"><div className="stat-label">Teacher ID</div><div className="student-stat-text">{teacher.profile.teacher_id}</div><div className="stat-foot">Your school identifier</div></article><article className="stat-card"><div className="stat-label">Subject</div><div className="student-stat-text">{teacher.profile.subject || "Not specified"}</div><div className="stat-foot">Teaching subject</div></article><article className="stat-card"><div className="stat-label">School students</div><div className="stat-value">{teacher.total_students}</div><div className="stat-foot">Student records</div></article><article className="stat-card"><div className="stat-label">Classes</div><div className="stat-value">{teacher.total_classes}</div><div className="stat-foot">School classes</div></article></div><section className="panel student-record-panel"><div className="panel-heading"><h2 className="panel-title">My teacher profile</h2></div><div className="teacher-profile-grid"><div><span className="stat-label">Name</span><strong>{teacher.profile.name}</strong></div><div><span className="stat-label">Email</span><strong>{teacher.profile.email}</strong></div><div><span className="stat-label">Phone</span><strong>{teacher.profile.phone || "Not provided"}</strong></div></div></section></section></TeacherShell>;
}
