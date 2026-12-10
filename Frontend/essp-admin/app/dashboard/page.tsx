'use client';

import { useEffect, useState, useTransition } from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { apiClient } from '@/lib/api-client';
import { Users, Server, Key, Activity } from 'lucide-react';

export default function DashboardPage() {
  const [stats, setStats] = useState({
    tenants: 0,
    environments: 0,
    apiKeys: 0,
    transactions: 0,
  });
  const [isPending, startTransition] = useTransition();

  useEffect(() => {
    const fetchStats = async () => {
      try {
        const tenantsRes = await apiClient.listTenants(1, 100);
        startTransition(() => {
          setStats({
            tenants: tenantsRes.data?.total || 0,
            environments: 0, // Will calculate from all tenants
            apiKeys: 0,
            transactions: 0,
          });
        });
      } catch (error) {
        console.error('Failed to fetch stats:', error);
      }
    };

    fetchStats();
  }, []);

  const statCards = [
    {
      title: 'Total Tenants',
      value: stats.tenants,
      icon: Users,
      color: 'text-blue-600',
      bgColor: 'bg-blue-50',
    },
    {
      title: 'Environments',
      value: stats.environments,
      icon: Server,
      color: 'text-green-600',
      bgColor: 'bg-green-50',
    },
    {
      title: 'API Keys',
      value: stats.apiKeys,
      icon: Key,
      color: 'text-purple-600',
      bgColor: 'bg-purple-50',
    },
    {
      title: 'Transactions',
      value: stats.transactions,
      icon: Activity,
      color: 'text-orange-600',
      bgColor: 'bg-orange-50',
    },
  ];

  if (isPending && stats.tenants === 0) {
    return (
      <div className="flex items-center justify-center h-96">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-primary"></div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold text-gray-900">Dashboard</h1>
        <p className="mt-2 text-gray-600">
          Overview of your ESSP platform
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        {statCards.map((stat) => (
          <Card key={stat.title}>
            <CardHeader className="flex flex-row items-center justify-between pb-2">
              <CardTitle className="text-sm font-medium text-gray-600">
                {stat.title}
              </CardTitle>
              <div className={`p-2 rounded-lg ${stat.bgColor}`}>
                <stat.icon className={`w-4 h-4 ${stat.color}`} />
              </div>
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{stat.value}</div>
            </CardContent>
          </Card>
        ))}
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Quick Actions</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <a
              href="/dashboard/tenants"
              className="p-4 border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors"
            >
              <h3 className="font-semibold text-gray-900">Manage Tenants</h3>
              <p className="mt-1 text-sm text-gray-600">
                Create and manage tenant accounts
              </p>
            </a>
            <a
              href="/dashboard/api-keys"
              className="p-4 border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors"
            >
              <h3 className="font-semibold text-gray-900">API Keys</h3>
              <p className="mt-1 text-sm text-gray-600">
                Generate and manage API keys
              </p>
            </a>
            <a
              href="/dashboard/transactions"
              className="p-4 border border-gray-200 rounded-lg hover:bg-gray-50 transition-colors"
            >
              <h3 className="font-semibold text-gray-900">View Transactions</h3>
              <p className="mt-1 text-sm text-gray-600">
                Monitor platform transactions
              </p>
            </a>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
