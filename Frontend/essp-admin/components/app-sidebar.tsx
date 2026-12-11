'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { cn } from 'cn';
import {
  LayoutDashboard,
  Users,
  Server,
  Key,
  Settings,
  Layers,
  Webhook,
  FileText,
  Activity,
  Shield,
} from 'lucide-react';

const groups: {
  label: string;
  items: { name: string; href: string; icon: typeof LayoutDashboard }[];
}[] = [
  {
    label: 'Overview',
    items: [{ name: 'Dashboard', href: '/dashboard', icon: LayoutDashboard }],
  },
  {
    label: 'Platform',
    items: [
      { name: 'Tenants', href: '/dashboard/tenants', icon: Users },
      { name: 'Environments', href: '/dashboard/environments', icon: Server },
      { name: 'API Keys', href: '/dashboard/api-keys', icon: Key },
      { name: 'Provider Configs', href: '/dashboard/provider-configs', icon: Settings },
      { name: 'Scenarios', href: '/dashboard/scenarios', icon: Layers },
    ],
  },
  {
    label: 'Operations',
    items: [
      { name: 'Webhooks', href: '/dashboard/webhooks', icon: Webhook },
      { name: 'Transactions', href: '/dashboard/transactions', icon: FileText },
      { name: 'Audit Logs', href: '/dashboard/audit-logs', icon: Activity },
      { name: 'Admin Users', href: '/dashboard/admin-users', icon: Shield },
    ],
  },
];

/** Inline brand mark shared by the desktop rail and the mobile sheet. */
export function SidebarBrand({ className }: { className?: string }) {
  return (
    <div className={cn('flex h-14 items-center gap-2 border-b border-sidebar-border px-4', className)}>
      <div className="flex size-7 items-center justify-center rounded-md bg-sidebar-primary text-xs font-semibold text-sidebar-primary-foreground">
        E
      </div>
      <div className="leading-none">
        <p className="text-sm font-semibold text-sidebar-foreground">ESSP</p>
        <p className="mt-0.5 text-[11px] text-muted-foreground">Admin</p>
      </div>
    </div>
  );
}

/** Navigation list, reused by the fixed desktop rail and the mobile sheet. */
export function SidebarNav({ onNavigate }: { onNavigate?: () => void }) {
  const pathname = usePathname();

  return (
    <nav className="flex-1 overflow-y-auto px-3 py-4">
      {groups.map((group) => (
        <div key={group.label} className="mb-5">
          <p className="mb-1.5 px-2 text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
            {group.label}
          </p>
          <ul className="space-y-0.5">
            {group.items.map((item) => {
              const active =
                item.href === '/dashboard'
                  ? pathname === '/dashboard'
                  : pathname.startsWith(item.href);
              return (
                <li key={item.href}>
                  <Link
                    href={item.href}
                    onClick={onNavigate}
                    aria-current={active ? 'page' : undefined}
                    className={cn(
                      'flex items-center gap-2.5 rounded-md px-2 py-1.5 text-sm transition-colors',
                      active
                        ? 'bg-sidebar-accent font-medium text-sidebar-accent-foreground'
                        : 'text-muted-foreground hover:bg-sidebar-accent/60 hover:text-sidebar-foreground'
                    )}
                  >
                    <item.icon className="size-4 shrink-0" aria-hidden="true" />
                    {item.name}
                  </Link>
                </li>
              );
            })}
          </ul>
        </div>
      ))}
    </nav>
  );
}

export function AppSidebar() {
  return (
    <aside className="sticky top-0 hidden h-screen w-60 shrink-0 flex-col border-r border-sidebar-border bg-sidebar md:flex">
      <SidebarBrand />
      <SidebarNav />
    </aside>
  );
}