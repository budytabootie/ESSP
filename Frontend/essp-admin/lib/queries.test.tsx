import { describe, expect, it, vi, beforeEach } from 'vitest';
import { renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import React from 'react';

const mocks = vi.hoisted(() => ({
  listTenants: vi.fn(),
  listEnvironments: vi.fn(),
  listAPIKeys: vi.fn(),
  listProviderConfigs: vi.fn(),
  listWebhooks: vi.fn(),
  listScenarios: vi.fn(),
  listModules: vi.fn(),
  listProviders: vi.fn(),
  listAuditLogs: vi.fn(),
  listAdminUsers: vi.fn(),
  listTransactions: vi.fn(),
}));

vi.mock('@/lib/api-client', () => ({
  apiClient: mocks,
  type: {},
}));

import {
  keys,
  useAPIKeys,
  useAdminUsers,
  useEnvironments,
  useInitialScope,
  useProviderConfigs,
  useTenants,
  useTransactions,
  useWebhooks,
} from '@/lib/queries';

function wrapper() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return function Wrapper({ children }: { children: React.ReactNode }) {
    return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
  };
}

beforeEach(() => {
  vi.clearAllMocks();
});

describe('query keys', () => {
  it('scopes keys by tenant and environment so caches do not collide', () => {
    expect(keys.apiKeys('t1', 'e1')).not.toEqual(keys.apiKeys('t2', 'e1'));
    expect(keys.apiKeys('t1', 'e1')).not.toEqual(keys.apiKeys('t1', 'e2'));
    expect(keys.webhooks('t1', 'e1')).toEqual(['webhooks', 't1', 'e1']);
  });
});

describe('unwrap behavior', () => {
  it('throws on an unsuccessful envelope so the query enters an error state', async () => {
    mocks.listTenants.mockResolvedValue({
      success: false,
      data: null,
      error: { message: 'Tenant service unavailable' },
    });

    const { result } = renderHook(() => useTenants(), { wrapper: wrapper() });

    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(result.current.error?.message).toBe('Tenant service unavailable');
  });

  it('throws when success is true but data is missing', async () => {
    mocks.listTenants.mockResolvedValue({ success: true, data: null });

    const { result } = renderHook(() => useTenants(), { wrapper: wrapper() });

    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(result.current.error?.message).toBe('Request failed');
  });

  it('returns data when the envelope is successful', async () => {
    mocks.listTenants.mockResolvedValue({
      success: true,
      data: { data: [{ id: 't1' }], total: 1 },
    });

    const { result } = renderHook(() => useTenants(), { wrapper: wrapper() });

    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data?.total).toBe(1);
  });
});

describe('enabled guards', () => {
  it('does not fetch API keys until both tenant and environment are set', async () => {
    mocks.listAPIKeys.mockResolvedValue({ success: true, data: { data: [], total: 0 } });

    const initialProps: { tenant: string | null; env: string | null } = {
      tenant: 't1',
      env: null,
    };
    const { result, rerender } = renderHook(
      ({ tenant, env }) => useAPIKeys(tenant, env),
      { wrapper: wrapper(), initialProps }
    );

    expect(result.current.fetchStatus).toBe('idle');
    expect(mocks.listAPIKeys).not.toHaveBeenCalled();

    rerender({ tenant: 't1', env: 'e1' });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(mocks.listAPIKeys).toHaveBeenCalledWith('t1', 'e1');
  });

  it('holds provider configs, webhooks and environments idle without a scope', () => {
    const a = renderHook(() => useEnvironments(null), { wrapper: wrapper() });
    const b = renderHook(() => useProviderConfigs(null, null), { wrapper: wrapper() });
    const c = renderHook(() => useWebhooks('t1', null), { wrapper: wrapper() });

    expect(a.result.current.fetchStatus).toBe('idle');
    expect(b.result.current.fetchStatus).toBe('idle');
    expect(c.result.current.fetchStatus).toBe('idle');
    expect(mocks.listEnvironments).not.toHaveBeenCalled();
    expect(mocks.listProviderConfigs).not.toHaveBeenCalled();
    expect(mocks.listWebhooks).not.toHaveBeenCalled();
  });
});

describe('useInitialScope', () => {
  it('skips tenants that have no environment', async () => {
    mocks.listEnvironments.mockImplementation(async (tenantId: string) =>
      tenantId === 'empty'
        ? { success: true, data: { data: [], total: 0 } }
        : { success: true, data: { data: [{ id: 'env1', name: 'sandbox' }], total: 1 } }
    );

    const tenants = [
      { id: 'empty', name: 'Empty tenant' },
      { id: 'full', name: 'Tenant with env' },
    ];
    const { result } = renderHook(() => useInitialScope(tenants), { wrapper: wrapper() });

    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data?.tenant.id).toBe('full');
    expect(result.current.data?.environment.id).toBe('env1');
    expect(mocks.listEnvironments).toHaveBeenCalledTimes(2);
  });

  it('returns null when no tenant has an environment', async () => {
    mocks.listEnvironments.mockResolvedValue({
      success: true,
      data: { data: [], total: 0 },
    });

    const { result } = renderHook(
      () => useInitialScope([{ id: 'a', name: 'A' }, { id: 'b', name: 'B' }]),
      { wrapper: wrapper() }
    );

    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toBeNull();
  });

  it('stays idle for an empty tenant list', () => {
    const { result } = renderHook(() => useInitialScope([]), { wrapper: wrapper() });
    expect(result.current.fetchStatus).toBe('idle');
    expect(mocks.listEnvironments).not.toHaveBeenCalled();
  });
});

describe('remaining list hooks', () => {
  it('fetch their endpoints', async () => {
    mocks.listScenarios.mockResolvedValue({ success: true, data: { data: [{ id: 's1' }] } });
    mocks.listAuditLogs.mockResolvedValue({ success: true, data: { data: [{ id: 'a1' }] } });
    mocks.listAdminUsers.mockResolvedValue({ success: true, data: { data: [{ id: 'u1' }] } });
    mocks.listTransactions.mockResolvedValue({ success: true, data: { data: [], total: 0 } });

    const { useScenarios, useAuditLogs } = await import('@/lib/queries');

    const s = renderHook(() => useScenarios(), { wrapper: wrapper() });
    const a = renderHook(() => useAuditLogs(), { wrapper: wrapper() });
    const u = renderHook(() => useAdminUsers(), { wrapper: wrapper() });
    const t = renderHook(() => useTransactions({ limit: 5 }), { wrapper: wrapper() });

    await waitFor(() => expect(s.result.current.isSuccess).toBe(true));
    await waitFor(() => expect(a.result.current.isSuccess).toBe(true));
    await waitFor(() => expect(u.result.current.isSuccess).toBe(true));
    await waitFor(() => expect(t.result.current.isSuccess).toBe(true));

    expect(mocks.listScenarios).toHaveBeenCalled();
    expect(mocks.listAuditLogs).toHaveBeenCalled();
    expect(mocks.listAdminUsers).toHaveBeenCalled();
    expect(mocks.listTransactions).toHaveBeenCalledWith({ limit: 5 });
  });
});