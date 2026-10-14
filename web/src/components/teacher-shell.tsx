"use client";

import type { ReactNode } from "react";
import Link from "next/link";

const links = [
  { id: "dashboard", href: "/teacher/dashboard", label: "Overview", icon: "▦" },
  { id: "students", href: "/teacher/students", label: "My students", icon: "♙" },
  { id: "attendance", href: "/teacher/attendance", label: "Attendance", icon: "✓" },
  { id: "assessments", href: "/teacher/assessments", label: "Assessments", icon: "A+" },
  { id: "results", href: "/teacher/results", label: "Results", icon: "R" },
  { id: "notices", href: "/teacher/notices", label: "Notices", icon: "!" },
] as const;

export function TeacherShell({ active, name, onSignOut, children }: { active: (typeof links)[number]["id"]; name: string; onSignOut: () => void; children: ReactNode }) {
  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand"><span className="brand-mark">S</span><span>SchoolDesk</span></div>
        <div className="nav-label">Workspace</div>
        <nav>{links.map((link) => <Link key={link.id} className={`nav-item${active === link.id ? " active" : ""}`} href={link.href}><span className="nav-icon">{link.icon}</span>{link.label}</Link>)}</nav>
        <div className="sidebar-bottom">Teacher portal<br />School information</div>
      </aside>
      <main className="main-panel">
        <header className="topbar"><span className="topbar-title">Teacher / {links.find((link) => link.id === active)?.label}</span><div className="user-chip"><span className="avatar">{name.slice(0, 1).toUpperCase()}</span><span>{name}</span><button className="logout-button" onClick={onSignOut}>Sign out</button></div></header>
        {children}
      </main>
    </div>
  );
}
