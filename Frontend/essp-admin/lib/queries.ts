import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient, type Environment } from '@/lib/api-client';

/**
 * Server-state hooks for the admin console.
 *
 * Every list page previously hand-rolled the same three pieces: a useEffect
 * fetch, a `loading` flag, and a `loadError` flag. That pattern produced
 * duplicated state, exhaustive-deps warnings, and set-state-in-effect errors.
 * These hooks replace it: loading and error come from the query itself.
 *
 * Mutations invalidate the query keys they affect, so a delete or create
 * refreshes the list without a manual refetch call.
 */

export const keys = {
  tenants: ['tenants'] as const,
  environments: (tenantId: string) => ['environments', tenantId] as const,
  apiKeys: (tenantId: string, envId: string) => ['api-keys', tenantId, envId] as const,
  providerConfigs: (tenantId: string, envId: string) =>
    ['provider-configs', tenantId, envId] as const,
  webhooks: (tenantId: string, envId: string) => ['webhooks', tenantId, envId] as const,
  scenarios: ['scenarios'] as const,
  modules: ['modules'] as const,
  providers: ['providers'] as const,
  transactions: (filters: Record<string, unknown>) => ['transactions', filters] as const,
  auditLogs: ['audit-logs'] as const,
  adminUsers: ['admin-users'] as const,
  overview: ['overview'] as const,
  webhookDeliveries: (tenantId: string, envId: string, webhookId: string) =>
    ['webhook-deliveries', tenantId, envId, webhookId] as const,
};

/** Unwraps the API envelope, throwing so React Query records an error state. */
function unwrap<T>(response: { success: boolean; data?: T | null; error?: { message: string } }): T {
  if (!response.success || !response.data) {
    throw new Error(response.error?.message ?? 'Request failed');
  }
  return response.data;
}

export function useTenants(page = 1, limit = 100) {
  return useQuery({
    queryKey: [...keys.tenants, page, limit],
    queryFn: async () => unwrap(await apiClient.listTenants(page, limit)),
  });
}

export function useEnvironments(tenantId: string | null) {
  return useQuery({
    queryKey: keys.environments(tenantId ?? ''),
    queryFn: async () => unwrap(await apiClient.listEnvironments(tenantId as string)),
    enabled: Boolean(tenantId),
  });
}

export function useAPIKeys(tenantId: string | null, envId: string | null) {
  return useQuery({
    queryKey: keys.apiKeys(tenantId ?? '', envId ?? ''),
    queryFn: async () => unwrap(await apiClient.listAPIKeys(tenantId as string, envId as string)),
    enabled: Boolean(tenantId && envId),
  });
}

export function useProviderConfigs(tenantId: string | null, envId: string | null) {
  return useQuery({
    queryKey: keys.providerConfigs(tenantId ?? '', envId ?? ''),
    queryFn: async () =>
      unwrap(await apiClient.listProviderConfigs(tenantId as string, envId as string)),
    enabled: Boolean(tenantId && envId),
  });
}

export function useWebhooks(tenantId: string | null, envId: string | null) {
  return useQuery({
    queryKey: keys.webhooks(tenantId ?? '', envId ?? ''),
    queryFn: async () => unwrap(await apiClient.listWebhooks(tenantId as string, envId as string)),
    enabled: Boolean(tenantId && envId),
  });
}

export function useScenarios() {
  return useQuery({
    queryKey: keys.scenarios,
    queryFn: async () => unwrap(await apiClient.listScenarios()),
  });
}

export function useModules() {
  return useQuery({
    queryKey: keys.modules,
    queryFn: async () => unwrap(await apiClient.listModules()),
  });
}

export function useProviders() {
  return useQuery({
    queryKey: keys.providers,
    queryFn: async () => unwrap(await apiClient.listProviders()),
  });
}

export function useAuditLogs() {
  return useQuery({
    queryKey: keys.auditLogs,
    queryFn: async () => unwrap(await apiClient.listAuditLogs()),
  });
}

export function useAdminUsers() {
  return useQuery({
    queryKey: keys.adminUsers,
    queryFn: async () => unwrap(await apiClient.listAdminUsers()),
  });
}

export function useTransactions(filters: Record<string, unknown>) {
  return useQuery({
    queryKey: keys.transactions(filters),
    queryFn: async () =>
      unwrap(await apiClient.listTransactions(filters as Parameters<typeof apiClient.listTransactions>[0])),
  });
}

/** Dashboard summary: totals, success/failure split, recent activity. */
export function useOverview() {
  return useQuery({
    queryKey: keys.overview,
    queryFn: async () => unwrap(await apiClient.getOverview()),
  });
}

/** Delivery attempts for one webhook endpoint. */
export function useWebhookDeliveries(
  tenantId: string | null,
  envId: string | null,
  webhookId: string | null
) {
  return useQuery({
    queryKey: keys.webhookDeliveries(tenantId ?? '', envId ?? '', webhookId ?? ''),
    queryFn: async () =>
      unwrap(
        await apiClient.listWebhookDeliveries(
          tenantId as string,
          envId as string,
          webhookId as string
        )
      ),
    enabled: Boolean(tenantId && envId && webhookId),
  });
}

/**
 * Picks the first tenant that actually has an environment, for pages scoped to
 * tenant + environment. Tenants are not required to have environments.
 */
export function useInitialScope(tenants: { id: string; name: string }[] | undefined) {
  return useQuery({
    queryKey: ['initial-scope', tenants?.map((t) => t.id).join(',')],
    enabled: Boolean(tenants && tenants.length > 0),
    staleTime: Infinity,
    queryFn: async () => {
      for (const tenant of tenants ?? []) {
        const envs = unwrap(await apiClient.listEnvironments(tenant.id)) as {
          data: Environment[];
        };
        if (envs.data.length > 0) {
          return { tenant, environments: envs.data, environment: envs.data[0] };
        }
      }
      return null;
    },
  });
}

/** Invalidates every query a mutation can affect. */
export function useInvalidate() {
  const queryClient = useQueryClient();
  return (queryKey: readonly unknown[]) =>
    queryClient.invalidateQueries({ queryKey: queryKey as unknown[] });
}

export { useMutation, useQueryClient };