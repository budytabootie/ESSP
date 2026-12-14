const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

interface ApiResponse<T> {
  success: boolean;
  data: T | null;
  error?: {
    code: string;
    message: string;
  };
  meta?: {
    request_id?: string;
  };
}

// Backend returns paginated responses with this envelope. `data` is always an
// array (never null) via the backend's normalizeSlice helper.
interface PaginatedResponse<T> {
  data: T[];
  page: number;
  limit: number;
  total: number;
  total_pages: number;
}

interface Tenant {
  id: string;
  name: string;
  slug: string;
  status: string;
  metadata: string;
  created_at: string;
  updated_at: string;
}

type TenantListResponse = PaginatedResponse<Tenant>;

export interface Environment {
  id: string;
  tenant_id: string;
  name: string;
  slug: string;
  execution_mode: string;
  status: string;
  settings: string;
  created_at: string;
  updated_at: string;
}

type EnvironmentListResponse = PaginatedResponse<Environment>;

interface APIKey {
  id: string;
  tenant_id: string;
  environment_id: string;
  name: string;
  key_prefix: string;
  scopes: string[];
  status: string;
  expires_at: string | null;
  last_used_at: string | null;
  created_at: string;
}

type APIKeyListResponse = PaginatedResponse<APIKey>;

interface Transaction {
  id: string;
  tenant_id: string;
  tenant_name?: string;
  environment_id: string;
  module_id: string;
  module_code?: string;
  transaction_ref: string;
  provider_ref?: string;
  status: string;
  amount_minor: number;
  currency: string;
  created_at: string;
  updated_at: string;
}

interface APIKeyCreateResponse {
  key: string;
  key_prefix: string;
  api_key: APIKey;
}

type ModuleListResponse = PaginatedResponse<Module>;

interface Module {
  id: string;
  code: string;
  name: string;
}

type ProviderListResponse = PaginatedResponse<Provider>;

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

type ProviderConfigListResponse = PaginatedResponse<ProviderConfig>;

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

type ScenarioListResponse = PaginatedResponse<Scenario>;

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

type WebhookListResponse = PaginatedResponse<Webhook>;

export interface WebhookDelivery {
  id: string;
  tenant_id: string;
  environment_id: string;
  endpoint_id: string;
  event_id: string;
  attempt_number: number;
  status: string;
  response_status?: number;
  error_message?: string;
  scheduled_at: string;
  delivered_at?: string | null;
  created_at: string;
}

type WebhookDeliveryListResponse = PaginatedResponse<WebhookDelivery>;

export interface OverviewActivity {
  kind: 'transaction' | 'audit';
  id: string;
  label: string;
  detail: string;
  status?: string;
  created_at: string;
}

export interface Overview {
  tenants: number;
  active_modules: number;
  total_modules: number;
  transactions: number;
  success: number;
  failure: number;
  other_status: number;
  status_breakdown: Record<string, number>;
  recent_activity: OverviewActivity[];
}

interface AuditLog {
  id: string;
  tenant_id: string | null;
  actor_type: string;
  actor_id: string | null;
  action: string;
  resource_type: string;
  resource_id: string;
  changes: Record<string, unknown> | null;
  ip_address: string;
  created_at: string;
}

type AuditLogListResponse = PaginatedResponse<AuditLog>;

interface AdminUser {
  id: string;
  username: string;
  email: string;
  role: string;
  status: string;
  created_at: string;
  last_login_at: string | null;
}

type AdminUserListResponse = PaginatedResponse<AdminUser>;

interface LoginResponse {
  token: string;
  expires_at: string;
  admin: {
    id: string;
    username: string;
    email: string;
    role: string;
    status: string;
  };
}

interface MeResponse {
  id: string;
  username: string;
  email: string;
  role: string;
  status: string;
  created_at: string;
}

class ApiClient {
  private baseUrl: string;
  private token: string | null = null;

  constructor(baseUrl: string = API_BASE_URL) {
    this.baseUrl = baseUrl;
    if (typeof window !== 'undefined') {
      this.token = localStorage.getItem('admin_token');
    }
  }

  setToken(token: string) {
    this.token = token;
    if (typeof window !== 'undefined') {
      localStorage.setItem('admin_token', token);
    }
  }

