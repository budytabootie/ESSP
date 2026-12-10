'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { apiClient } from '@/lib/api-client';
import { PageHeader } from '@/components/page-header';
import { StatCard } from '@/components/stat-card';
import { DataTableCard } from '@/components/data-table-card';
import { StatusBadge } from '@/components/status-badge';
import { EmptyState } from '@/components/empty-state';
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
  const [stats, setStats] = useState({ tenants: 0, environments: 0, apiKeys: 0, transactions: 0 });
  const [recent, setRecent] = useState<RecentTx[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let mounted = true;
    const fetchAll = async () => {
      try {
        const [tenantsRes, txRes] = await Promise.all([
          apiClient.listTenants(1, 100),
          apiClient.listTransactions({ limit: 5 }),
        ]);
        if (!mounted) return;

        const tenantList = tenantsRes.data?.data ?? [];
        const environments = await Promise.all(
          tenantList.map((t) => apiClient.listEnvironments(t.id).then((r) => r.data?.data ?? []))
        );
        const envs = environments.flat();
        const keyCounts = await Promise.all(
          envs.flatMap((env) => {
            const tenant = tenantList.find((t) => t.id === env.tenant_id);
            return tenant ? [apiClient.listAPIKeys(tenant.id, env.id).then((r) => r.data?.total ?? 0)] : [];
          })
        );
        if (!mounted) return;

        setStats({
          tenants: tenantsRes.data?.total ?? 0,
          environments: envs.length,
          apiKeys: keyCounts.reduce((s, n) => s + n, 0),
          transactions: txRes.data?.total ?? 0,
        });
        setRecent((txRes.data?.data ?? []) as RecentTx[]);
      } catch (error) {
        console.error('Failed to fetch dashboard data:', error);
      } finally {
        if (mounted) setLoading(false);
      }
    };
    fetchAll();
    return () => { mounted = false; };
  }, []);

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
        <StatCard label="Total tenants" value={stats.tenants} icon={Users} loading={loading} hint="all time" />
        <StatCard label="Environments" value={stats.environments} icon={Server} loading={loading} hint="across tenants" />
        <StatCard label="API keys" value={stats.apiKeys} icon={Key} loading={loading} hint="active + revoked" />
        <StatCard label="Transactions" value={stats.transactions} icon={Activity} loading={loading} hint="all time" />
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
        {loading ? (
          <div className="space-y-2 p-4">
            {Array.from({ length: 4 }).map((_, i) => (
              <div key={i} className="h-9 animate-pulse rounded bg-muted" />
            ))}
          </div>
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
                  <TableCell>{tx.tenant_name || '—'}</TableCell>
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
