import { cn } from 'cn';
import type { LucideIcon } from 'lucide-react';
import { ArrowDownRight, ArrowUpRight } from 'lucide-react';

interface StatCardProps {
  label: string;
  value: number | string;
  icon: LucideIcon;
  hint?: string;
  delta?: { value: number; direction: 'up' | 'down' };
  loading?: boolean;
  className?: string;
}

/** shadcn-dashboard style metric card: label + big number + icon chip. */
export function StatCard({ label, value, icon: Icon, hint, delta, loading, className }: StatCardProps) {
  return (
    <div className={cn('rounded-xl border border-border bg-card p-5 text-card-foreground shadow-sm', className)}>
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="text-sm text-muted-foreground">{label}</p>
          <p className="mt-1.5 font-heading text-2xl font-semibold tabular tracking-tight text-foreground">
            {loading ? <span className="inline-block h-7 w-14 animate-pulse rounded bg-muted align-middle" /> : value}
          </p>
        </div>
        <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground">
          <Icon className="size-4" aria-hidden="true" />
        </span>
      </div>
      {(hint || delta) && (
        <div className="mt-3 flex items-center gap-1.5 text-xs">
          {delta && (
            <span
              className={cn(
                'inline-flex items-center gap-0.5 rounded-full px-1.5 py-0.5 font-medium',
                delta.direction === 'up'
                  ? 'bg-badge-success-bg text-badge-success-fg'
                  : 'bg-badge-danger-bg text-badge-danger-fg'
              )}
            >
              {delta.direction === 'up' ? (
                <ArrowUpRight className="size-3" aria-hidden="true" />
              ) : (
                <ArrowDownRight className="size-3" aria-hidden="true" />
              )}
              {delta.value}%
            </span>
          )}
          {hint && <span className="text-muted-foreground">{hint}</span>}
        </div>
      )}
    </div>
  );
}
