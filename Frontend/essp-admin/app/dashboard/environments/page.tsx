'use client';

import { useState } from 'react';
import { apiClient } from '@/lib/api-client';
import { useEnvironments, useTenants } from '@/lib/queries';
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
import { TableLoading } from '@/components/table-loading';
import { TableError } from '@/components/table-error';
import { ConfirmDialog } from '@/components/confirm-dialog';
import toast from 'react-hot-toast';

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
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingEnv, setEditingEnv] = useState<Environment | null>(null);
  const [formData, setFormData] = useState({
    name: '',
    slug: '',
    execution_mode: 'simulation',
    status: 'active',
  });
  const [error, setError] = useState('');
  const [pendingDelete, setPendingDelete] = useState<Environment | null>(null);

  // Environments are created per tenant, so this page keeps the first tenant
  // even when it has none yet: creating one is the page's main action.
  const [pickedTenant, setPickedTenant] = useState('');

  const tenantsQuery = useTenants();
  const tenants: Tenant[] = tenantsQuery.data?.data ?? [];
  const selectedTenant = pickedTenant || tenants[0]?.id || '';
  const setSelectedTenant = setPickedTenant;

  const environmentsQuery = useEnvironments(selectedTenant);
  const environments: Environment[] = environmentsQuery.data?.data ?? [];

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
      await environmentsQuery.refetch();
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

  const handleDelete = async () => {
    if (!pendingDelete) return;
    try {
      await apiClient.deleteEnvironment(selectedTenant, pendingDelete.id);
      toast.success(`Environment "${pendingDelete.name}" deleted`);
      await environmentsQuery.refetch();
    } catch (error) {
      console.error('Failed to delete environment:', error);
      toast.error('Failed to delete environment');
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
        {environmentsQuery.isPending ? (
          <TableLoading label="Loading environments" />
        ) : environmentsQuery.isError ? (
          <TableError what="environments" onRetry={() => environmentsQuery.refetch()} />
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
                      <Button variant="ghost" size="icon-sm" onClick={() => setPendingDelete(env)} aria-label={`Delete environment ${env.name}`}>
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

      <ConfirmDialog
        open={pendingDelete !== null}
        onOpenChange={(open) => { if (!open) setPendingDelete(null); }}
        title="Delete environment"
        description={
          pendingDelete
            ? `This deletes the "${pendingDelete.name}" environment and its API keys, webhooks and provider configs. This cannot be undone.`
            : ''
        }
        onConfirm={handleDelete}
      />
    </div>
  );
}