  clearToken() {
    this.token = null;
    if (typeof window !== 'undefined') {
      localStorage.removeItem('admin_token');
    }
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<ApiResponse<T>> {
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
      ...options.headers as Record<string, string>,
    };

    if (this.token) {
      headers['Authorization'] = `Bearer ${this.token}`;
    }

    const response = await fetch(`${this.baseUrl}${endpoint}`, {
      ...options,
      headers,
    });

    if (!response.ok) {
      const errorText = await response.text();
      throw new Error(`HTTP ${response.status}: ${errorText}`);
    }

    const data = await response.json();
    return data as ApiResponse<T>;
  }

  // Auth
  async login(email: string, password: string) {
    const response = await this.request<LoginResponse>('/admin/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    });

    if (response.success && response.data) {
      this.setToken(response.data.token);
    }

    return response;
  }

  async logout() {
    await this.request('/admin/auth/logout', { method: 'POST' });
    this.clearToken();
  }

  async me() {
    return this.request<MeResponse>('/admin/auth/me');
  }

  // Tenants
  async listTenants(page = 1, limit = 20) {
    return this.request<TenantListResponse>(`/admin/tenants?page=${page}&limit=${limit}`);
  }

  async getTenant(id: string) {
    return this.request<Tenant>(`/admin/tenants/${id}`);
  }

  async createTenant(data: { name: string; slug: string; status: string; metadata?: object }) {
    return this.request<Tenant>('/admin/tenants', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async updateTenant(id: string, data: { name?: string; slug?: string; status?: string; metadata?: object }) {
    return this.request<Tenant>(`/admin/tenants/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  async deleteTenant(id: string) {
    return this.request<void>(`/admin/tenants/${id}`, { method: 'DELETE' });
  }

  // Environments
  async listEnvironments(tenantId: string) {
    return this.request<EnvironmentListResponse>(`/admin/tenants/${tenantId}/environments`);
  }

  async createEnvironment(tenantId: string, data: {
    name: string;
    slug: string;
    execution_mode: string;
    status: string;
    settings?: object;
  }) {
    return this.request<Environment>(`/admin/tenants/${tenantId}/environments`, {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async updateEnvironment(tenantId: string, envId: string, data: {
    name?: string;
    slug?: string;
    execution_mode?: string;
    status?: string;
    settings?: Record<string, unknown>;
  }) {
    return this.request<Environment>(`/admin/tenants/${tenantId}/environments/${envId}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  async deleteEnvironment(tenantId: string, envId: string) {
    return this.request<void>(`/admin/tenants/${tenantId}/environments/${envId}`, {
      method: 'DELETE',
    });
  }

  // API Keys
  async listAPIKeys(tenantId: string, envId: string) {
    return this.request<APIKeyListResponse>(`/admin/tenants/${tenantId}/environments/${envId}/api-keys`);
  }

  async createAPIKey(tenantId: string, envId: string, data: {
    name: string;
    scopes: string[];
    environment_id: string;
    expires_at?: string;
  }) {
    return this.request<APIKeyCreateResponse>(`/admin/tenants/${tenantId}/environments/${envId}/api-keys`, {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async revokeAPIKey(tenantId: string, envId: string, keyId: string) {
    return this.request<void>(`/admin/tenants/${tenantId}/environments/${envId}/api-keys/${keyId}`, {
      method: 'DELETE',
    });
  }

  // Transactions
  async listTransactions(params?: {
    tenant_id?: string;
    module_id?: string;
    status?: string;
    page?: number;
    limit?: number;
  }) {
    const query = new URLSearchParams();
    if (params?.tenant_id) query.set('tenant_id', params.tenant_id);
    if (params?.module_id) query.set('module_id', params.module_id);
    if (params?.status) query.set('status', params.status);
    if (params?.page) query.set('page', params.page.toString());
    if (params?.limit) query.set('limit', params.limit.toString());

    return this.request<PaginatedResponse<Transaction>>(`/admin/transactions?${query.toString()}`);
  }

  // Modules
  async listModules() {
    return this.request<ModuleListResponse>('/admin/modules');
  }

  // Providers
  async listProviders() {
    return this.request<ProviderListResponse>('/admin/providers');
  }

  // Provider Configs (payload uses the backend field name `configuration`)
  async listProviderConfigs(tenantId: string, envId: string) {
    return this.request<ProviderConfigListResponse>(`/admin/tenants/${tenantId}/environments/${envId}/provider-configs`);
  }

  async createProviderConfig(tenantId: string, envId: string, data: {
    provider_id: string;
    configuration: Record<string, unknown>;
    secret_reference?: string;
  }) {
    return this.request<ProviderConfig>(`/admin/tenants/${tenantId}/environments/${envId}/provider-configs`, {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async updateProviderConfig(tenantId: string, envId: string, configId: string, data: {
    status?: string;
    configuration?: Record<string, unknown>;
  }) {
    return this.request<ProviderConfig>(`/admin/tenants/${tenantId}/environments/${envId}/provider-configs/${configId}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  async deleteProviderConfig(tenantId: string, envId: string, configId: string) {
    return this.request<void>(`/admin/tenants/${tenantId}/environments/${envId}/provider-configs/${configId}`, {
      method: 'DELETE',
    });
  }

  // Scenarios (rules are versioned server-side; scope is derived from tenant_id)
  async listScenarios() {
    return this.request<ScenarioListResponse>('/admin/scenarios');
  }

  async createScenario(data: {
    tenant_id?: string | null;
    module_id: string;
    code: string;
    name: string;
    description?: string;
    rules?: Record<string, unknown>;
  }) {
    return this.request<Scenario>('/admin/scenarios', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async updateScenario(scenarioId: string, data: {
    name?: string;
    description?: string;
    status?: string;
    rules?: Record<string, unknown>;
  }) {
    return this.request<Scenario>(`/admin/scenarios/${scenarioId}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  async deleteScenario(scenarioId: string) {
    return this.request<void>(`/admin/scenarios/${scenarioId}`, {
      method: 'DELETE',
    });
  }

  // Webhooks (backend expects name/url/events[])
  async listWebhooks(tenantId: string, envId: string) {
    return this.request<WebhookListResponse>(`/admin/tenants/${tenantId}/environments/${envId}/webhooks`);
  }

  async createWebhook(tenantId: string, envId: string, data: {
    name: string;
    url: string;
    secret_reference?: string;
    events?: string[];
  }) {
    return this.request<Webhook>(`/admin/tenants/${tenantId}/environments/${envId}/webhooks`, {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async updateWebhook(tenantId: string, envId: string, webhookId: string, data: {
    name?: string;
    url?: string;
    status?: string;
    secret_reference?: string;
    events?: string[];
  }) {
    return this.request<Webhook>(`/admin/tenants/${tenantId}/environments/${envId}/webhooks/${webhookId}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  async deleteWebhook(tenantId: string, envId: string, webhookId: string) {
    return this.request<void>(`/admin/tenants/${tenantId}/environments/${envId}/webhooks/${webhookId}`, {
      method: 'DELETE',
    });
  }

  async listWebhookDeliveries(tenantId: string, envId: string, webhookId: string, page = 1, limit = 20) {
    return this.request<WebhookDeliveryListResponse>(
      `/admin/tenants/${tenantId}/environments/${envId}/webhooks/${webhookId}/deliveries?page=${page}&limit=${limit}`
    );
  }

  // Dashboard overview
  async getOverview() {
    return this.request<Overview>('/admin/overview');
  }

  // Audit Logs
  async listAuditLogs() {
    return this.request<AuditLogListResponse>('/admin/audit-logs');
  }

  // Admin Users
  async listAdminUsers() {
    return this.request<AdminUserListResponse>('/admin/users');
  }

  async createAdminUser(data: {
    username: string;
    email: string;
    password: string;
    role: string;
    status: string;
  }) {
    return this.request<AdminUser>('/admin/users', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async updateAdminUser(userId: string, data: {
    email?: string;
    password?: string;
    role?: string;
    status?: string;
  }) {
    return this.request<AdminUser>(`/admin/users/${userId}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    });
  }

  async deleteAdminUser(userId: string) {
    return this.request<void>(`/admin/users/${userId}`, {
      method: 'DELETE',
    });
  }
}

export const apiClient = new ApiClient();