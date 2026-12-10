'use client';

import { useEffect, useMemo, useState } from 'react';
import { apiClient } from '@/lib/api-client';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Plus, Pencil, Trash2, Layers } from 'lucide-react';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { PageHeader } from '@/components/page-header';
import { DataTableCard } from '@/components/data-table-card';
import { StatusBadge } from '@/components/status-badge';
import { EmptyState } from '@/components/empty-state';

interface Tenant {
  id: string;
  name: string;
}

interface Module {
  id: string;
  code: string;
  name: string;
}

interface Scenario {
  id: string;
  tenant_id: string | null;
  module_id: string;
  code: string;
  name: string;
  description: string;
  rules: Record<string, unknown>;
  status: string;
  created_at: string;
  module_code?: string;
}

export default function ScenariosPage() {
  const [tenants, setTenants] = useState<Tenant[]>([]);
  const [modules, setModules] = useState<Module[]>([]);
  const [scenarios, setScenarios] = useState<Scenario[]>([]);
  const [selectedTenant, setSelectedTenant] = useState<string>('global');
  const [selectedModule, setSelectedModule] = useState('');
  const [loadingScenario, setLoadingScenario] = useState(true);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingScenario, setEditingScenario] = useState<Scenario | null>(null);
  const [formData, setFormData] = useState({
    tenant_id: '',
    module_id: '',
    code: '',
    name: '',
    description: '',
    rules: '{}',
    status: 'active',
  });
  const [error, setError] = useState('');

  useEffect(() => {
    const fetchInitialData = async () => {
      try {
        const [tenantsRes, modulesRes, scenariosRes] = await Promise.all([
          apiClient.listTenants(1, 100),
          apiClient.listModules(),
          apiClient.listScenarios(),
        ]);

        if (tenantsRes.success && tenantsRes.data) {
          setTenants(tenantsRes.data.data);
        }

        if (modulesRes.success && modulesRes.data) {
          setModules(modulesRes.data.data);
        }

        if (scenariosRes.success && scenariosRes.data) {
          setScenarios(scenariosRes.data.data || []);
        }
      } catch (error) {
        console.error('Failed to fetch initial data:', error);
      } finally {
        setLoadingScenario(false);
      }
    };

    fetchInitialData();
  }, []);

  const filteredScenarios = useMemo(() => scenarios.filter((s) => {
    const tenantMatch = selectedTenant === 'global' ? !s.tenant_id : s.tenant_id === selectedTenant;
    const moduleMatch = !selectedModule || s.module_id === selectedModule;
    return tenantMatch && moduleMatch;
  }), [scenarios, selectedTenant, selectedModule]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');

    try {
      let rules: Record<string, unknown> = {};
      try {
        rules = JSON.parse(formData.rules);
      } catch {
        setError('Invalid JSON in rules');
        return;
      }

      if (editingScenario) {
        await apiClient.updateScenario(editingScenario.id, {
          name: formData.name,
          description: formData.description,
          status: formData.status,
          rules,
        });
      } else {
        await apiClient.createScenario({
          tenant_id: formData.tenant_id || null,
          module_id: formData.module_id,
          code: formData.code,
          name: formData.name,
          description: formData.description,
          rules,
        });
      }

      setDialogOpen(false);
      setFormData({ tenant_id: '', module_id: '', code: '', name: '', description: '', rules: '{}', status: 'active' });
      setEditingScenario(null);

      const response = await apiClient.listScenarios();
      if (response.success && response.data) {
        setScenarios(response.data.data || []);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Operation failed');
    }
  };

  const handleEdit = (scenario: Scenario) => {
    setEditingScenario(scenario);
    setFormData({
      tenant_id: scenario.tenant_id || '',
      module_id: scenario.module_id,
      code: scenario.code,
      name: scenario.name,
      description: scenario.description,
      status: scenario.status,
      rules: JSON.stringify(scenario.rules ?? {}, null, 2),
    });
    setDialogOpen(true);
  };

  const handleDelete = async (scenarioId: string) => {
    if (confirm('Are you sure you want to delete this scenario?')) {
      try {
        await apiClient.deleteScenario(scenarioId);
        const response = await apiClient.listScenarios();
        if (response.success && response.data) {
          setScenarios(response.data.data || []);
        }
      } catch (error) {
        console.error('Failed to delete scenario:', error);
      }
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Scenarios"
        description="Define simulation scenarios for testing."
        actions={
          <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
            <DialogTrigger asChild>
              <Button onClick={() => { setEditingScenario(null); setFormData({ tenant_id: '', module_id: '', code: '', name: '', description: '', rules: '{}', status: 'active' }); }}>
                <Plus className="w-4 h-4" />
                New Scenario
              </Button>
            </DialogTrigger>
            <DialogContent className="max-w-2xl">
              <DialogHeader>
                <DialogTitle>{editingScenario ? 'Edit Scenario' : 'Create Scenario'}</DialogTitle>
              </DialogHeader>
              <form onSubmit={handleSubmit} className="space-y-4">
                {error && (
                  <Alert variant="destructive">
                    <AlertDescription>{error}</AlertDescription>
                  </Alert>
                )}
                <div className="space-y-2">
                  <Label htmlFor="tenant_id">Tenant (optional for global)</Label>
                  <Select value={formData.tenant_id} onValueChange={(value) => setFormData({ ...formData, tenant_id: value || '' })}>
                    <SelectTrigger>
                      <SelectValue placeholder="Global scenario" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="">Global</SelectItem>
                      {tenants.map((tenant) => (
                        <SelectItem key={tenant.id} value={tenant.id}>
                          {tenant.name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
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
                <div className="grid grid-cols-2 gap-4">
                  <div className="space-y-2">
                    <Label htmlFor="code">Code</Label>
                    <Input
                      id="code"
                      value={formData.code}
                      onChange={(e) => setFormData({ ...formData, code: e.target.value })}
                      placeholder="payment.success"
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
                </div>
                <div className="space-y-2">
                  <Label htmlFor="name">Name</Label>
                  <Input
                    id="name"
                    value={formData.name}
                    onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                    placeholder="Successful Payment"
                    required
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="description">Description</Label>
                  <Input
                    id="description"
                    value={formData.description}
                    onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                    placeholder="Simulates a successful payment authorization"
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="rules">Rules (JSON)</Label>
                  <textarea
                    id="rules"
                    value={formData.rules}
                    onChange={(e) => setFormData({ ...formData, rules: e.target.value })}
                    className="w-full h-32 px-3 py-2 border rounded-md font-mono text-sm"
                    placeholder='{"status": "authorized", "delay_ms": 100}'
                    required
                  />
                </div>
                <div className="flex justify-end space-x-2">
                  <Button type="button" variant="outline" onClick={() => setDialogOpen(false)}>
                    Cancel
                  </Button>
                  <Button type="submit">
                    {editingScenario ? 'Update' : 'Create'}
                  </Button>
                </div>
              </form>
            </DialogContent>
          </Dialog>
        }
      />

      <DataTableCard
        title="Scenarios"
        description={`${filteredScenarios.length} scenario${filteredScenarios.length === 1 ? '' : 's'}`}
        toolbar={
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
            <Select value={selectedTenant} onValueChange={(value) => setSelectedTenant(value || '')}>
              <SelectTrigger className="w-48" aria-label="Scope">
                <SelectValue>
                  {(v: string) => v === 'global' ? 'Global scenarios' : (tenants.find(t => t.id === v)?.name ?? 'Global scenarios')}
                </SelectValue>
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="global">Global scenarios</SelectItem>
                {tenants.map((tenant) => (
                  <SelectItem key={tenant.id} value={tenant.id}>
                    {tenant.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Select value={selectedModule} onValueChange={(value) => setSelectedModule(value || '')}>
              <SelectTrigger className="w-48" aria-label="Module">
                <SelectValue placeholder="All modules" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="">All modules</SelectItem>
                {modules.map((module) => (
                  <SelectItem key={module.id} value={module.id}>
                    {module.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        }
      >
        {loadingScenario ? (
          <div className="space-y-2 p-4">
            {Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className="h-9 animate-pulse rounded bg-muted" />
            ))}
          </div>
        ) : filteredScenarios.length === 0 ? (
          <EmptyState
            icon={Layers}
            title="No scenarios found"
            description="Create a scenario to simulate module behavior."
          />
        ) : (
          <Table>
            <TableHeader>
              <TableRow className="hover:bg-transparent">
                <TableHead className="pl-4">Code</TableHead>
                <TableHead>Name</TableHead>
                <TableHead>Module</TableHead>
                <TableHead>Scope</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="pr-4 text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {filteredScenarios.map((scenario) => (
                <TableRow key={scenario.id}>
                  <TableCell className="pl-4 font-mono text-sm">{scenario.code}</TableCell>
                  <TableCell className="font-medium">{scenario.name}</TableCell>
                  <TableCell>
                    <code className="rounded-md border border-border bg-muted px-1.5 py-0.5 font-mono text-xs text-muted-foreground">
                      {scenario.module_code || scenario.module_id}
                    </code>
                  </TableCell>
                  <TableCell>
                    <span className="text-sm text-muted-foreground">{scenario.tenant_id ? 'Tenant' : 'Global'}</span>
                  </TableCell>
                  <TableCell>
                    <StatusBadge status={scenario.status} />
                  </TableCell>
                  <TableCell className="tabular text-muted-foreground">{new Date(scenario.created_at).toLocaleDateString()}</TableCell>
                  <TableCell className="pr-4 text-right">
                    <div className="flex justify-end gap-1">
                      <Button variant="ghost" size="icon-sm" onClick={() => handleEdit(scenario)} aria-label="Edit scenario">
                        <Pencil className="w-4 h-4" aria-hidden="true" />
                      </Button>
                      <Button variant="ghost" size="icon-sm" onClick={() => handleDelete(scenario.id)} aria-label="Delete scenario">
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
