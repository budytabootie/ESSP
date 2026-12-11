import { apiClient, type Environment } from '@/lib/api-client';

interface TenantLike {
  id: string;
  name: string;
}

/**
 * Picks a sensible initial tenant/environment pair for pages scoped to
 * tenant + environment.
 *
 * Tenants do not necessarily have environments (a freshly created tenant has
 * none), so blindly selecting `tenants[0]` leaves the page stuck on an empty
 * environment and hides every downstream list. Walk the tenants in order and
 * use the first one that actually has an environment.
 */
export async function findInitialTenantEnvironment<T extends TenantLike>(
  tenants: T[]
): Promise<{ tenant: T; environments: Environment[]; environment: Environment } | null> {
  for (const tenant of tenants) {
    const response = await apiClient.listEnvironments(tenant.id);
    const environments = (response.success ? response.data?.data : null) ?? [];
    if (environments.length > 0) {
      return { tenant, environments, environment: environments[0] };
    }
  }
  return null;
}