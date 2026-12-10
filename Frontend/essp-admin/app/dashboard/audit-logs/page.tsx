'use client';

import { useEffect, useState, useTransition } from 'react';
import { apiClient } from '@/lib/api-client';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Badge } from '@/components/ui/badge';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Input } from '@/components/ui/input';
import { ScrollText } from 'lucide-react';
import { PageHeader } from '@/components/page-header';
import { DataTableCard } from '@/components/data-table-card';
import { EmptyState } from '@/components/empty-state';

interface AuditLog {
  id: string;
  tenant_id: string | null;
  actor_type: string;
  actor_id: string | null;
  action: string;
  resource_type: string;
  resource_id: string;
  changes: Record<string, unknown> | null;
  ip_address: string;
  created_at: string;
}

export default function AuditLogsPage() {
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [loading, setLoading] = useState(true);
  const [, startTransition] = useTransition();
  const [filterAction, setFilterAction] = useState('');
  const [filterResource, setFilterResource] = useState('');
  const [searchQuery, setSearchQuery] = useState('');

  useEffect(() => {
    let mounted = true;
    const fetchLogs = async () => {
      try {
        const response = await apiClient.listAuditLogs();
        if (mounted && response.success && response.data) {
          const list = response.data.data || [];
          startTransition(() => setLogs(list));
        }
      } catch (error) {
        console.error('Failed to fetch audit logs:', error);
      } finally {
        if (mounted) setLoading(false);
      }
    };

    fetchLogs();
    return () => { mounted = false; };
  }, []);

  const filteredLogs = logs.filter((log) => {
    const actionMatch = !filterAction || log.action === filterAction;
    const resourceMatch = !filterResource || log.resource_type === filterResource;
    const query = searchQuery.toLowerCase();
    const searchMatch = !query ||
      log.actor_type.toLowerCase().includes(query) ||
      (log.resource_id ?? '').toLowerCase().includes(query) ||
      (log.ip_address ?? '').includes(searchQuery);
    return actionMatch && resourceMatch && searchMatch;
  });

  const uniqueActions = Array.from(new Set(logs.map(l => l.action)));
  const uniqueResources = Array.from(new Set(logs.map(l => l.resource_type)));

  const getActionBadge = (action: string) => {
    const variants: Record<string, 'default' | 'destructive' | 'secondary'> = {
      create: 'default',
      update: 'secondary',
      delete: 'destructive',
    };
    return variants[action] || 'secondary';
  };

  return (
    <div className="space-y-6">
      <PageHeader title="Audit Logs" description="View all administrative actions and system events" />

      <DataTableCard
        title={`Activity Log (${filteredLogs.length})`}
        toolbar={
          <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row sm:items-end">
            <div className="space-y-2">
              <Label htmlFor="audit-search">Search</Label>
              <Input
                id="audit-search"
                placeholder="Username, resource ID, IP..."
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                className="w-full sm:w-52"
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="audit-action">Action</Label>
              <Select value={filterAction} onValueChange={(value) => setFilterAction(value || '')}>
                <SelectTrigger id="audit-action" className="w-full sm:w-40">
                  <SelectValue placeholder="All actions" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="">All</SelectItem>
                  {uniqueActions.map((action) => (
                    <SelectItem key={action} value={action}>
                      {action}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label htmlFor="audit-resource">Resource Type</Label>
              <Select value={filterResource} onValueChange={(value) => setFilterResource(value || '')}>
                <SelectTrigger id="audit-resource" className="w-full sm:w-40">
                  <SelectValue placeholder="All resources" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="">All</SelectItem>
                  {uniqueResources.map((resource) => (
                    <SelectItem key={resource} value={resource}>
                      {resource}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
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
        ) : filteredLogs.length === 0 ? (
          <EmptyState
            icon={ScrollText}
            title="No audit logs found"
            description="Actions and system events will appear here."
          />
        ) : (
          <Table>
            <TableHeader>
              <TableRow className="hover:bg-transparent">
                <TableHead className="pl-4">Timestamp</TableHead>
                <TableHead>Actor</TableHead>
                <TableHead>Action</TableHead>
                <TableHead>Resource</TableHead>
                <TableHead>Resource ID</TableHead>
                <TableHead className="pr-4">IP Address</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {filteredLogs.map((log) => (
                <TableRow key={log.id}>
                  <TableCell className="tabular pl-4 text-sm text-muted-foreground">
                    {new Date(log.created_at).toLocaleString()}
                  </TableCell>
                  <TableCell className="font-medium">{log.actor_type}</TableCell>
                  <TableCell>
                    <Badge variant={getActionBadge(log.action)}>
                      {log.action}
                    </Badge>
                  </TableCell>
                  <TableCell className="font-mono text-sm">{log.resource_type}</TableCell>
                  <TableCell className="font-mono text-xs text-muted-foreground">
                    {log.resource_id ? `${log.resource_id.slice(0, 8)}…` : '—'}
                  </TableCell>
                  <TableCell className="pr-4 text-sm text-muted-foreground">{log.ip_address || '—'}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </DataTableCard>
    </div>
  );
}
