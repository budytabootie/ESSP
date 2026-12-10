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

interface Webhook {
  id: string;
  tenant_id: string;
  environment_id: string;
  name: string;
  url: string;
  events: string;
  secret_reference: string;
  status: string;
  created_at: string;
  updated_at: string;
}

export default function WebhooksPage() {
  const [tenants, setTenants] = useState<Tenant[]>([]);
  const [environments, setEnvironments] = useState<Environment[]>([]);
  const [webhooks, setWebhooks] = useState<Webhook[]>([]);
  const [selectedTenant, setSelectedTenant] = useState('');
  const [selectedEnv, setSelectedEnv] = useState('');
  const [isPending, startTransition] = useTransition();
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingWebhook, setEditingWebhook] = useState<Webhook | null>(null);
  const [formData, setFormData] = useState({
    name: '',
    url: '',
    events: ['payment.authorized', 'payment.captured'],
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
            const firstTenantId = tenantList[0].id;
            startTransition(() => setSelectedTenant(firstTenantId));

            // Fetch environments for first tenant in parallel
            const envsRes = await apiClient.listEnvironments(firstTenantId);
            if (mounted && envsRes.success && envsRes.data) {
              const envList = envsRes.data.data || [];
              setEnvironments(envList);
              if (envList.length > 0) {
                const firstEnvId = envList[0].id;
                startTransition(() => setSelectedEnv(firstEnvId));

                // Fetch webhooks for first tenant+env in parallel
                const webhooksRes = await apiClient.listWebhooks(firstTenantId, firstEnvId);
                if (mounted && webhooksRes.success && webhooksRes.data) {
                  const webhookList = webhooksRes.data.data || [];
                  setWebhooks(webhookList);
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
            const envList = response.data.data || [];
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
      const fetchWebhooks = async () => {
        try {
          const response = await apiClient.listWebhooks(selectedTenant, selectedEnv);
          if (mounted && response.success && response.data) {
            const webhookList = response.data.data || [];
            setWebhooks(webhookList);
          }
        } catch (error) {
          console.error('Failed to fetch webhooks:', error);
        }
      };

      fetchWebhooks();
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
      const payload = {
        name: formData.name.trim() || formData.url,
        url: formData.url,
        events: formData.events,
        status: formData.status,
      };
      if (editingWebhook) {
        await apiClient.updateWebhook(selectedTenant, selectedEnv, editingWebhook.id, payload);
      } else {
        await apiClient.createWebhook(selectedTenant, selectedEnv, payload);
      }

      setDialogOpen(false);
      setFormData({ name: '', url: '', events: ['payment.authorized', 'payment.captured'], status: 'active' });
      setEditingWebhook(null);

      const response = await apiClient.listWebhooks(selectedTenant, selectedEnv);
      if (response.success && response.data) {
        const webhookList = response.data.data || [];
        setWebhooks(webhookList);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Operation failed');
    }
  };

  const handleEdit = (webhook: Webhook) => {
    setEditingWebhook(webhook);
    setFormData({
      name: webhook.name,
      url: webhook.url,
      events: webhook.events ? webhook.events.split(',') : [],
      status: webhook.status,
    });
    setDialogOpen(true);
  };

  const handleDelete = async (webhookId: string) => {
    if (confirm('Are you sure you want to delete this webhook?')) {
      try {
        await apiClient.deleteWebhook(selectedTenant, selectedEnv, webhookId);
        const response = await apiClient.listWebhooks(selectedTenant, selectedEnv);
        if (response.success && response.data) {
          const webhookList = response.data.data || [];
          setWebhooks(webhookList);
        }
      } catch (error) {
        console.error('Failed to delete webhook:', error);
      }
    }
  };

  const availableEvents = [
    'payment.authorized',
    'payment.captured',
    'payment.voided',
    'payment.refunded',
    'payment.failed',
    'shipping.created',
    'shipping.updated',
    'shipping.delivered',
  ];

  if (isPending && webhooks.length === 0 && tenants.length === 0) {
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
          <h1 className="text-3xl font-bold text-gray-900">Webhooks</h1>
          <p className="mt-2 text-gray-600">Configure webhook endpoints for event notifications</p>
        </div>
        <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
          <DialogTrigger asChild>
            <Button onClick={() => { setEditingWebhook(null); setFormData({ name: '', url: '', events: ['payment.authorized', 'payment.captured'], status: 'active' }); }}>
              <Plus className="w-4 h-4 mr-2" />
              New Webhook
            </Button>
          </DialogTrigger>
          <DialogContent className="max-w-xl">
            <DialogHeader>
              <DialogTitle>{editingWebhook ? 'Edit Webhook' : 'Create Webhook'}</DialogTitle>
            </DialogHeader>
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
                  placeholder="Order events"
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="url">Endpoint URL</Label>
                <Input
                  id="url"
                  type="url"
                  value={formData.url}
                  onChange={(e) => setFormData({ ...formData, url: e.target.value })}
                  placeholder="https://example.com/webhooks"
                  required
                />
              </div>
              <div className="space-y-2">
                <Label>Events to Subscribe</Label>
                <div className="space-y-2 max-h-48 overflow-y-auto">
                  {availableEvents.map((event) => (
                    <div key={event} className="flex items-center space-x-2">
                      <input
                        type="checkbox"
                        id={`event-${event}`}
                        checked={formData.events.includes(event)}
                        onChange={(e) => {
                          if (e.target.checked) {
                            setFormData({ ...formData, events: [...formData.events, event] });
                          } else {
                            setFormData({ ...formData, events: formData.events.filter(ev => ev !== event) });
                          }
                        }}
                        className="rounded"
                      />
                      <label htmlFor={`event-${event}`} className="text-sm font-mono cursor-pointer">{event}</label>
                    </div>
                  ))}
                </div>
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
                  {editingWebhook ? 'Update' : 'Create'}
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

      {/* Webhooks Table */}
      <Card>
        <CardHeader>
          <CardTitle>Webhook Endpoints</CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>URL</TableHead>
                <TableHead>Events</TableHead>
                <TableHead>Status</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {webhooks.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={5} className="text-center text-gray-500">
                    No webhooks configured
                  </TableCell>
                </TableRow>
              ) : (
                webhooks.map((webhook) => (
                  <TableRow key={webhook.id}>
                    <TableCell className="font-medium">{webhook.name}</TableCell>
                    <TableCell className="font-mono text-sm max-w-xs truncate">
                      {webhook.url}
                    </TableCell>
                    <TableCell className="text-sm">
                      {webhook.events ? webhook.events.split(',').length : 0} events
                    </TableCell>
                    <TableCell>
                      <Badge variant={webhook.status === 'active' ? 'default' : 'secondary'}>
                        {webhook.status}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-right space-x-2">
                      <Button variant="ghost" size="icon" onClick={() => handleEdit(webhook)}>
                        <Pencil className="w-4 h-4" />
                      </Button>
                      <Button variant="ghost" size="icon" onClick={() => handleDelete(webhook.id)}>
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
