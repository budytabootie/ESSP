'use client';

import { useState } from 'react';
import { apiClient } from '@/lib/api-client';
import {
  useEnvironments,
  useInitialScope,
  useProviderConfigs,
  useProviders,
  useTenants,
} from '@/lib/queries';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Plus, Pencil, Trash2, SlidersHorizontal } from 'lucide-react';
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
}

interface Environment {
  id: string;
  name: string;
}

interface Provider {
  id: string;
  code: string;
  name: string;
}

interface ProviderConfig {
  id: string;
  tenant_id: string;
  environment_id: string;
  provider_id: string;
  configuration: Record<string, unknown>;
  status: string;
  created_at: string;
  updated_at: string;
  provider_code?: string;
}

export default function ProviderConfigsPage() {
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingConfig, setEditingConfig] = useState<ProviderConfig | null>(null);
  const [formData, setFormData] = useState({
    module_id: '',
    provider_id: '',
    configuration: '{}',
    status: 'active',
  });
  const [error, setError] = useState('');
  const [pendingDelete, setPendingDelete] = useState<ProviderConfig | null>(null);

  const [pickedTenant, setPickedTenant] = useState('');
  const [pickedEnv, setPickedEnv] = useState('');

  const tenantsQuery = useTenants();
  const tenants: Tenant[] = tenantsQuery.data?.data ?? [];
  const initialQuery = useInitialScope(tenants);

  const selectedTenant = pickedTenant || initialQuery.data?.tenant.id || '';
  const environmentsQuery = useEnvironments(selectedTenant);
  const environments: Environment[] = pickedTenant
    ? (environmentsQuery.data?.data ?? [])
    : (initialQuery.data?.environments ?? []);
  const selectedEnv = pickedEnv || initialQuery.data?.environment.id || '';

  const providersQuery = useProviders();
  const providers: Provider[] = providersQuery.data?.data ?? [];

  const configsQuery = useProviderConfigs(selectedTenant, selectedEnv);
  const configs: ProviderConfig[] = configsQuery.data?.data ?? [];

  const setSelectedTenant = (id: string) => {
    setPickedTenant(id);
    setPickedEnv('');
  };
  const setSelectedEnv = setPickedEnv;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');

    if (!selectedTenant || !selectedEnv) {
      setError('Please select a tenant and environment');
      return;
    }

    try {
      let configuration: Record<string, unknown> = {};
      try {
        configuration = JSON.parse(formData.configuration);
      } catch {
        setError('Invalid JSON in config data');
        return;
      }

      if (editingConfig) {
        await apiClient.updateProviderConfig(selectedTenant, selectedEnv, editingConfig.id, {
          status: formData.status,
          configuration,
        });
      } else {
        await apiClient.createProviderConfig(selectedTenant, selectedEnv, {
          provider_id: formData.provider_id,
          configuration,
        });
      }

      setDialogOpen(false);
      setFormData({ module_id: '', provider_id: '', configuration: '{}', status: 'active' });
      setEditingConfig(null);
      await configsQuery.refetch();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Operation failed');
    }
  };

  const handleEdit = (config: ProviderConfig) => {
    setEditingConfig(config);
    setFormData({
      module_id: '',
      provider_id: config.provider_id,
      configuration: JSON.stringify(config.configuration ?? {}, null, 2),
      status: config.status,
    });
    setDialogOpen(true);
  };

  const handleDelete = async () => {
    if (!pendingDelete) return;
    try {
      await apiClient.deleteProviderConfig(selectedTenant, selectedEnv, pendingDelete.id);
      toast.success('Provider config deleted');
      await configsQuery.refetch();
    } catch (error) {
      console.error('Failed to delete config:', error);
      toast.error('Failed to delete provider config');
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Provider Configurations"
        description="Manage provider configurations per environment."
        actions={
          <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
            <DialogTrigger asChild>
              <Button onClick={() => { setEditingConfig(null); setFormData({ module_id: '', provider_id: '', configuration: '{}', status: 'active' }); }}>
                <Plus className="w-4 h-4" />
                New Config
              </Button>
            </DialogTrigger>
          <DialogContent className="max-w-2xl">
            <DialogHeader>
              <DialogTitle>{editingConfig ? 'Edit Config' : 'Create Config'}</DialogTitle>
            </DialogHeader>
            <form onSubmit={handleSubmit} className="space-y-4">
              {error && (
                <Alert variant="destructive">
                  <AlertDescription>{error}</AlertDescription>
                </Alert>
              )}
              <div className="space-y-2">
                <Label htmlFor="provider_id">Provider</Label>
                <Select value={formData.provider_id} onValueChange={(value) => setFormData({ ...formData, provider_id: value || '' })}>
                  <SelectTrigger>
                    <SelectValue placeholder="Select provider" />
                  </SelectTrigger>
                  <SelectContent>
                    {providers.map((provider) => (
                      <SelectItem key={provider.id} value={provider.id}>
                        {provider.name} ({provider.code})
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-2">
                <Label htmlFor="configuration">Config Data (JSON)</Label>
                <textarea
                  id="configuration"
                  value={formData.configuration}
                  onChange={(e) => setFormData({ ...formData, configuration: e.target.value })}
                  className="w-full h-32 px-3 py-2 border rounded-md font-mono text-sm"
                  placeholder='{"api_key": "..."}'
                  required
                />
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
                  {editingConfig ? 'Update' : 'Create'}
                </Button>
              </div>
            </form>
          </DialogContent>
          </Dialog>
        }
      />

      <DataTableCard
        title="Provider Configurations"
        description="Configurations for the selected tenant and environment."
        toolbar={
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
            <Select value={selectedTenant} onValueChange={(value) => setSelectedTenant(value || '')}>
              <SelectTrigger className="w-48">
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
            <Select value={selectedEnv} onValueChange={(value) => setSelectedEnv(value || '')}>
              <SelectTrigger className="w-48">
                <SelectValue>
                  {(value: string) => environments.find((e) => e.id === value)?.name ?? 'Select environment'}
                </SelectValue>
              </SelectTrigger>
              <SelectContent>
                {environments.map((env) => (
                  <SelectItem key={env.id} value={env.id}>
                    {env.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        }
      >
        {configsQuery.isPending ? (
          <TableLoading label="Loading provider configs" />
        ) : configsQuery.isError ? (
          <TableError what="provider configs" onRetry={() => configsQuery.refetch()} />
        ) : configs.length === 0 ? (
          <EmptyState icon={SlidersHorizontal} title="No configurations found" description="Add a provider configuration for this environment." />
        ) : (
          <Table>
            <TableHeader>
              <TableRow className="hover:bg-transparent">
                <TableHead className="pl-4">Provider</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="pr-4 text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {configs.map((config) => (
                <TableRow key={config.id}>
                  <TableCell className="pl-4">
                    <code className="rounded-md border border-border bg-muted px-1.5 py-0.5 font-mono text-xs text-muted-foreground">
                      {config.provider_code || config.provider_id}
                    </code>
                  </TableCell>
                  <TableCell>
                    <StatusBadge status={config.status} />
                  </TableCell>
                  <TableCell className="tabular text-muted-foreground">{new Date(config.created_at).toLocaleDateString()}</TableCell>
                  <TableCell className="pr-4 text-right">
                    <div className="flex justify-end gap-1">
                      <Button variant="ghost" size="icon-sm" onClick={() => handleEdit(config)} aria-label="Edit config">
                        <Pencil className="w-4 h-4" aria-hidden="true" />
                      </Button>
                      <Button variant="ghost" size="icon-sm" onClick={() => setPendingDelete(config)} aria-label="Delete provider config">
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
        title="Delete provider config"
        description={
          pendingDelete
            ? `Removes this provider configuration from the selected environment. Transactions that depended on it fall back to defaults. This cannot be undone.`
            : ''
        }
        onConfirm={handleDelete}
      />
    </div>
  );
}
