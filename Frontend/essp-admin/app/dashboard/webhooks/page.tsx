'use client';

import { useState } from 'react';
import { apiClient } from '@/lib/api-client';
import {
  useEnvironments,
  useInitialScope,
  useTenants,
  useWebhooks,
} from '@/lib/queries';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Plus, Pencil, Trash2, Webhook, History } from 'lucide-react';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { PageHeader } from '@/components/page-header';
import { DataTableCard } from '@/components/data-table-card';
import { StatusBadge } from '@/components/status-badge';
import { EmptyState } from '@/components/empty-state';
import { TableLoading } from '@/components/table-loading';
import { TableError } from '@/components/table-error';
import { ConfirmDialog } from '@/components/confirm-dialog';
import { WebhookDeliveriesDialog } from '@/components/webhook-deliveries-dialog';
import toast from 'react-hot-toast';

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
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingWebhook, setEditingWebhook] = useState<Webhook | null>(null);
  const [formData, setFormData] = useState({
    name: '',
    url: '',
    events: ['payment.authorized', 'payment.captured'],
    status: 'active',
  });
  const [error, setError] = useState('');
  const [pendingDelete, setPendingDelete] = useState<Webhook | null>(null);
  const [deliveriesFor, setDeliveriesFor] = useState<Webhook | null>(null);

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

  const webhooksQuery = useWebhooks(selectedTenant, selectedEnv);
  const webhooks: Webhook[] = webhooksQuery.data?.data ?? [];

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
      await webhooksQuery.refetch();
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

  const handleDelete = async () => {
    if (!pendingDelete) return;
    try {
      await apiClient.deleteWebhook(selectedTenant, selectedEnv, pendingDelete.id);
      toast.success(`Webhook "${pendingDelete.name}" deleted`);
      await webhooksQuery.refetch();
    } catch (error) {
      console.error('Failed to delete webhook:', error);
      toast.error('Failed to delete webhook');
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

  return (
    <div className="space-y-6">
      <PageHeader
        title="Webhooks"
        description="Configure webhook endpoints for event notifications."
        actions={
          <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
            <DialogTrigger asChild>
              <Button onClick={() => { setEditingWebhook(null); setFormData({ name: '', url: '', events: ['payment.authorized', 'payment.captured'], status: 'active' }); }}>
                <Plus className="w-4 h-4" />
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
        }
      />

      <DataTableCard
        title="Webhook Endpoints"
        description="Endpoints scoped to the selected tenant and environment."
        toolbar={
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
            <Select value={selectedTenant} onValueChange={(value) => setSelectedTenant(value || '')}>
              <SelectTrigger className="w-48" aria-label="Tenant">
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
              <SelectTrigger className="w-48" aria-label="Environment">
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
        {webhooksQuery.isPending ? (
          <TableLoading label="Loading webhooks" />
        ) : webhooksQuery.isError ? (
          <TableError what="webhooks" onRetry={() => webhooksQuery.refetch()} />
        ) : webhooks.length === 0 ? (
          <EmptyState
            icon={Webhook}
            title="No webhooks configured"
            description="Add an endpoint so this environment receives event notifications."
          />
        ) : (
          <Table>
            <TableHeader>
              <TableRow className="hover:bg-transparent">
                <TableHead className="pl-4">Name</TableHead>
                <TableHead>URL</TableHead>
                <TableHead>Events</TableHead>
                <TableHead>Status</TableHead>
                <TableHead className="pr-4 text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {webhooks.map((webhook) => (
                <TableRow key={webhook.id}>
                  <TableCell className="pl-4 font-medium">{webhook.name}</TableCell>
                  <TableCell className="max-w-xs truncate font-mono text-sm text-muted-foreground">
                    {webhook.url}
                  </TableCell>
                  <TableCell className="text-sm text-muted-foreground">
                    {webhook.events ? webhook.events.split(',').length : 0} events
                  </TableCell>
                  <TableCell>
                    <StatusBadge status={webhook.status} />
                  </TableCell>
                  <TableCell className="pr-4 text-right">
                    <div className="flex justify-end gap-1">
                      <Button variant="ghost" size="icon-sm" onClick={() => setDeliveriesFor(webhook)} aria-label={`Delivery history for ${webhook.name}`}>
                        <History className="w-4 h-4" aria-hidden="true" />
                      </Button>
                      <Button variant="ghost" size="icon-sm" onClick={() => handleEdit(webhook)} aria-label="Edit webhook">
                        <Pencil className="w-4 h-4" aria-hidden="true" />
                      </Button>
                      <Button variant="ghost" size="icon-sm" onClick={() => setPendingDelete(webhook)} aria-label={`Delete webhook ${webhook.name}`}>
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
        title="Delete webhook"
        description={
          pendingDelete
            ? `ESSP stops sending events to "${pendingDelete.url}". This cannot be undone.`
            : ''
        }
        onConfirm={handleDelete}
      />

      <WebhookDeliveriesDialog
        open={deliveriesFor !== null}
        onOpenChange={(open) => { if (!open) setDeliveriesFor(null); }}
        webhook={deliveriesFor}
        tenantId={selectedTenant}
        envId={selectedEnv}
      />
    </div>
  );
}
