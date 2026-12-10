"use client";

type Props = {
  page: number;
  limit: number;
  total: number;
  onPage: (page: number) => void;
};

export function PaginationControls({ page, limit, total, onPage }: Props) {
  const totalPages = Math.max(1, Math.ceil(total / limit));
  if (totalPages <= 1) {
    return <p className="panel-note">{total} records</p>;
  }
  return (
    <div className="student-form-actions">
      <button
        type="button"
        className="secondary-button"
        disabled={page <= 1}
        onClick={() => onPage(page - 1)}
      >
        Previous
      </button>
      <span className="panel-note">
        Page {page} of {totalPages} · {total} records
      </span>
      <button
        type="button"
        className="secondary-button"
        disabled={page >= totalPages}
        onClick={() => onPage(page + 1)}
      >
        Next
      </button>
    </div>
  );
}
