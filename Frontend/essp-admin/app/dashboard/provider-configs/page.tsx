'use client';

import { useEffect, useState, useTransition } from 'react';
import { apiClient } from '@/lib/api-client';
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
  const [tenants, setTenants] = useState<Tenant[]>([]);
  const [environments, setEnvironments] = useState<Environment[]>([]);
  const [providers, setProviders] = useState<Provider[]>([]);
  const [configs, setConfigs] = useState<ProviderConfig[]>([]);
  const [selectedTenant, setSelectedTenant] = useState('');
  const [selectedEnv, setSelectedEnv] = useState('');
  const [isPending, startTransition] = useTransition();
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingConfig, setEditingConfig] = useState<ProviderConfig | null>(null);
  const [formData, setFormData] = useState({
    module_id: '',
    provider_id: '',
    configuration: '{}',
    status: 'active',
  });
  const [error, setError] = useState('');

  // Fetch all independent initial data in parallel
  useEffect(() => {
    let mounted = true;
    const fetchInitialData = async () => {
      try {
        const [tenantsRes, providersRes] = await Promise.all([
          apiClient.listTenants(1, 100),
          apiClient.listProviders(),
        ]);

        if (!mounted) return;

        if (tenantsRes.success && tenantsRes.data) {
          const tenantList = tenantsRes.data.data;
          setTenants(tenantList);
          if (tenantList.length > 0) {
            const firstTenantId = tenantList[0].id;
            startTransition(() => setSelectedTenant(firstTenantId));

            // Fetch environments for first tenant in parallel
            const envsRes = await apiClient.listEnvironments(firstTenantId);
            if (mounted && envsRes.success && envsRes.data) {
              const envList = envsRes.data.data;
              setEnvironments(envList);
              if (envList.length > 0) {
                const firstEnvId = envList[0].id;
                startTransition(() => setSelectedEnv(firstEnvId));

                // Fetch configs for first tenant+env in parallel
                const configsRes = await apiClient.listProviderConfigs(firstTenantId, firstEnvId);
                if (mounted && configsRes.success && configsRes.data) {
                  setConfigs(configsRes.data.data || []);
                }
              }
            }
          }
        }

        if (providersRes.success && providersRes.data) {
          setProviders(providersRes.data.data);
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
            const envList = response.data.data;
            setEnvironments(envList);
            if (envList.length > 0) {
              startTransition(() => setSelectedEnv(envList[0].id));
            } else {
              startTransition(() => setSelectedEnv(''));
            }
          }
        } catch (error) {
          console.error('Failed to fetch environments:', error);
        }
      };

      fetchEnvironments();
      return () => { mounted = false; };
    }
  }, [selectedTenant]);

  useEffect(() => {
    if (selectedTenant && selectedEnv) {
      let mounted = true;
      const fetchConfigs = async () => {
        try {
          const response = await apiClient.listProviderConfigs(selectedTenant, selectedEnv);
          if (mounted && response.success && response.data) {
            setConfigs(response.data.data || []);
          }
        } catch (error) {
          console.error('Failed to fetch configs:', error);
        }
      };

      fetchConfigs();
      return () => { mounted = false; };
    }
  }, [selectedTenant, selectedEnv]);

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

      const response = await apiClient.listProviderConfigs(selectedTenant, selectedEnv);
      if (response.success && response.data) {
        setConfigs(response.data.data || []);
      }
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

  const handleDelete = async (configId: string) => {
    if (confirm('Are you sure you want to delete this provider config?')) {
      try {
        await apiClient.deleteProviderConfig(selectedTenant, selectedEnv, configId);
        const response = await apiClient.listProviderConfigs(selectedTenant, selectedEnv);
        if (response.success && response.data) {
          setConfigs(response.data.data || []);
        }
      } catch (error) {
        console.error('Failed to delete config:', error);
      }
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
        {isPending && configs.length === 0 ? (
          <div className="space-y-2 p-4">
            {Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className="h-9 animate-pulse rounded bg-muted" />
            ))}
          </div>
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
                      <Button variant="ghost" size="icon-sm" onClick={() => handleDelete(config.id)} aria-label="Delete config">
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
