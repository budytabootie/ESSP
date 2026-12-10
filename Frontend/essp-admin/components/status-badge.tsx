import { cn } from 'cn';

type Tone = 'neutral' | 'success' | 'warning' | 'danger' | 'info';

const tones: Record<Tone, string> = {
  neutral: 'border-border bg-muted text-muted-foreground',
  success: 'border-success/25 bg-success/10 text-success',
  warning: 'border-warning/30 bg-warning/15 text-warning-foreground',
  danger: 'border-destructive/25 bg-destructive/10 text-destructive',
  info: 'border-info/25 bg-info/10 text-info',
};

const map: Record<string, Tone> = {
  active: 'success',
  published: 'success',
  captured: 'success',
  authorized: 'info',
  pending: 'warning',
  suspended: 'warning',
  refunded: 'warning',
  processing: 'warning',
  draft: 'neutral',
  disabled: 'neutral',
  inactive: 'neutral',
  archived: 'neutral',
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
