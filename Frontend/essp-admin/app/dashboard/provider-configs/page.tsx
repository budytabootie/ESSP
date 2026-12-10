'use client';

import { useEffect, useState, useTransition } from 'react';
import { apiClient } from '@/lib/api-client';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Badge } from '@/components/ui/badge';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Plus, Pencil, Trash2 } from 'lucide-react';
import { Alert, AlertDescription } from '@/components/ui/alert';

interface Tenant {
  id: string;
  name: string;
}

interface Environment {
  id: string;
  name: string;
}

interface Module {
  id: string;
  code: string;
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
  module_id: string;
  provider_id: string;
  config_data: string;
  status: string;
  created_at: string;
  updated_at: string;
  module_code?: string;
  provider_code?: string;
}

export default function ProviderConfigsPage() {
  const [tenants, setTenants] = useState<Tenant[]>([]);
  const [environments, setEnvironments] = useState<Environment[]>([]);
  const [modules, setModules] = useState<Module[]>([]);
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
    config_data: '{}',
    status: 'active',
  });
  const [error, setError] = useState('');

  // Fetch all independent initial data in parallel
  useEffect(() => {
    let mounted = true;
    const fetchInitialData = async () => {
      try {
        const [tenantsRes, modulesRes, providersRes] = await Promise.all([
          apiClient.listTenants(1, 100),
          apiClient.listModules(),
          apiClient.listProviders(),
        ]);

        if (!mounted) return;

        if (tenantsRes.success && tenantsRes.data) {
          const tenantList = tenantsRes.data.Data;
          setTenants(tenantList);
          if (tenantList.length > 0) {
            const firstTenantId = tenantList[0].id;
            startTransition(() => setSelectedTenant(firstTenantId));

            // Fetch environments for first tenant in parallel
            const envsRes = await apiClient.listEnvironments(firstTenantId);
            if (mounted && envsRes.success && envsRes.data) {
              const envList = envsRes.data.Data;
              setEnvironments(envList);
              if (envList.length > 0) {
                const firstEnvId = envList[0].id;
                startTransition(() => setSelectedEnv(firstEnvId));

                // Fetch configs for first tenant+env in parallel
                const configsRes = await apiClient.listProviderConfigs(firstTenantId, firstEnvId);
                if (mounted && configsRes.success && configsRes.data) {
                  setConfigs(configsRes.data.Data || []);
                }
              }
            }
          }
        }

        if (modulesRes.success && modulesRes.data) {
          setModules(modulesRes.data.Data);
        }

        if (providersRes.success && providersRes.data) {
          setProviders(providersRes.data.Data);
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
            const envList = response.data.Data;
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
            setConfigs(response.data.Data || []);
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
      let configData = {};
      try {
        configData = JSON.parse(formData.config_data);
      } catch {
        setError('Invalid JSON in config data');
        return;
      }

      if (editingConfig) {
        await apiClient.updateProviderConfig(selectedTenant, selectedEnv, editingConfig.id, {
          ...formData,
          config_data: configData,
        });
      } else {
        await apiClient.createProviderConfig(selectedTenant, selectedEnv, {
          ...formData,
          config_data: configData,
        });
      }

      setDialogOpen(false);
      setFormData({ module_id: '', provider_id: '', config_data: '{}', status: 'active' });
      setEditingConfig(null);

      const response = await apiClient.listProviderConfigs(selectedTenant, selectedEnv);
      if (response.success && response.data) {
        setConfigs(response.data.Data || []);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Operation failed');
    }
  };

  const handleEdit = (config: ProviderConfig) => {
    setEditingConfig(config);
    setFormData({
      module_id: config.module_id,
      provider_id: config.provider_id,
      config_data: config.config_data,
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
          setConfigs(response.data.Data || []);
        }
      } catch (error) {
        console.error('Failed to delete config:', error);
      }
    }
  };

  if (isPending && configs.length === 0 && tenants.length === 0) {
    return (
      <div className="flex items-center justify-center h-96">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-primary"></div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">Provider Configurations</h1>
          <p className="mt-2 text-gray-600">Manage provider configurations per environment</p>
        </div>
        <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
          <DialogTrigger asChild>
            <Button onClick={() => { setEditingConfig(null); setFormData({ module_id: '', provider_id: '', config_data: '{}', status: 'active' }); }}>
              <Plus className="w-4 h-4 mr-2" />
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
                <Label htmlFor="module_id">Module</Label>
                <Select value={formData.module_id} onValueChange={(value) => setFormData({ ...formData, module_id: value || '' })}>
                  <SelectTrigger>
                    <SelectValue placeholder="Select module" />
                  </SelectTrigger>
                  <SelectContent>
                    {modules.map((module) => (
                      <SelectItem key={module.id} value={module.id}>
                        {module.name} ({module.code})
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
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
                <Label htmlFor="config_data">Config Data (JSON)</Label>
                <textarea
                  id="config_data"
                  value={formData.config_data}
                  onChange={(e) => setFormData({ ...formData, config_data: e.target.value })}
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
                    <SelectItem value="inactive">Inactive</SelectItem>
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
      </div>

      {/* Filters */}
      <Card>
        <CardContent className="pt-6">
          <div className="grid grid-cols-2 gap-4">
            <div className="space-y-2">
              <Label>Tenant</Label>
              <Select value={selectedTenant} onValueChange={(value) => setSelectedTenant(value || '')}>
                <SelectTrigger>
                  <SelectValue />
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
            <div className="space-y-2">
              <Label>Environment</Label>
              <Select value={selectedEnv} onValueChange={(value) => setSelectedEnv(value || '')}>
                <SelectTrigger>
                  <SelectValue />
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
          </div>
        </CardContent>
      </Card>

      {/* Configs Table */}
      <Card>
        <CardHeader>
          <CardTitle>Provider Configurations</CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Module</TableHead>
                <TableHead>Provider</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {configs.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={5} className="text-center text-gray-500">
                    No configurations found
                  </TableCell>
                </TableRow>
              ) : (
                configs.map((config) => (
                  <TableRow key={config.id}>
                    <TableCell>
                      <Badge variant="outline">{config.module_code || config.module_id}</Badge>
                    </TableCell>
                    <TableCell>
                      <Badge variant="outline">{config.provider_code || config.provider_id}</Badge>
                    </TableCell>
                    <TableCell>
                      <Badge variant={config.status === 'active' ? 'default' : 'secondary'}>
                        {config.status}
                      </Badge>
                    </TableCell>
                    <TableCell>{new Date(config.created_at).toLocaleDateString()}</TableCell>
                    <TableCell className="text-right space-x-2">
                      <Button variant="ghost" size="icon" onClick={() => handleEdit(config)}>
                        <Pencil className="w-4 h-4" />
                      </Button>
                      <Button variant="ghost" size="icon" onClick={() => handleDelete(config.id)}>
                        <Trash2 className="w-4 h-4" />
                      </Button>
                    </TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  );
}
