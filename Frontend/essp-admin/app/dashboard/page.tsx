'use client';

import Link from 'next/link';
import { useOverview } from '@/lib/queries';
import { PageHeader } from '@/components/page-header';
import { StatCard } from '@/components/stat-card';
import { DataTableCard } from '@/components/data-table-card';
import { StatusBadge } from '@/components/status-badge';
import { EmptyState } from '@/components/empty-state';
import { TableLoading } from '@/components/table-loading';
import { TableError } from '@/components/table-error';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { buttonVariants } from '@/components/ui/button';
import { cn } from 'cn';
import { Users, Boxes, Activity, AlertTriangle, ArrowRight, History } from 'lucide-react';

/**
 * Dashboard overview.
 *
 * The architecture document (section 10.2) defines this screen as: total
 * tenants, active modules, total transactions, transaction success/failure,
 * recent simulation activity. The numbers come from one aggregate endpoint so
 * the client never pages through every row to compute a count.
 */
export default function DashboardPage() {
  const { data, isPending, isError, refetch } = useOverview();

  const stats = {
    tenants: data?.tenants ?? 0,
    activeModules: data?.active_modules ?? 0,
    totalModules: data?.total_modules ?? 0,
    transactions: data?.transactions ?? 0,
    success: data?.success ?? 0,
    failure: data?.failure ?? 0,
  };
  const activity = data?.recent_activity ?? [];

  return (
    <div className="space-y-6">
      <PageHeader
        title="Dashboard"
        description="Platform summary and recent simulation activity."
        actions={
          <Link href="/dashboard/transactions" className={cn(buttonVariants({ size: 'sm' }), 'gap-1.5')}>
            View transactions <ArrowRight className="size-4" />
          </Link>
        }
      />

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          label="Total tenants"
          value={stats.tenants}
          icon={Users}
          loading={isPending}
          hint="all time"
        />
        <StatCard
          label="Active modules"
          value={stats.activeModules}
          icon={Boxes}
          loading={isPending}
          hint={`of ${stats.totalModules} modules`}
        />
        <StatCard
          label="Transactions"
          value={stats.transactions}
          icon={Activity}
          loading={isPending}
          hint="all time"
        />
        <StatCard
          label="Failed transactions"
          value={stats.failure}
          icon={AlertTriangle}
          loading={isPending}
          hint={stats.transactions > 0 ? `${Math.round((stats.failure / stats.transactions) * 100)}% of total` : 'no transactions'}
        />
      </div>

      <DataTableCard
        title="Recent activity"
        description="Newest transactions and administrative actions across the platform."
        toolbar={
          <Link href="/dashboard/audit-logs" className={cn(buttonVariants({ variant: 'outline', size: 'sm' }), 'gap-1.5')}>
            View audit logs <ArrowRight className="size-3.5" />
          </Link>
        }
      >
        {isPending ? (
          <TableLoading label="Loading recent activity" rows={4} />
        ) : isError ? (
          <TableError what="dashboard data" onRetry={() => refetch()} />
        ) : activity.length === 0 ? (
          <EmptyState
            icon={History}
            title="No activity yet"
            description="Transactions and administrative actions will appear here as they happen."
          />
        ) : (
          <Table>
            <TableHeader>
              <TableRow className="hover:bg-transparent">
                <TableHead className="pl-4">Kind</TableHead>
                <TableHead>Reference</TableHead>
                <TableHead>Detail</TableHead>
                <TableHead>Status</TableHead>
                <TableHead className="pr-4 text-right">When</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {activity.map((item) => (
                <TableRow key={`${item.kind}-${item.id}`}>
                  <TableCell className="pl-4">
                    <span className="rounded border border-border bg-muted px-1.5 py-0.5 text-[11px] capitalize text-muted-foreground">
                      {item.kind}
                    </span>
                  </TableCell>
                  <TableCell className="font-mono text-xs">{item.label}</TableCell>
                  <TableCell className="text-muted-foreground">{item.detail || 'none'}</TableCell>
                  <TableCell>
                    {item.status ? (
                      <StatusBadge status={item.status} />
                    ) : (
                      <span className="text-sm text-muted-foreground/70">none</span>
                    )}
                  </TableCell>
                  <TableCell className="pr-4 text-right tabular text-sm text-muted-foreground">
                    {new Date(item.created_at).toLocaleString()}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </DataTableCard>
    </div>
  );
}