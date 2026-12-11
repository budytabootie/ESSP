'use client';

import { useEffect, useState, useTransition } from 'react';
import { apiClient } from '@/lib/api-client';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Plus, Pencil, Trash2, Server } from 'lucide-react';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { PageHeader } from '@/components/page-header';
import { DataTableCard } from '@/components/data-table-card';
import { StatusBadge } from '@/components/status-badge';
import { EmptyState } from '@/components/empty-state';

interface Tenant {
  id: string;
  name: string;
  slug: string;
}

interface Environment {
  id: string;
  tenant_id: string;
  name: string;
  slug: string;
  execution_mode: string;
  status: string;
  settings: string;
  created_at: string;
  updated_at: string;
}

export default function EnvironmentsPage() {
  const [tenants, setTenants] = useState<Tenant[]>([]);
  const [environments, setEnvironments] = useState<Environment[]>([]);
  const [selectedTenant, setSelectedTenant] = useState('');
  const [isPending, startTransition] = useTransition();
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingEnv, setEditingEnv] = useState<Environment | null>(null);
  const [formData, setFormData] = useState({
    name: '',
    slug: '',
    execution_mode: 'simulation',
    status: 'active',
  });
  const [error, setError] = useState('');

  // Fetch tenants and first tenant's environments in parallel
  useEffect(() => {
    let mounted = true;
    const fetchInitialData = async () => {
      try {
        const tenantsRes = await apiClient.listTenants(1, 100);

        if (!mounted) return;

        if (tenantsRes.success && tenantsRes.data) {
          const tenantList = tenantsRes.data.data || [];
          setTenants(tenantList);
          if (tenantList.length > 0) {
            // Environments are created per tenant, so select the first tenant
            // even when it has none yet — that is the page's main action.
            const firstTenantId = tenantList[0].id;
            startTransition(() => setSelectedTenant(firstTenantId));

            const envsRes = await apiClient.listEnvironments(firstTenantId);
            if (mounted && envsRes.success && envsRes.data) {
              setEnvironments(envsRes.data.data || []);
            }
          }
        }
      } catch (error) {
        console.error('Failed to fetch initial data:', error);
      }
    };

    fetchInitialData();
    return () => { mounted = false; };
  }, []);

  useEffect(() => {
    if (selectedTenant) {
      let mounted = true;
      const fetchEnvironments = async () => {
        try {
          const response = await apiClient.listEnvironments(selectedTenant);
          if (mounted && response.success && response.data) {
            setEnvironments(response.data.data || []);
          }
        } catch (error) {
          console.error('Failed to fetch environments:', error);
        }
      };

      fetchEnvironments();
      return () => { mounted = false; };
    }
  }, [selectedTenant]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');

    if (!selectedTenant) {
      setError('Please select a tenant');
      return;
    }

    try {
      if (editingEnv) {
        await apiClient.updateEnvironment(selectedTenant, editingEnv.id, { ...formData, settings: {} });
      } else {
        await apiClient.createEnvironment(selectedTenant, { ...formData, settings: {} });
      }
      setDialogOpen(false);
      setFormData({ name: '', slug: '', execution_mode: 'simulation', status: 'active' });
      setEditingEnv(null);
      // Refresh list
      const response = await apiClient.listEnvironments(selectedTenant);
      if (response.success && response.data) {
        setEnvironments(response.data.data || []);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Operation failed');
    }
  };

  const handleEdit = (env: Environment) => {
    setEditingEnv(env);
    setFormData({
      name: env.name,
      slug: env.slug,
      execution_mode: env.execution_mode,
      status: env.status,
    });
    setDialogOpen(true);
  };

  const handleDelete = async (envId: string) => {
    if (confirm('Are you sure you want to delete this environment?')) {
      try {
        await apiClient.deleteEnvironment(selectedTenant, envId);
        const response = await apiClient.listEnvironments(selectedTenant);
        if (response.success && response.data) {
          setEnvironments(response.data.data || []);
        }
      } catch (error) {
        console.error('Failed to delete environment:', error);
      }
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Environments"
        description="Manage environments for your tenants."
        actions={
          <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
            <DialogTrigger asChild>
              <Button onClick={() => { setEditingEnv(null); setFormData({ name: '', slug: '', execution_mode: 'simulation', status: 'active' }); }}>
                <Plus className="w-4 h-4" />
                New Environment
              </Button>
            </DialogTrigger>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>{editingEnv ? 'Edit Environment' : 'Create Environment'}</DialogTitle>
            </DialogHeader>
            <form onSubmit={handleSubmit} className="space-y-4">
              {error && (
                <Alert variant="destructive">
                  <AlertDescription>{error}</AlertDescription>
                </Alert>
              )}
              <div className="space-y-2">
                <Label htmlFor="name">Name</Label>
                <Select value={formData.name} onValueChange={(value) => setFormData({ ...formData, name: value || '' })}>
                  <SelectTrigger aria-label="Environment name">
                    <SelectValue placeholder="Select environment" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="development">Development</SelectItem>
                    <SelectItem value="testing">Testing</SelectItem>
                    <SelectItem value="demo">Demo</SelectItem>
                    <SelectItem value="sandbox">Sandbox</SelectItem>
                    <SelectItem value="production">Production</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-2">
                <Label htmlFor="slug">Slug</Label>
                <Input
                  id="slug"
                  value={formData.slug}
                  onChange={(e) => setFormData({ ...formData, slug: e.target.value })}
                  placeholder="prod"
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="execution_mode">Execution Mode</Label>
                <Select value={formData.execution_mode} onValueChange={(value) => setFormData({ ...formData, execution_mode: value || '' })}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="simulation">Simulation</SelectItem>
                    <SelectItem value="provider_sandbox">Provider Sandbox</SelectItem>
                    <SelectItem value="live">Live</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-2">
                <Label htmlFor="status">Status</Label>
                <Select value={formData.status} onValueChange={(value) => setFormData({ ...formData, status: value || '' })}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="active">Active</SelectItem>
                    <SelectItem value="disabled">Disabled</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="flex justify-end space-x-2">
                <Button type="button" variant="outline" onClick={() => setDialogOpen(false)}>
                  Cancel
                </Button>
                <Button type="submit">
                  {editingEnv ? 'Update' : 'Create'}
                </Button>
              </div>
            </form>
          </DialogContent>
          </Dialog>
        }
      />

      <DataTableCard
        title="Environments"
        description="Environments for the selected tenant."
        toolbar={
          <div className="flex items-center gap-2">
            <span className="text-sm text-muted-foreground">Tenant</span>
            <Select value={selectedTenant} onValueChange={(value) => setSelectedTenant(value || '')}>
              <SelectTrigger className="w-52">
                <SelectValue>
                  {(value: string) => tenants.find((t) => t.id === value)?.name ?? 'Select tenant'}
                </SelectValue>
              </SelectTrigger>
              <SelectContent>
                {tenants.map((tenant) => (
                  <SelectItem key={tenant.id} value={tenant.id}>
                    {tenant.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        }
      >
        {isPending && environments.length === 0 ? (
          <div className="space-y-2 p-4">
            {Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className="h-9 animate-pulse rounded bg-muted" />
            ))}
          </div>
        ) : environments.length === 0 ? (
          <EmptyState icon={Server} title="No environments found" description="Create an environment for the selected tenant." />
        ) : (
          <Table>
            <TableHeader>
              <TableRow className="hover:bg-transparent">
                <TableHead className="pl-4">Name</TableHead>
                <TableHead>Slug</TableHead>
                <TableHead>Execution Mode</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="pr-4 text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {environments.map((env) => (
                <TableRow key={env.id}>
                  <TableCell className="pl-4 font-medium capitalize">{env.name}</TableCell>
                  <TableCell className="text-muted-foreground">{env.slug}</TableCell>
                  <TableCell>
                    <span className="rounded-md border border-border bg-muted px-2 py-0.5 text-xs capitalize text-muted-foreground">
                      {env.execution_mode.replace(/_/g, ' ')}
                    </span>
                  </TableCell>
                  <TableCell>
                    <StatusBadge status={env.status} />
                  </TableCell>
                  <TableCell className="tabular text-muted-foreground">{new Date(env.created_at).toLocaleDateString()}</TableCell>
                  <TableCell className="pr-4 text-right">
                    <div className="flex justify-end gap-1">
                      <Button variant="ghost" size="icon-sm" onClick={() => handleEdit(env)} aria-label="Edit environment">
                        <Pencil className="w-4 h-4" aria-hidden="true" />
                      </Button>
                      <Button variant="ghost" size="icon-sm" onClick={() => handleDelete(env.id)} aria-label="Delete environment">
                        <Trash2 className="w-4 h-4" aria-hidden="true" />
                      </Button>
                    </div>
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
