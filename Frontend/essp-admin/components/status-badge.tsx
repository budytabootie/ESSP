import { cn } from 'cn';

type Tone = 'neutral' | 'success' | 'warning' | 'danger' | 'info';

const tones: Record<Tone, string> = {
  neutral: 'border-border bg-muted text-muted-foreground',
  success: 'border-badge-success-fg/25 bg-badge-success-bg text-badge-success-fg',
  warning: 'border-badge-warning-fg/25 bg-badge-warning-bg text-badge-warning-fg',
  danger: 'border-badge-danger-fg/25 bg-badge-danger-bg text-badge-danger-fg',
  info: 'border-badge-info-fg/25 bg-badge-info-bg text-badge-info-fg',
};

const map: Record<string, Tone> = {
  active: 'success',
  published: 'success',
  captured: 'success',
  authorized: 'info',
  pending: 'warning',
  suspended: 'warning',
  processing: 'warning',
  draft: 'neutral',
  disabled: 'neutral',
  inactive: 'neutral',
  archived: 'neutral',
  refunded: 'warning',
  voided: 'neutral',
  revoked: 'danger',
  failed: 'danger',
  expired: 'danger',
};

/** Outline-style status pill in shadcn dashboard chrome. */
export function StatusBadge({ status, className }: { status: string; className?: string }) {
  const tone = map[status?.toLowerCase?.()] ?? 'neutral';
  return (
    <span
      className={cn(
        'inline-flex items-center rounded-md border px-2 py-0.5 text-xs font-medium capitalize',
        tones[tone],
        className
      )}
    >
      {status?.replace(/_/g, ' ')}
    </span>
  );
}