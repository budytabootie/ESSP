'use client';

import { useWebhookDeliveries } from '@/lib/queries';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { StatusBadge } from '@/components/status-badge';
import { EmptyState } from '@/components/empty-state';
import { TableLoading } from '@/components/table-loading';
import { TableError } from '@/components/table-error';
import { Send } from 'lucide-react';

/**
 * Delivery history for one webhook endpoint: attempt number, result, response
 * status and the failure message, which the architecture document lists under
 * Webhook Monitoring.
 */
export function WebhookDeliveriesDialog({
  open,
  onOpenChange,
  webhook,
  tenantId,
  envId,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  webhook: { id: string; name: string } | null;
  tenantId: string;
  envId: string;
}) {
  const { data, isPending, isError, refetch } = useWebhookDeliveries(
    open ? tenantId : null,
    open ? envId : null,
    open ? (webhook?.id ?? null) : null
  );
  const deliveries = data?.data ?? [];

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-3xl">
        <DialogHeader>
          <DialogTitle>Delivery history</DialogTitle>
          <DialogDescription>
            {webhook ? `Every attempt to deliver events to "${webhook.name}".` : ''}
          </DialogDescription>
        </DialogHeader>

        {isPending ? (
          <TableLoading label="Loading deliveries" rows={3} />
        ) : isError ? (
          <TableError what="deliveries" onRetry={() => refetch()} />
        ) : deliveries.length === 0 ? (
          <EmptyState
            icon={Send}
            title="No deliveries yet"
            description="Once an event matches this endpoint's subscription, each attempt appears here."
          />
        ) : (
          <div className="max-h-[60vh] overflow-y-auto rounded-lg border border-border">
            <Table>
              <TableHeader>
                <TableRow className="hover:bg-transparent">
                  <TableHead className="pl-4">Attempt</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Response</TableHead>
                  <TableHead>Failure</TableHead>
                  <TableHead className="pr-4 text-right">When</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {deliveries.map((d) => (
                  <TableRow key={d.id}>
                    <TableCell className="pl-4 tabular text-muted-foreground">#{d.attempt_number}</TableCell>
                    <TableCell>
                      <StatusBadge status={d.status} />
                    </TableCell>
                    <TableCell className="tabular text-muted-foreground">
                      {d.response_status ? d.response_status : <span className="text-muted-foreground/70">none</span>}
                    </TableCell>
                    <TableCell className="max-w-[16rem] truncate text-sm text-muted-foreground">
                      {d.error_message || <span className="text-muted-foreground/70">none</span>}
                    </TableCell>
                    <TableCell className="pr-4 text-right tabular text-sm text-muted-foreground">
                      {d.delivered_at
                        ? new Date(d.delivered_at).toLocaleString()
                        : new Date(d.created_at).toLocaleString()}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}