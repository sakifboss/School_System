"use client";

export type Notice = { id: number; title: string; content: string; created_at: string };

export function NoticeList({ notices, emptyMessage = "No notices have been published yet." }: { notices: Notice[]; emptyMessage?: string }) {
  if (notices.length === 0) return <div className="empty-state">{emptyMessage}</div>;
  return <div className="notice-list">{notices.map((notice) => <details className="notice-card" key={notice.id}>
    <summary><span className="notice-summary"><strong>{notice.title}</strong><span>{new Date(notice.created_at).toLocaleString("en-BD", { timeZone: "Asia/Dhaka" })}</span></span><span className="notice-expand">Read notice</span></summary>
    <div className="notice-content">{notice.content}</div>
  </details>)}</div>;
}
