'use client';

import { useCallback, useEffect, useMemo, useState } from 'react';
import { apiClient } from '@/lib/api-client';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogTrigger } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Plus, Pencil, Trash2, Users } from 'lucide-react';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Pagination } from '@/components/pagination';
import { usePagination } from '@/lib/use-pagination';
import { SearchBar } from '@/components/search-bar';
import { PageHeader } from '@/components/page-header';
import { DataTableCard } from '@/components/data-table-card';
import { StatusBadge } from '@/components/status-badge';
import { EmptyState } from '@/components/empty-state';
import toast from 'react-hot-toast';

interface Tenant {
  id: string;
  name: string;
  slug: string;
  status: string;
  metadata: string;
  created_at: string;
  updated_at: string;
}

export default function TenantsPage() {
  const [tenants, setTenants] = useState<Tenant[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingTenant, setEditingTenant] = useState<Tenant | null>(null);
  const [formData, setFormData] = useState({ name: '', slug: '', status: 'active' });
  const [error, setError] = useState('');
  const [searchQuery, setSearchQuery] = useState('');
  const { page, limit, setLimit, goToPage } = usePagination(20);

  const fetchTenants = useCallback(async () => {
    try {
      const response = await apiClient.listTenants(page, limit);
      if (response.success && response.data) {
        setTenants(response.data.data);
        setTotal(response.data.total);
      } else if (!response.success) {
        toast.error('Failed to load tenants');
      }
    } catch (error) {
      console.error('Failed to fetch tenants:', error);
      toast.error('Failed to load tenants');
    } finally {
      setLoading(false);
    }
  }, [page, limit]);

  useEffect(() => {
    // Initial/param-driven fetch: state settles from async result.
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void fetchTenants();
  }, [fetchTenants]);

  // Client-side filtering is fast for small datasets (derived, not stored).
  const filteredTenants = useMemo(() => {
    const q = searchQuery.toLowerCase();
    if (!q) return tenants;
    return tenants.filter(
      (t) => t.name.toLowerCase().includes(q) || t.slug.toLowerCase().includes(q)
    );
  }, [searchQuery, tenants]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');

    try {
      if (editingTenant) {
        await apiClient.updateTenant(editingTenant.id, { ...formData, metadata: {} });
        toast.success('Tenant updated successfully');
      } else {
        await apiClient.createTenant({ ...formData, metadata: {} });
        toast.success('Tenant created successfully');
      }
      setDialogOpen(false);
      setFormData({ name: '', slug: '', status: 'active' });
      setEditingTenant(null);
      fetchTenants();
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Operation failed';
      setError(message);
      toast.error(message);
    }
  };

  const handleEdit = (tenant: Tenant) => {
    setEditingTenant(tenant);
    setFormData({ name: tenant.name, slug: tenant.slug, status: tenant.status });
    setDialogOpen(true);
  };

  const handleDelete = async (id: string) => {
    if (confirm('Are you sure you want to delete this tenant?')) {
      try {
        await apiClient.deleteTenant(id);
        toast.success('Tenant deleted successfully');
        fetchTenants();
      } catch (error) {
        console.error('Failed to delete tenant:', error);
        toast.error('Failed to delete tenant');
      }
    }
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="Tenants"
        description="Manage tenant accounts."
        actions={
          <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
            <DialogTrigger asChild>
              <Button onClick={() => { setEditingTenant(null); setFormData({ name: '', slug: '', status: 'active' }); }}>
                <Plus className="w-4 h-4" />
                New Tenant
              </Button>
            </DialogTrigger>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>{editingTenant ? 'Edit Tenant' : 'Create Tenant'}</DialogTitle>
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
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="slug">Slug</Label>
                <Input
                  id="slug"
                  value={formData.slug}
                  onChange={(e) => setFormData({ ...formData, slug: e.target.value })}
                  required
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="status">Status</Label>
                <Select value={formData.status} onValueChange={(value) => setFormData({ ...formData, status: value || '' })}>
                  <SelectTrigger aria-label="Tenant status">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="active">Active</SelectItem>
                    <SelectItem value="suspended">Suspended</SelectItem>
                    <SelectItem value="disabled">Disabled</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="flex justify-end space-x-2">
                <Button type="button" variant="outline" onClick={() => setDialogOpen(false)}>
                  Cancel
                </Button>
                <Button type="submit">
                  {editingTenant ? 'Update' : 'Create'}
                </Button>
              </div>
            </form>
          </DialogContent>
          </Dialog>
        }
      />

      <DataTableCard
        title="All tenants"
        description={`${total} tenant${total === 1 ? '' : 's'} total`}
        toolbar={<SearchBar value={searchQuery} onChange={setSearchQuery} placeholder="Search by name or slug…" />}
        footer={
          total > 0 ? (
            <Pagination page={page} limit={limit} total={total} onPageChange={goToPage} onLimitChange={setLimit} />
          ) : undefined
        }
      >
        {loading ? (
          <div className="space-y-2 p-4">
            {Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className="h-9 animate-pulse rounded bg-muted" />
            ))}
          </div>
        ) : filteredTenants.length === 0 ? (
          <EmptyState
            icon={Users}
            title={searchQuery ? 'No tenants match your search' : 'No tenants yet'}
            description={searchQuery ? 'Try a different name or slug.' : 'Create your first tenant to get started.'}
          />
        ) : (
          <Table>
            <TableHeader>
              <TableRow className="hover:bg-transparent">
                <TableHead className="pl-4">Name</TableHead>
                <TableHead>Slug</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Created</TableHead>
                <TableHead className="pr-4 text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {filteredTenants.map((tenant) => (
                <TableRow key={tenant.id}>
                  <TableCell className="pl-4 font-medium">{tenant.name}</TableCell>
                  <TableCell className="text-muted-foreground">{tenant.slug}</TableCell>
                  <TableCell>
                    <StatusBadge status={tenant.status} />
                  </TableCell>
                  <TableCell className="tabular text-muted-foreground">{new Date(tenant.created_at).toLocaleDateString()}</TableCell>
                  <TableCell className="pr-4 text-right">
                    <div className="flex justify-end gap-1">
                      <Button variant="ghost" size="icon-sm" onClick={() => handleEdit(tenant)} aria-label="Edit tenant">
                        <Pencil className="w-4 h-4" aria-hidden="true" />
                      </Button>
                      <Button variant="ghost" size="icon-sm" onClick={() => handleDelete(tenant.id)} aria-label="Delete tenant">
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
