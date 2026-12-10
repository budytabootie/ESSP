'use client';

import { useCallback, useEffect, useState } from 'react';
import { apiClient } from '@/lib/api-client';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Button } from '@/components/ui/button';
import { Receipt, Search } from 'lucide-react';
import { PageHeader } from '@/components/page-header';
import { DataTableCard } from '@/components/data-table-card';
import { StatusBadge } from '@/components/status-badge';
import { EmptyState } from '@/components/empty-state';

interface Transaction {
  id: string;
  tenant_id: string;
  tenant_name?: string;
  environment_id: string;
  module_id: string;
  module_code?: string;
  transaction_ref: string;
  provider_ref?: string;
  status: string;
  amount_minor: number;
  currency: string;
  created_at: string;
  updated_at: string;
}

export default function TransactionsPage() {
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [loading, setLoading] = useState(true);
  const [filters, setFilters] = useState({
    tenant_id: '',
    module_id: '',
    status: '',
    page: 1,
    limit: 20,
  });

  const fetchTransactions = useCallback(async () => {
    setLoading(true);
    try {
      const response = await apiClient.listTransactions(filters);
      if (response.success && response.data) {
        setTransactions(response.data.data || []);
      }
    } catch (error) {
      console.error('Failed to fetch transactions:', error);
    } finally {
      setLoading(false);
    }
  }, [filters]);

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void fetchTransactions();
  }, [fetchTransactions]);

  const formatAmount = (amountMinor: number, currency: string) => {
    const amount = amountMinor / 100;
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: currency,
    }).format(amount);
  };

  return (
    <div className="space-y-6">
      <PageHeader title="Transactions" description="Monitor all platform transactions" />

      <DataTableCard
        title="Recent Transactions"
        toolbar={
          <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row sm:items-end">
            <div className="space-y-2">
              <Label htmlFor="tx-status">Status</Label>
              <Select
                value={filters.status}
                onValueChange={(value) => setFilters({ ...filters, status: value || '', page: 1 })}
              >
                <SelectTrigger id="tx-status" className="w-full sm:w-40">
                  <SelectValue placeholder="All statuses" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="">All</SelectItem>
                  <SelectItem value="authorized">Authorized</SelectItem>
                  <SelectItem value="captured">Captured</SelectItem>
                  <SelectItem value="voided">Voided</SelectItem>
                  <SelectItem value="refunded">Refunded</SelectItem>
                  <SelectItem value="failed">Failed</SelectItem>
                  <SelectItem value="pending">Pending</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label htmlFor="tx-tenant">Tenant ID</Label>
              <Input
                id="tx-tenant"
                placeholder="Filter by tenant"
                value={filters.tenant_id}
                onChange={(e) => setFilters({ ...filters, tenant_id: e.target.value, page: 1 })}
                className="w-full sm:w-40"
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="tx-module">Module ID</Label>
              <Input
                id="tx-module"
                placeholder="Filter by module"
                value={filters.module_id}
                onChange={(e) => setFilters({ ...filters, module_id: e.target.value, page: 1 })}
                className="w-full sm:w-40"
              />
            </div>
            <Button onClick={fetchTransactions} className="w-full sm:w-auto">
              <Search className="w-4 h-4 mr-2" />
              Search
            </Button>
          </div>
        }
        footer={
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <p className="text-sm text-muted-foreground">
              Page {filters.page} • {transactions.length} transactions
            </p>
            <div className="flex gap-2">
              <Button
                variant="outline"
                onClick={() => setFilters({ ...filters, page: Math.max(1, filters.page - 1) })}
                disabled={filters.page === 1}
              >
                Previous
              </Button>
              <Button
                variant="outline"
                onClick={() => setFilters({ ...filters, page: filters.page + 1 })}
                disabled={transactions.length < filters.limit}
              >
                Next
              </Button>
            </div>
          </div>
        }
      >
        {loading ? (
          <div className="space-y-2 p-4">
            {Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className="h-9 animate-pulse rounded bg-muted" />
            ))}
          </div>
        ) : transactions.length === 0 ? (
          <EmptyState
            icon={Receipt}
            title="No transactions found"
            description="Try adjusting the filters to see more results."
          />
        ) : (
          <Table>
            <TableHeader>
              <TableRow className="hover:bg-transparent">
                <TableHead className="pl-4">Transaction Ref</TableHead>
                <TableHead>Tenant</TableHead>
                <TableHead>Module</TableHead>
                <TableHead className="text-right">Amount</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Provider Ref</TableHead>
                <TableHead className="pr-4">Created</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {transactions.map((tx) => (
                <TableRow key={tx.id}>
                  <TableCell className="pl-4 font-mono text-sm">{tx.transaction_ref}</TableCell>
                  <TableCell className="text-muted-foreground">{tx.tenant_name}</TableCell>
                  <TableCell>
                    <span className="inline-flex items-center rounded-md border border-border bg-muted px-2 py-0.5 text-xs font-medium text-muted-foreground">
                      {tx.module_code}
                    </span>
                  </TableCell>
                  <TableCell className="tabular text-right font-medium">
                    {formatAmount(tx.amount_minor, tx.currency)}
                  </TableCell>
                  <TableCell>
                    <StatusBadge status={tx.status} />
                  </TableCell>
                  <TableCell className="font-mono text-xs text-muted-foreground">
                    {tx.provider_ref}
                  </TableCell>
                  <TableCell className="pr-4 tabular text-sm text-muted-foreground">
                    {new Date(tx.created_at).toLocaleString()}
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
