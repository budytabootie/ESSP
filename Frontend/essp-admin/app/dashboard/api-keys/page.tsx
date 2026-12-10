'use client';

import { useEffect, useState, useTransition } from 'react';
import { apiClient } from '@/lib/api-client';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Plus, Trash2, Copy, Eye, EyeOff, KeyRound } from 'lucide-react';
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
  name: string;
  slug: string;
}

interface APIKey {
  id: string;
  name: string;
  key_prefix: string;
  scopes: string[];
  status: string;
  expires_at: string | null;
  last_used_at: string | null;
  created_at: string;
}

export default function APIKeysPage() {
  const [tenants, setTenants] = useState<Tenant[]>([]);
  const [environments, setEnvironments] = useState<Environment[]>([]);
  const [apiKeys, setApiKeys] = useState<APIKey[]>([]);
  const [selectedTenant, setSelectedTenant] = useState('');
  const [selectedEnv, setSelectedEnv] = useState('');
  const [isPending, startTransition] = useTransition();
  const [dialogOpen, setDialogOpen] = useState(false);
  const [formData, setFormData] = useState({
    name: '',
    scopes: ['payment:read', 'payment:write'],
  });
  const [error, setError] = useState('');
  const [newKey, setNewKey] = useState<{ key: string; key_prefix: string } | null>(null);
  const [showNewKey, setShowNewKey] = useState(true);

  useEffect(() => {
    let mounted = true;
    const fetchInitialData = async () => {
      try {
        const tenantsRes = await apiClient.listTenants(1, 100);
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

                // Fetch API keys for first tenant+env in parallel
                const keysRes = await apiClient.listAPIKeys(firstTenantId, firstEnvId);
                if (mounted && keysRes.success && keysRes.data) {
                  setApiKeys(keysRes.data.data);
                }
              }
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
      const fetchAPIKeys = async () => {
        try {
          const response = await apiClient.listAPIKeys(selectedTenant, selectedEnv);
          if (mounted && response.success && response.data) {
            setApiKeys(response.data.data);
          }
        } catch (error) {
          console.error('Failed to fetch API keys:', error);
        }
      };

      fetchAPIKeys();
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
      const response = await apiClient.createAPIKey(selectedTenant, selectedEnv, {
        ...formData,
        environment_id: selectedEnv,
      });

      if (response.success && response.data) {
        const data = response.data;
        setNewKey({ key: data.key, key_prefix: data.key_prefix });
        setFormData({ name: '', scopes: ['payment:read', 'payment:write'] });
        // Refresh list
        const keysResponse = await apiClient.listAPIKeys(selectedTenant, selectedEnv);
        if (keysResponse.success && keysResponse.data) {
          setApiKeys(keysResponse.data.data);
        }
      } else {
        setError(response.error?.message || 'Failed to create API key');
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Operation failed');
    }
  };

  const handleRevoke = async (keyId: string) => {
    if (confirm('Are you sure you want to revoke this API key?')) {
      try {
        await apiClient.revokeAPIKey(selectedTenant, selectedEnv, keyId);
        const response = await apiClient.listAPIKeys(selectedTenant, selectedEnv);
        if (response.success && response.data) {
          setApiKeys(response.data.data);
        }
      } catch (error) {
        console.error('Failed to revoke API key:', error);
      }
    }
  };

  const copyToClipboard = (text: string) => {
    navigator.clipboard.writeText(text);
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="API Keys"
        description="Manage API keys for your tenants."
        actions={
          <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
            <DialogTrigger asChild>
              <Button onClick={() => setNewKey(null)}>
                <Plus className="w-4 h-4" />
                New API Key
              </Button>
            </DialogTrigger>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>Create API Key</DialogTitle>
            </DialogHeader>
            {newKey ? (
              <div className="space-y-4">
                <Alert>
                  <AlertDescription>
                    Save this key securely. It will not be shown again.
                  </AlertDescription>
                </Alert>
                <div className="space-y-2">
                  <Label>API Key</Label>
                  <div className="flex gap-2">
                    <Input
                      value={showNewKey ? newKey.key : '•'.repeat(newKey.key.length)}
                      readOnly
                      className="font-mono text-sm"
                    />
                    <Button
                      variant="outline"
                      size="icon"
                      onClick={() => setShowNewKey(!showNewKey)}
                    >
                      {showNewKey ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
                    </Button>
                    <Button
                      variant="outline"
                      size="icon"
                      onClick={() => copyToClipboard(newKey.key)}
                    >
                      <Copy className="w-4 h-4" />
                    </Button>
                  </div>
                </div>
                <Button onClick={() => { setDialogOpen(false); setNewKey(null); }} className="w-full">
                  Done
                </Button>
              </div>
            ) : (
              <form onSubmit={handleSubmit} className="space-y-4">
                {error && (
                  <Alert variant="destructive">
                    <AlertDescription>{error}</AlertDescription>
                  </Alert>
                )}
                <div className="space-y-2">
                  <Label htmlFor="name">Name</Label>
                  <Input
                    id="name"
                    value={formData.name}
                    onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                    placeholder="Production API Key"
                    required
                  />
                </div>
                <div className="space-y-2">
                  <Label>Scopes</Label>
                  <div className="space-y-2">
                    {['payment:read', 'payment:write', 'shipping:read', 'shipping:write'].map((scope) => (
                      <label key={scope} className="flex items-center space-x-2">
                        <input
                          type="checkbox"
                          checked={formData.scopes.includes(scope)}
                          onChange={(e) => {
                            if (e.target.checked) {
                              setFormData({ ...formData, scopes: [...formData.scopes, scope] });
                            } else {
                              setFormData({ ...formData, scopes: formData.scopes.filter(s => s !== scope) });
                            }
                          }}
                          className="rounded"
                        />
                        <span className="text-sm">{scope}</span>
                      </label>
                    ))}
                  </div>
                </div>
                <div className="flex justify-end space-x-2">
                  <Button type="button" variant="outline" onClick={() => setDialogOpen(false)}>
                    Cancel
                  </Button>
                  <Button type="submit">Create</Button>
                </div>
              </form>
            )}
          </DialogContent>
          </Dialog>
        }
      />

      <DataTableCard
        title="API Keys"
        description="Keys scoped to the selected tenant and environment."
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
        {isPending && apiKeys.length === 0 ? (
          <div className="space-y-2 p-4">
            {Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className="h-9 animate-pulse rounded bg-muted" />
            ))}
          </div>
        ) : apiKeys.length === 0 ? (
          <EmptyState icon={KeyRound} title="No API keys found" description="Create a key so this environment can authenticate." />
        ) : (
          <Table>
            <TableHeader>
              <TableRow className="hover:bg-transparent">
                <TableHead className="pl-4">Name</TableHead>
                <TableHead>Prefix</TableHead>
                <TableHead>Scopes</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Last Used</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="pr-4 text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {apiKeys.map((key) => (
                <TableRow key={key.id}>
                  <TableCell className="pl-4 font-medium">{key.name}</TableCell>
                  <TableCell>
                    <code className="rounded-md border border-border bg-muted px-1.5 py-0.5 font-mono text-xs text-muted-foreground">
                      {key.key_prefix}
                    </code>
                  </TableCell>
                  <TableCell className="text-sm text-muted-foreground">{(key.scopes ?? []).join(', ') || '—'}</TableCell>
                  <TableCell>
                    <StatusBadge status={key.status} />
                  </TableCell>
                  <TableCell className="text-sm text-muted-foreground">
                    {key.last_used_at ? new Date(key.last_used_at).toLocaleDateString() : 'Never'}
                  </TableCell>
                  <TableCell className="tabular text-sm text-muted-foreground">{new Date(key.created_at).toLocaleDateString()}</TableCell>
                  <TableCell className="pr-4 text-right">
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      onClick={() => handleRevoke(key.id)}
                      disabled={key.status === 'revoked'}
                      aria-label="Revoke key"
                    >
                      <Trash2 className="w-4 h-4" aria-hidden="true" />
                    </Button>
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
