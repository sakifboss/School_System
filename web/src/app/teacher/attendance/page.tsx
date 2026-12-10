"use client";

import { useCallback, useEffect, useState } from "react";
import { storedToken, storedUserRaw, clearAuth } from "@/lib/auth";
import { useRouter } from "next/navigation";
import { TeacherShell } from "@/components/teacher-shell";
import { apiRequest } from "@/lib/api";

type SchoolClass = { id: number; name: string; section: string; student_count: number };
type Student = { id: number; student_id: string; name: string; class_id: number };
type Attendance = { id: number; student_id: number; date: string; status: "PRESENT" | "ABSENT" | "LATE" | "LEAVE" };
type ClassesResponse = { data: { classes: SchoolClass[] } };
type StudentsResponse = { data: { students: Student[] } };
type AttendanceResponse = { data: { attendance: Attendance[] } };
type StoredUser = { name: string; role: string };

function localDate() {
  const today = new Date();
  return `${today.getFullYear()}-${String(today.getMonth() + 1).padStart(2, "0")}-${String(today.getDate()).padStart(2, "0")}`;
}

export default function TeacherAttendancePage() {
  const router = useRouter();
  const [token, setToken] = useState("");
  const [teacherName, setTeacherName] = useState("");
  const [classes, setClasses] = useState<SchoolClass[]>([]);
  const [selectedClass, setSelectedClass] = useState("");
  const [date, setDate] = useState("");
  const [students, setStudents] = useState<Student[]>([]);
  const [records, setRecords] = useState<Attendance[]>([]);
  const [loading, setLoading] = useState(true);
  const [savingStudent, setSavingStudent] = useState<number | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    const savedToken = storedToken();
    const savedUser = storedUserRaw();
    if (!savedToken || !savedUser) { router.replace("/login"); return; }
    try {
      const user = JSON.parse(savedUser) as StoredUser;
      if (user.role !== "TEACHER") { router.replace("/login"); return; }
      queueMicrotask(() => setTeacherName(user.name));
    } catch { router.replace("/login"); return; }
    queueMicrotask(() => { setDate(localDate()); setToken(savedToken); });
  }, [router]);

  useEffect(() => {
    if (!token) return;
    let active = true;
    async function loadClasses() {
      try {
        const response = await apiRequest<ClassesResponse>("/api/v1/teacher/classes", token);
        if (active) {
          setClasses(response.data.classes);
          if (response.data.classes.length > 0) { setLoading(true); setSelectedClass(String(response.data.classes[0].id)); }
          else setLoading(false);
        }
      } catch (requestError) {
        const message = requestError instanceof Error ? requestError.message : "Could not load assigned classes.";
        if (message.includes("token") || message.includes("authentication")) {
          clearAuth();
          router.replace("/login");
        } else if (active) setError(message);
      }
    }
    void loadClasses();
    return () => { active = false; };
  }, [router, token]);

  const loadRecords = useCallback(async (accessToken: string, classID: string, selectedDate: string) => {
    const [studentsResponse, attendanceResponse] = await Promise.all([
      apiRequest<StudentsResponse>(`/api/v1/teacher/classes/${classID}/students?page=1&limit=100`, accessToken),
      apiRequest<AttendanceResponse>(`/api/v1/attendance/class/${classID}?date=${selectedDate}&page=1&limit=100`, accessToken),
    ]);
    return { students: studentsResponse.data.students, records: attendanceResponse.data.attendance };
  }, []);

  useEffect(() => {
    if (!token || !selectedClass || !date) { queueMicrotask(() => setLoading(false)); return; }
    let active = true;
    queueMicrotask(() => {
      if (!active) return;
      void loadRecords(token, selectedClass, date).then((data) => {
        if (active) { setStudents(data.students); setRecords(data.records); setError(""); }
      }).catch((requestError: unknown) => {
        const message = requestError instanceof Error ? requestError.message : "Could not load attendance.";
        if (message.includes("token") || message.includes("authentication")) {
          clearAuth();
          router.replace("/login");
        } else if (active) setError(message);
      }).finally(() => { if (active) setLoading(false); });
    });
    return () => { active = false; };
  }, [date, loadRecords, router, selectedClass, token]);

  async function markAttendance(student: Student, status: Attendance["status"]) {
    setSavingStudent(student.id);
    setError("");
    try {
      await apiRequest("/api/v1/attendance", token, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ student_id: student.id, date, status }),
      });
      const data = await loadRecords(token, selectedClass, date);
      setStudents(data.students);
      setRecords(data.records);
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : "Could not record attendance.");
    } finally { setSavingStudent(null); }
  }

  function signOut() {
    clearAuth();
    router.replace("/login");
  }

  const recordByStudent = new Map(records.map((record) => [record.student_id, record]));
  const selected = classes.find((schoolClass) => String(schoolClass.id) === selectedClass);

  if (!token) return <main className="loading">Loading attendance…</main>;
  return <TeacherShell active="attendance" name={teacherName} onSignOut={signOut}><section className="content"><span className="eyebrow">Assigned classes</span><h1 className="page-title">Attendance</h1><p className="page-subtitle">View and record attendance for your assigned classes.</p>{error && <div className="form-error" role="alert">{error}</div>}<section className="panel student-record-panel"><div className="teacher-attendance-controls"><label className="field"><span>Class</span><select value={selectedClass} onChange={(event) => { setLoading(true); setSelectedClass(event.target.value); }}><option value="">Select a class</option>{classes.map((schoolClass) => <option key={schoolClass.id} value={schoolClass.id}>{schoolClass.name}{schoolClass.section ? ` - ${schoolClass.section}` : ""}</option>)}</select></label><label className="field"><span>Date</span><input type="date" value={date} max={date || undefined} onChange={(event) => { setLoading(true); setDate(event.target.value); }} /></label><span className="panel-note">{selected ? `${selected.student_count} students in this class` : ""}</span></div>{classes.length === 0 ? <div className="empty-state">No classes assigned. Ask the Admin to assign your classes from Admin → Classes.</div> : loading ? <div className="empty-state">Loading class attendance…</div> : students.length === 0 ? <div className="empty-state">No students are assigned to this class yet.</div> : <><p className="attendance-help">Attendance is saved once per student per date. Contact the Admin if an existing record needs correction.</p><div className="table-scroll"><table className="student-table"><thead><tr><th>Student</th><th>Student ID</th><th>Status</th><th>Record attendance</th></tr></thead><tbody>{students.map((student) => { const record = recordByStudent.get(student.id); return <tr key={student.id}><td>{student.name}</td><td><span className="id-badge">{student.student_id}</span></td><td>{record ? <span className={`attendance-status ${record.status === "PRESENT" ? "present" : record.status === "LATE" ? "late" : record.status === "LEAVE" ? "leave" : "absent"}`}>{record.status}</span> : <span className="panel-note">Not recorded</span>}</td><td>{record ? "—" : <div className="row-actions"><button className="table-action" disabled={savingStudent !== null} onClick={() => void markAttendance(student, "PRESENT")}>{savingStudent === student.id ? "Saving…" : "Present"}</button><button className="table-action danger" disabled={savingStudent !== null} onClick={() => void markAttendance(student, "ABSENT")}>Absent</button><button className="table-action" disabled={savingStudent !== null} onClick={() => void markAttendance(student, "LATE")}>Late</button><button className="table-action" disabled={savingStudent !== null} onClick={() => void markAttendance(student, "LEAVE")}>Leave</button></div>}</td></tr>; })}</tbody></table></div></>}</section></section></TeacherShell>;
}
