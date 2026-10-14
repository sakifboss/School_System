"use client";

import type { ReactNode } from "react";
import Link from "next/link";

type StudentShellProps = {
  active: "dashboard" | "profile" | "attendance" | "results" | "fees" | "notices";
  studentName: string;
  onSignOut: () => void;
  children: ReactNode;
};

const links = [
  { id: "dashboard", href: "/student/dashboard", label: "Overview", icon: "▦" },
  { id: "profile", href: "/student/profile", label: "My profile", icon: "♙" },
  { id: "attendance", href: "/student/attendance", label: "Attendance", icon: "✓" },
  { id: "results", href: "/student/results", label: "Results", icon: "◷" },
  { id: "fees", href: "/student/fees", label: "Fees", icon: "$" },
  { id: "notices", href: "/student/notices", label: "Notices", icon: "!" },
] as const;

export function StudentShell({ active, studentName, onSignOut, children }: StudentShellProps) {
  const initial = studentName.trim().slice(0, 1).toUpperCase() || "S";

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand"><span className="brand-mark">S</span><span>SchoolDesk</span></div>
        <div className="nav-label">My school</div>
        <nav>{links.map((link) => <Link key={link.id} className={`nav-item${active === link.id ? " active" : ""}`} href={link.href}><span className="nav-icon">{link.icon}</span>{link.label}</Link>)}</nav>
        <div className="sidebar-bottom">Student portal<br />Your school information</div>
      </aside>
      <main className="main-panel">
        <header className="topbar"><span className="topbar-title">Student / {links.find((link) => link.id === active)?.label}</span><div className="user-chip"><span className="avatar">{initial}</span><span>{studentName}</span><button className="logout-button" onClick={onSignOut}>Sign out</button></div></header>
        {children}
      </main>
    </div>
  );
}

