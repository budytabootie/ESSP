import { z } from 'zod';

// Tenant validation
export const tenantSchema = z.object({
  name: z.string().min(1, 'Name is required').max(100, 'Name too long'),
  slug: z.string().min(1, 'Slug is required').max(50, 'Slug too long').regex(/^[a-z0-9-]+$/, 'Slug must be lowercase alphanumeric with hyphens'),
  status: z.enum(['active', 'inactive', 'suspended']),
  metadata: z.record(z.string(), z.any()).optional(),
});

// Environment validation
export const environmentSchema = z.object({
  name: z.string().min(1, 'Name is required').max(100),
  slug: z.string().min(1, 'Slug is required').max(50).regex(/^[a-z0-9-]+$/),
  execution_mode: z.enum(['simulation', 'live', 'replay']),
  status: z.enum(['active', 'inactive', 'maintenance']),
  settings: z.record(z.string(), z.any()).optional(),
});

// API Key validation
export const apiKeySchema = z.object({
  name: z.string().min(1, 'Name is required').max(100),
  scopes: z.array(z.string()).min(1, 'At least one scope is required'),
  expires_at: z.string().optional(),
});

// Provider Config validation
export const providerConfigSchema = z.object({
  module_id: z.string().min(1, 'Module is required'),
  provider_id: z.string().min(1, 'Provider is required'),
  config_data: z.string().min(1, 'Config data is required'),
  status: z.enum(['active', 'inactive']),
});

// Scenario validation
export const scenarioSchema = z.object({
  tenant_id: z.string().optional(),
  module_id: z.string().min(1, 'Module is required'),
  code: z.string().min(1, 'Code is required').max(100),
  name: z.string().min(1, 'Name is required').max(200),
  description: z.string().max(500).optional(),
  rules: z.string().min(1, 'Rules are required'),
  status: z.enum(['active', 'inactive']),
});

// Webhook validation
export const webhookSchema = z.object({
  url: z.string().url('Invalid URL'),
  events: z.array(z.string()).min(1, 'At least one event is required'),
  status: z.enum(['active', 'inactive']),
});

// Admin User validation
export const adminUserSchema = z.object({
  username: z.string().min(3, 'Username must be at least 3 characters').max(50),
  email: z.string().email('Invalid email address'),
  password: z.string().min(8, 'Password must be at least 8 characters').optional(),
  role: z.enum(['admin', 'super_admin']),
  status: z.enum(['active', 'inactive']),
});

// Login validation
export const loginSchema = z.object({
  username: z.string().min(1, 'Username is required'),
  password: z.string().min(1, 'Password is required'),
});

export type TenantFormData = z.infer<typeof tenantSchema>;
export type EnvironmentFormData = z.infer<typeof environmentSchema>;
export type APIKeyFormData = z.infer<typeof apiKeySchema>;
export type ProviderConfigFormData = z.infer<typeof providerConfigSchema>;
export type ScenarioFormData = z.infer<typeof scenarioSchema>;
export type WebhookFormData = z.infer<typeof webhookSchema>;
export type AdminUserFormData = z.infer<typeof adminUserSchema>;
export type LoginFormData = z.infer<typeof loginSchema>;
