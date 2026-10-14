"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { NoticeList, type Notice } from "@/components/notice-list";
import { StudentShell } from "@/components/student-shell";
import { TeacherShell } from "@/components/teacher-shell";
import { apiRequest } from "@/lib/api";

type Role = "STUDENT" | "TEACHER";
type StoredUser = { name: string; role: string };

export function PortalNotices({ role }: { role: Role }) {
  const router = useRouter();
  const [token, setToken] = useState("");
  const [name, setName] = useState("");
  const [notices, setNotices] = useState<Notice[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    const savedToken = sessionStorage.getItem("school_token");
    const savedUser = sessionStorage.getItem("school_user");
    if (!savedToken || !savedUser) { router.replace("/login"); return; }
    try {
      const user = JSON.parse(savedUser) as StoredUser;
      if (user.role !== role) { router.replace("/login"); return; }
      queueMicrotask(() => { setName(user.name); setToken(savedToken); });
    } catch { router.replace("/login"); }
  }, [role, router]);

  useEffect(() => {
    if (!token) return;
    let active = true;
    void apiRequest<{ data: { notices: Notice[] } }>("/api/v1/notices?page=1&limit=100", token)
      .then((response) => { if (active) setNotices(response.data.notices); })
      .catch((requestError: unknown) => {
        const message = requestError instanceof Error ? requestError.message : "Could not load notices.";
        if (message.includes("token") || message.includes("authentication")) {
          sessionStorage.removeItem("school_token"); sessionStorage.removeItem("school_user"); router.replace("/login");
        } else if (active) setError(message);
      })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [router, token]);

  function signOut() { sessionStorage.removeItem("school_token"); sessionStorage.removeItem("school_user"); router.replace("/login"); }

  if (!token || loading) return <main className="loading">Loading notices...</main>;
  const content = <section className="content"><span className="eyebrow">School updates</span><h1 className="page-title">Notices</h1><p className="page-subtitle">Announcements and important information from your school.</p>{error && <div className="form-error" role="alert">{error}</div>}<section className="panel student-record-panel"><div className="panel-heading"><h2 className="panel-title">Latest notices</h2><span className="panel-note">{notices.length} notices</span></div><NoticeList notices={notices} /></section></section>;
  return role === "TEACHER" ? <TeacherShell active="notices" name={name} onSignOut={signOut}>{content}</TeacherShell> : <StudentShell active="notices" studentName={name} onSignOut={signOut}>{content}</StudentShell>;
}
