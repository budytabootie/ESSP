'use client';

import { AlertTriangle, RefreshCw } from 'lucide-react';
import { Button } from '@/components/ui/button';

/**
 * Inline error state for table pages. Names what failed and offers the retry,
 * so a failed fetch is distinguishable from an empty result.
 */
export function TableError({
  what,
  onRetry,
}: {
  what: string;
  onRetry?: () => void;
}) {
  return (
    <div className="flex flex-col items-center gap-3 px-6 py-12 text-center" role="alert">
      <span className="flex size-10 items-center justify-center rounded-full bg-badge-danger-bg text-badge-danger-fg">
        <AlertTriangle className="size-5" aria-hidden="true" />
      </span>
      <div className="space-y-1">
        <p className="text-sm font-medium text-foreground">Could not load {what}</p>
        <p className="max-w-sm text-sm text-muted-foreground">
          The request failed. Check that the API is reachable, then try again.
        </p>
      </div>
      {onRetry && (
        <Button variant="outline" size="sm" onClick={onRetry} className="gap-1.5">
          <RefreshCw className="size-3.5" aria-hidden="true" />
          Try again
        </Button>
      )}
    </div>
  );
}