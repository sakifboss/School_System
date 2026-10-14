"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { StudentShell } from "@/components/student-shell";
import { apiRequest } from "@/lib/api";

type Profile = { id: number; student_id: string; name: string; email: string; phone: string; date_of_birth: string; gender: string; address: string; class_id: number; account_linked: boolean };
type SchoolClass = { id: number; name: string; section: string };
type StoredUser = { name: string; role: string };

export default function StudentProfilePage() {
  const router = useRouter();
  const [token, setToken] = useState("");
  const [studentName, setStudentName] = useState("");
  const [profile, setProfile] = useState<Profile | null>(null);
  const [classes, setClasses] = useState<SchoolClass[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    const savedToken = sessionStorage.getItem("school_token");
    const savedUser = sessionStorage.getItem("school_user");
    if (!savedToken || !savedUser) { router.replace("/login"); return; }
    try {
      const user = JSON.parse(savedUser) as StoredUser;
      if (user.role !== "STUDENT") { router.replace("/login"); return; }
      queueMicrotask(() => { setStudentName(user.name); setToken(savedToken); });
    } catch { router.replace("/login"); }
  }, [router]);

  useEffect(() => {
    if (!token) return;
    let active = true;
    void Promise.all([
      apiRequest<{ data: { profile: Profile } }>("/api/v1/dashboard/student", token),
      apiRequest<{ data: { classes: SchoolClass[] } }>("/api/v1/classes?page=1&limit=100", token),
    ]).then(([dashboard, classResponse]) => {
      if (active) { setProfile(dashboard.data.profile); setStudentName(dashboard.data.profile.name); setClasses(classResponse.data.classes); }
    }).catch((requestError: unknown) => {
      const message = requestError instanceof Error ? requestError.message : "Could not load your student profile.";
      if (message.includes("token") || message.includes("authentication")) { sessionStorage.removeItem("school_token"); sessionStorage.removeItem("school_user"); router.replace("/login"); }
      else if (active) setError(message);
    }).finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [router, token]);

  function signOut() { sessionStorage.removeItem("school_token"); sessionStorage.removeItem("school_user"); router.replace("/login"); }

  if (!token || loading) return <main className="loading">Loading your profile...</main>;
  if (!profile) return <StudentShell active="profile" studentName={studentName} onSignOut={signOut}><section className="content"><span className="eyebrow">Student account</span><h1 className="page-title">Profile unavailable</h1><p className="page-subtitle">{error || "Your school record could not be loaded."}</p><p className="pending-help">If your login has not been linked to a student record, ask the school Admin to link it from Students.</p></section></StudentShell>;

  const schoolClass = classes.find((item) => item.id === profile.class_id);
  const className = schoolClass ? `${schoolClass.name}${schoolClass.section ? ` - ${schoolClass.section}` : ""}` : profile.class_id ? `Class #${profile.class_id}` : "Not assigned";
  const fields = [
    ["Student ID", profile.student_id], ["Full name", profile.name], ["Email", profile.email], ["Phone", profile.phone],
    ["Date of birth", profile.date_of_birth || "Not provided"], ["Gender", profile.gender || "Not provided"],
    ["Class", className], ["Address", profile.address || "Not provided"],
  ];

  return <StudentShell active="profile" studentName={studentName} onSignOut={signOut}><section className="content"><span className="eyebrow">My school record</span><h1 className="page-title">My profile</h1><p className="page-subtitle">Your personal and school information.</p>{error && <div className="form-error" role="alert">{error}</div>}
    <section className="panel student-record-panel"><div className="panel-heading"><div><h2 className="panel-title">Student information</h2><p className="attendance-help">Contact the school Admin if any information needs to be corrected.</p></div><span className="id-badge">{profile.account_linked ? "Linked account" : "Account not linked"}</span></div><div className="profile-grid">{fields.map(([label, value]) => <div key={label}><span>{label}</span><strong>{value}</strong></div>)}</div></section>
  </section></StudentShell>;
}
