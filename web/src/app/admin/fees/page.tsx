"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { storedToken, storedUserRaw, clearAuth } from "@/lib/auth";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { apiRequest, fetchAllPages } from "@/lib/api";
import { PaginationControls } from "@/components/pagination-controls";

type Student = { id: number; student_id: string; name: string };
type Fee = { id: number; student_id: number; amount: number; status: "PAID" | "UNPAID"; payment_date: string; due_date: string; payment_method: string; description: string; created_at: string };
type FeeForm = { student_id: string; amount: string; description: string; due_date: string; payment_method: string };
type StoredUser = { name: string; role: string };

const PAGE_SIZE = 20;
const emptyForm: FeeForm = { student_id: "", amount: "", description: "", due_date: "", payment_method: "" };
const paymentMethods = ["CASH", "BKASH", "BANK", "CARD", "OTHER"];
const taka = new Intl.NumberFormat("en-BD", { style: "currency", currency: "BDT", maximumFractionDigits: 2 });

export default function AdminFeesPage() {
  const router = useRouter();
  const token = useRef("");
  const [students, setStudents] = useState<Student[]>([]);
  const [fees, setFees] = useState<Fee[]>([]);
  const [form, setForm] = useState<FeeForm>(emptyForm);
  const [statusFilter, setStatusFilter] = useState("");
  const [overdueOnly, setOverdueOnly] = useState(false);
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [updatingFee, setUpdatingFee] = useState<number | null>(null);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");

  const loadPage = useCallback(async (accessToken: string, pageToLoad: number, status: string, searchTerm: string, overdue: boolean) => {
    try {
      const query = new URLSearchParams({ page: String(pageToLoad), limit: String(PAGE_SIZE) });
      if (status) query.set("status", status);
      if (searchTerm.trim()) query.set("search", searchTerm.trim());
      if (overdue) query.set("overdue", "true");
      const [studentList, feeResponse] = await Promise.all([
        fetchAllPages<Student>("/api/v1/students", accessToken, "students"),
        apiRequest<{ data: { fees: Fee[]; total: number } }>(`/api/v1/fees?${query.toString()}`, accessToken),
      ]);
      setStudents(studentList);
      setFees(feeResponse.data.fees);
      setTotal(feeResponse.data.total ?? feeResponse.data.fees.length);
      setError("");
    } catch (requestError) {
      const message = requestError instanceof Error ? requestError.message : "Could not load fee records.";
      if (message.includes("token") || message.includes("authentication")) {
        clearAuth(); router.replace("/login");
      } else setError(message);
    } finally { setLoading(false); }
  }, [router]);

  useEffect(() => {
    const savedToken = storedToken();
    const savedUser = storedUserRaw();
    if (!savedToken || !savedUser) { router.replace("/login"); return; }
    try { if ((JSON.parse(savedUser) as StoredUser).role !== "ADMIN") { router.replace("/login"); return; } }
    catch { router.replace("/login"); return; }
    token.current = savedToken;
    let active = true;
    queueMicrotask(() => { if (active) void loadPage(savedToken, 1, "", "", false); });
    return () => { active = false; };
  }, [loadPage, router]);

  const firstSearchRun = useRef(true);
  useEffect(() => {
    if (firstSearchRun.current) { firstSearchRun.current = false; return; }
    if (!token.current) return;
    const timer = setTimeout(() => {
      setPage(1);
      void loadPage(token.current, 1, statusFilter, search, overdueOnly);
    }, 300);
    return () => clearTimeout(timer);
  }, [search, loadPage, statusFilter, overdueOnly]);

  async function createFee(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setSaving(true); setError(""); setSuccess("");
    try {
      await apiRequest("/api/v1/fees", token.current, {
        method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ student_id: Number(form.student_id), amount: Number(form.amount), description: form.description.trim(), due_date: form.due_date || undefined, payment_method: form.payment_method || undefined }),
      });
      setForm(emptyForm); setSuccess("Fee record created as unpaid."); await loadPage(token.current, page, statusFilter, search, overdueOnly);
    } catch (requestError) { setError(requestError instanceof Error ? requestError.message : "Could not create fee."); }
    finally { setSaving(false); }
  }

  async function updateStatus(fee: Fee) {
    const status = fee.status === "PAID" ? "UNPAID" : "PAID";
    setUpdatingFee(fee.id); setError(""); setSuccess("");
    try {
      const response = await apiRequest<{ data: Fee }>(`/api/v1/fees/${fee.id}`, token.current, {
        method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ status, payment_method: status === "PAID" ? fee.payment_method : "" }),
      });
      setFees((current) => current.map((item) => item.id === fee.id ? response.data : item));
      setSuccess(status === "PAID" ? "Payment recorded." : "Fee marked unpaid.");
    } catch (requestError) { setError(requestError instanceof Error ? requestError.message : "Could not update payment status."); }
    finally { setUpdatingFee(null); }
  }

  function onOverdueChange(nextOverdue: boolean) {
    setOverdueOnly(nextOverdue);
    setPage(1);
    void loadPage(token.current, 1, statusFilter, search, nextOverdue);
  }

  function signOut() { clearAuth(); router.replace("/login"); }

  const visibleFees = fees;
  function goToPage(nextPage: number) {
    setPage(nextPage);
    void loadPage(token.current, nextPage, statusFilter, search, overdueOnly);
  }
  function onStatusChange(nextStatus: string) {
    setStatusFilter(nextStatus);
    setPage(1);
    void loadPage(token.current, 1, nextStatus, search, overdueOnly);
  }
  const studentFor = (studentID: number) => students.find((student) => student.id === studentID);
  const unpaidTotal = fees.filter((fee) => fee.status === "UNPAID").reduce((sum, fee) => sum + fee.amount, 0);

  return <div className="app-shell"><aside className="sidebar"><div className="brand"><span className="brand-mark">S</span><span>SchoolDesk</span></div><div className="nav-label">Workspace</div><nav>
    <Link className="nav-item" href="/admin/dashboard"><span className="nav-icon">▦</span>Overview</Link><Link className="nav-item" href="/admin/students"><span className="nav-icon">♙</span>Students</Link><Link className="nav-item" href="/admin/teachers"><span className="nav-icon">♧</span>Teachers</Link><Link className="nav-item" href="/admin/classes"><span className="nav-icon">▤</span>Classes</Link><Link className="nav-item" href="/admin/subjects"><span className="nav-icon">▧</span>Subjects</Link><Link className="nav-item" href="/admin/exams"><span className="nav-icon">E</span>Exams</Link><Link className="nav-item" href="/admin/results"><span className="nav-icon">R</span>Results</Link><Link className="nav-item active" href="/admin/fees"><span className="nav-icon">$</span>Fees</Link><Link className="nav-item" href="/admin/notices"><span className="nav-icon">!</span>Notices</Link>
  </nav><div className="sidebar-bottom">School Management System<br />Admin workspace</div></aside><main className="main-panel"><header className="topbar"><span className="topbar-title">Admin / Fees</span><div className="user-chip"><span className="avatar">A</span><span>Administrator</span><button className="logout-button" onClick={signOut}>Sign out</button></div></header>
    <section className="content"><div className="students-heading"><div><span className="eyebrow">School accounts</span><h1 className="page-title">Fees</h1><p className="page-subtitle">Create student fee records and track payments.</p></div></div>
      {error && <div className="form-error" role="alert">{error}</div>}{success && <div className="form-success" role="status">{success}</div>}
      <div className="stats-grid"><article className="stat-card"><span className="stat-label">Fee records</span><strong className="stat-value">{total}</strong><span className="stat-caption">All fee records</span></article><article className="stat-card"><span className="stat-label">Unpaid amount</span><strong className="stat-value">{taka.format(unpaidTotal)}</strong><span className="stat-caption">On this page</span></article></div>
      <section className="panel student-record-panel"><div className="panel-heading"><div><h2 className="panel-title">Create fee</h2><p className="attendance-help">New fee records start as unpaid.</p></div></div>
        <form className="fee-form" onSubmit={(event) => void createFee(event)}><label className="field"><span>Student</span><select required value={form.student_id} onChange={(event) => setForm((current) => ({ ...current, student_id: event.target.value }))}><option value="">Select student</option>{students.map((student) => <option key={student.id} value={student.id}>{student.student_id} · {student.name}</option>)}</select></label><label className="field"><span>Amount (BDT)</span><input required type="number" min="0.01" max="99999999.99" step="0.01" value={form.amount} onChange={(event) => setForm((current) => ({ ...current, amount: event.target.value }))} placeholder="1500" /></label><label className="field"><span>Description</span><input required maxLength={2000} value={form.description} onChange={(event) => setForm((current) => ({ ...current, description: event.target.value }))} placeholder="October tuition fee" /></label><label className="field"><span>Due date</span><input type="date" value={form.due_date} onChange={(event) => setForm((current) => ({ ...current, due_date: event.target.value }))} /></label><label className="field"><span>Payment method</span><select value={form.payment_method} onChange={(event) => setForm((current) => ({ ...current, payment_method: event.target.value }))}><option value="">Not recorded</option>{paymentMethods.map((method) => <option key={method} value={method}>{method}</option>)}</select></label><button className="primary-button" disabled={saving || students.length === 0}>{saving ? "Saving..." : "Create fee"}</button></form>
      </section>
      <section className="panel student-record-panel"><div className="panel-heading"><div><h2 className="panel-title">Fee records</h2><span className="panel-note">{visibleFees.length} shown</span></div><label className="field fee-filter"><span>Search</span><input className="search-input" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search description" aria-label="Search fees" /></label><label className="field fee-filter"><span>Status</span><select value={statusFilter} onChange={(event) => onStatusChange(event.target.value)}><option value="">All</option><option value="UNPAID">Unpaid</option><option value="PAID">Paid</option></select></label><label className="field fee-filter"><span>Due</span><select value={overdueOnly ? "overdue" : ""} onChange={(event) => onOverdueChange(event.target.value === "overdue")}><option value="">All fees</option><option value="overdue">Overdue only</option></select></label></div>
        {loading ? <div className="empty-state">Loading fees...</div> : visibleFees.length === 0 ? <div className="empty-state">No fee records found.</div> : <div className="table-scroll"><table className="student-table"><thead><tr><th>Student</th><th>Description</th><th>Amount</th><th>Status</th><th>Due date</th><th>Payment date</th><th>Method</th><th>Action</th></tr></thead><tbody>{visibleFees.map((fee) => { const student = studentFor(fee.student_id); return <tr key={fee.id}><td>{student ? <>{student.name}<br /><span className="panel-note">{student.student_id}</span></> : `Student #${fee.student_id}`}</td><td>{fee.description}</td><td>{taka.format(fee.amount)}</td><td><span className={`attendance-status ${fee.status === "PAID" ? "present" : "absent"}`}>{fee.status}</span></td><td>{fee.due_date || "—"}{fee.status === "UNPAID" && fee.due_date && fee.due_date < new Date().toISOString().slice(0, 10) ? <span className="attendance-status absent">Overdue</span> : null}</td><td>{fee.payment_date || "—"}</td><td>{fee.payment_method || "—"}</td><td><button className="table-action" disabled={updatingFee !== null} onClick={() => void updateStatus(fee)}>{updatingFee === fee.id ? "Saving..." : fee.status === "PAID" ? "Mark unpaid" : "Record payment"}</button></td></tr>; })}</tbody></table></div>}
        <PaginationControls page={page} limit={PAGE_SIZE} total={total} onPage={goToPage} />
      </section>
    </section></main></div>;
}
