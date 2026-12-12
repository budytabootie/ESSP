/**
 * Shared loading row for table pages: skeleton bars plus a text label so the
 * state is perceivable to screen readers, not only visually.
 */
export function TableLoading({ label = 'Loading', rows = 5 }: { label?: string; rows?: number }) {
  return (
    <div className="space-y-2 p-4" role="status" aria-live="polite">
      <span className="sr-only">{label}</span>
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="h-9 animate-pulse rounded bg-muted" aria-hidden="true" />
      ))}
    </div>
  );
}