'use client';

import Link from 'next/link';
import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/lib/api-client';
import { useTenants, useTransactions } from '@/lib/queries';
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
import { Users, Server, Key, Activity, ArrowRight, Receipt } from 'lucide-react';

interface RecentTx {
  id: string;
  transaction_ref: string;
  tenant_name?: string;
  status: string;
  amount_minor: number;
  currency: string;
  created_at: string;
}

export default function DashboardPage() {
  const tenantsQuery = useTenants();
  const recentQuery = useTransactions({ limit: 5 });

  const tenantList = tenantsQuery.data?.data ?? [];
  const recent: RecentTx[] = (recentQuery.data?.data ?? []) as RecentTx[];

  // Environment and key counts need one request per tenant and per environment.
  // They are derived from the tenant list, so they wait for it.
  const countsQuery = useQuery({
    queryKey: ['dashboard-counts', tenantList.map((t) => t.id).join(',')],
    enabled: tenantList.length > 0,
    queryFn: async () => {
      const envLists = await Promise.all(
        tenantList.map(async (t) => {
          const res = await apiClient.listEnvironments(t.id);
          return (res.data?.data ?? []).map((env) => ({ tenantId: t.id, envId: env.id }));
        })
      );
      const envs = envLists.flat();
      const keyCounts = await Promise.all(
        envs.map(async ({ tenantId, envId }) => {
          const res = await apiClient.listAPIKeys(tenantId, envId);
          return res.data?.total ?? 0;
        })
      );
      return { environments: envs.length, apiKeys: keyCounts.reduce((s, n) => s + n, 0) };
    },
  });

  const isPending = tenantsQuery.isPending || recentQuery.isPending || countsQuery.isPending;
  const isError = tenantsQuery.isError || recentQuery.isError || countsQuery.isError;

  const stats = {
    tenants: tenantsQuery.data?.total ?? 0,
    environments: countsQuery.data?.environments ?? 0,
    apiKeys: countsQuery.data?.apiKeys ?? 0,
    transactions: recentQuery.data?.total ?? 0,
  };

  const retry = () => {
    void tenantsQuery.refetch();
    void recentQuery.refetch();
    void countsQuery.refetch();
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Dashboard"
        description="Overview of tenants, environments and recent activity."
        actions={
          <Link href="/dashboard/transactions" className={cn(buttonVariants({ size: 'sm' }), 'gap-1.5')}>
            View transactions <ArrowRight className="size-4" />
          </Link>
        }
      />

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard label="Total tenants" value={stats.tenants} icon={Users} loading={isPending} hint="all time" />
        <StatCard label="Environments" value={stats.environments} icon={Server} loading={isPending} hint="across tenants" />
        <StatCard label="API keys" value={stats.apiKeys} icon={Key} loading={isPending} hint="active + revoked" />
        <StatCard label="Transactions" value={stats.transactions} icon={Activity} loading={isPending} hint="all time" />
      </div>

      <DataTableCard
        title="Recent transactions"
        description="The latest transactions processed by the platform."
        toolbar={
          <Link href="/dashboard/transactions" className={cn(buttonVariants({ variant: 'outline', size: 'sm' }), 'gap-1.5')}>
            View all <ArrowRight className="size-3.5" />
          </Link>
        }
      >
        {isPending ? (
          <TableLoading label="Loading recent transactions" rows={4} />
        ) : isError ? (
          <TableError what="dashboard data" onRetry={retry} />
        ) : recent.length === 0 ? (
          <EmptyState icon={Receipt} title="No transactions yet" description="Transactions will appear here once processed." />
        ) : (
          <Table>
            <TableHeader>
              <TableRow className="hover:bg-transparent">
                <TableHead className="pl-4">Reference</TableHead>
                <TableHead>Tenant</TableHead>
                <TableHead>Status</TableHead>
                <TableHead className="pr-4 text-right">Amount</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {recent.map((tx) => (
                <TableRow key={tx.id}>
                  <TableCell className="pl-4 font-mono text-xs">{tx.transaction_ref}</TableCell>
                  <TableCell>{tx.tenant_name || <span className="text-muted-foreground">unknown tenant</span>}</TableCell>
                  <TableCell><StatusBadge status={tx.status} /></TableCell>
                  <TableCell className="pr-4 text-right tabular">
                    {new Intl.NumberFormat('en-US', { style: 'currency', currency: tx.currency || 'USD' }).format(tx.amount_minor / 100)}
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
