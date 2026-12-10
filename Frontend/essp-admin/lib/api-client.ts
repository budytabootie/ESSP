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

// Backend returns paginated responses with this structure
interface PaginatedResponse<T> {
  Data: T[];
  Page: number;
  Limit: number;
  Total: number;
  TotalPages: number;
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

interface TenantListResponse {
  Data: Tenant[];
  Page: number;
  Limit: number;
  Total: number;
  TotalPages: number;
}

interface Environment {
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

interface EnvironmentListResponse {
  Data: Environment[];
  Page: number;
  Limit: number;
  Total: number;
  TotalPages: number;
}

interface APIKey {
  id: string;
  tenant_id: string;
  environment_id: string;
  name: string;
  key_prefix: string;
  scopes: string;
  status: string;
  expires_at: string | null;
  last_used_at: string | null;
  created_at: string;
}

interface APIKeyListResponse {
  Data: APIKey[];
  Page: number;
  Limit: number;
  Total: number;
  TotalPages: number;
}

interface APIKeyCreateResponse {
  id: string;
  key: string;
  key_prefix: string;
  name: string;
  scopes: string;
  status: string;
  created_at: string;
}

interface Module {
  id: string;
  code: string;
  name: string;
}

interface ModuleListResponse {
  Data: Module[];
  Page: number;
  Limit: number;
  Total: number;
  TotalPages: number;
}

interface Provider {
  id: string;
  code: string;
  name: string;
}

interface ProviderListResponse {
  Data: Provider[];
  Page: number;
  Limit: number;
  Total: number;
  TotalPages: number;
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

interface ProviderConfigListResponse {
  Data: ProviderConfig[];
  Page: number;
  Limit: number;
  Total: number;
  TotalPages: number;
}

interface Scenario {
  id: string;
  tenant_id: string | null;
  module_id: string;
  code: string;
  name: string;
  description: string;
  rules: string;
  status: string;
  created_at: string;
  module_code?: string;
}

interface ScenarioListResponse {
  Data: Scenario[];
  Page: number;
  Limit: number;
  Total: number;
  TotalPages: number;
}

interface Webhook {
  id: string;
  tenant_id: string;
  environment_id: string;
  url: string;
  events: string;
  secret: string;
  status: string;
  retry_count: number;
  created_at: string;
  last_triggered_at: string | null;
}

interface WebhookListResponse {
  Data: Webhook[];
  Page: number;
  Limit: number;
  Total: number;
  TotalPages: number;
}

interface AuditLog {
  id: string;
  admin_id: string;
  admin_username: string;
  action: string;
  resource_type: string;
  resource_id: string;
  details: string;
  ip_address: string;
  user_agent: string;
  created_at: string;
}

interface AuditLogListResponse {
  Data: AuditLog[];
  Page: number;
  Limit: number;
  Total: number;
  TotalPages: number;
}

interface AdminUser {
  id: string;
  username: string;
  email: string;
  role: string;
  status: string;
  created_at: string;
  last_login_at: string | null;
}

interface AdminUserListResponse {
  Data: AdminUser[];
  Page: number;
  Limit: number;
  Total: number;
  TotalPages: number;
}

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

  async updateEnvironment(tenantId: string, envId: string, data: any) {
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

    return this.request<{ transactions: any[]; total: number }>(`/admin/transactions?${query.toString()}`);
  }

  // Modules
  async listModules() {
    return this.request<ModuleListResponse>('/admin/modules');
  }

  // Providers
  async listProviders() {
    return this.request<ProviderListResponse>('/admin/providers');
  }

  // Provider Configs
  async listProviderConfigs(tenantId: string, envId: string) {
    return this.request<ProviderConfigListResponse>(`/admin/tenants/${tenantId}/environments/${envId}/provider-configs`);
  }

  async createProviderConfig(tenantId: string, envId: string, data: any) {
    return this.request<ProviderConfig>(`/admin/tenants/${tenantId}/environments/${envId}/provider-configs`, {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async updateProviderConfig(tenantId: string, envId: string, configId: string, data: any) {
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

  // Scenarios
  async listScenarios() {
    return this.request<ScenarioListResponse>('/admin/scenarios');
  }

  async createScenario(data: any) {
    return this.request<Scenario>('/admin/scenarios', {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async updateScenario(scenarioId: string, data: any) {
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

  // Webhooks
  async listWebhooks(tenantId: string, envId: string) {
    return this.request<WebhookListResponse>(`/admin/tenants/${tenantId}/environments/${envId}/webhooks`);
  }

  async createWebhook(tenantId: string, envId: string, data: any) {
    return this.request<Webhook>(`/admin/tenants/${tenantId}/environments/${envId}/webhooks`, {
      method: 'POST',
      body: JSON.stringify(data),
    });
  }

  async updateWebhook(tenantId: string, envId: string, webhookId: string, data: any) {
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

  async updateAdminUser(userId: string, data: any) {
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