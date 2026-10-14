"use client";

import { useEffect, useMemo, useState } from "react";
import { useRouter } from "next/navigation";
import { TeacherShell } from "@/components/teacher-shell";
import { apiRequest } from "@/lib/api";

type Student = { id: number; student_id: string; name: string; email: string; phone: string; class_id: number };
type SchoolClass = { id: number; name: string; section: string };
type StudentsResponse = { data: { students: Student[] } };
type ClassesResponse = { data: { classes: SchoolClass[] } };
type StoredUser = { name: string; role: string };

export default function TeacherStudentsPage() {
  const router = useRouter();
  const [token, setToken] = useState("");
  const [teacherName, setTeacherName] = useState("");
  const [students, setStudents] = useState<Student[]>([]);
  const [classes, setClasses] = useState<SchoolClass[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [search, setSearch] = useState("");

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
        const [studentsResponse, classesResponse] = await Promise.all([
          apiRequest<StudentsResponse>("/api/v1/students?page=1&limit=100", token),
          apiRequest<ClassesResponse>("/api/v1/teacher/classes", token),
        ]);
        if (active) { setStudents(studentsResponse.data.students); setClasses(classesResponse.data.classes); }
      } catch (requestError) {
        const message = requestError instanceof Error ? requestError.message : "Could not load your class roster.";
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

  const classNames = useMemo(() => new Map(classes.map((schoolClass) => [schoolClass.id, `${schoolClass.name}${schoolClass.section ? ` - ${schoolClass.section}` : ""}`])), [classes]);
  const visibleStudents = useMemo(() => {
    const term = search.trim().toLowerCase();
    return students.filter((student) => !term || [student.student_id, student.name, student.email, classNames.get(student.class_id) ?? ""].some((value) => value.toLowerCase().includes(term)));
  }, [classNames, search, students]);

  function signOut() {
    sessionStorage.removeItem("school_token");
    sessionStorage.removeItem("school_user");
    router.replace("/login");
  }

  if (!token || loading) return <main className="loading">Loading your students…</main>;
  return <TeacherShell active="students" name={teacherName} onSignOut={signOut}><section className="content"><span className="eyebrow">Assigned classes</span><h1 className="page-title">My students</h1><p className="page-subtitle">Student records in the classes assigned to you.</p>{error && <div className="form-error" role="alert">{error}</div>}<section className="panel student-record-panel"><div className="student-list-heading"><div><h2 className="panel-title">Class roster</h2><span className="panel-note">{visibleStudents.length} students shown · first 100</span></div><input className="search-input" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search your students" aria-label="Search your students" /></div>{visibleStudents.length === 0 ? <div className="empty-state">{error ? "Could not load your student list." : "No students found in your assigned classes yet."}</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Student</th><th>Student ID</th><th>Class</th><th>Phone</th><th>Email</th></tr></thead><tbody>{visibleStudents.map((student) => <tr key={student.id}><td><div className="student-name-cell"><span className="student-avatar">{student.name.slice(0, 1).toUpperCase()}</span><span>{student.name}</span></div></td><td><span className="id-badge">{student.student_id}</span></td><td>{classNames.get(student.class_id) ?? "—"}</td><td>{student.phone || "—"}</td><td>{student.email}</td></tr>)}</tbody></table></div>}</section></section></TeacherShell>;
}
