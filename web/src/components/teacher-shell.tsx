"use client";

import type { ReactNode } from "react";
import Link from "next/link";

export function TeacherShell({ name, onSignOut, children }: { name: string; onSignOut: () => void; children: ReactNode }) {
  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand"><span className="brand-mark">S</span><span>SchoolDesk</span></div>
        <div className="nav-label">Workspace</div>
        <nav><Link className="nav-item active" href="/teacher/dashboard"><span className="nav-icon">▦</span>Overview</Link></nav>
        <div className="sidebar-bottom">Teacher portal<br />School information</div>
      </aside>
      <main className="main-panel">
        <header className="topbar"><span className="topbar-title">Teacher / Overview</span><div className="user-chip"><span className="avatar">{name.slice(0, 1).toUpperCase()}</span><span>{name}</span><button className="logout-button" onClick={onSignOut}>Sign out</button></div></header>
        {children}
      </main>
    </div>
  );
}
