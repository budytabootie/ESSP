'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useAuth } from '@/lib/auth-context';
import { ThemeToggle } from '@/components/theme-toggle';
import { MobileNav } from '@/components/mobile-nav';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { cn } from 'cn';
import { ChevronRight, LogOut, User } from 'lucide-react';

const labelMap: Record<string, string> = {
  dashboard: 'Dashboard',
  tenants: 'Tenants',
  environments: 'Environments',
  'api-keys': 'API Keys',
  'provider-configs': 'Provider Configs',
  scenarios: 'Scenarios',
  webhooks: 'Webhooks',
  transactions: 'Transactions',
  'audit-logs': 'Audit Logs',
  'admin-users': 'Admin Users',
};

export function AppHeader() {
  const pathname = usePathname();
  const { admin, logout } = useAuth();

  // Breadcrumb from the URL: Dashboard / Section.
  const segments = pathname.split('/').filter(Boolean);
  const crumbs = segments.slice(1).map((seg) => labelMap[seg] ?? seg);
  const initials = (admin?.username ?? '?').slice(0, 2).toUpperCase();

  return (
    <header className="sticky top-0 z-30 flex h-14 items-center justify-between gap-3 border-b border-border bg-background/85 px-4 backdrop-blur sm:px-6">
      <div className="flex min-w-0 items-center gap-2">
        <MobileNav />
        <nav aria-label="Breadcrumb" className="flex min-w-0 items-center gap-1.5 text-sm">
          <Link href="/dashboard" className="shrink-0 text-muted-foreground transition-colors hover:text-foreground">
            Dashboard
          </Link>
          {crumbs.map((c, i) => (
            <span key={i} className="flex min-w-0 items-center gap-1.5">
              <ChevronRight className="size-3.5 shrink-0 text-muted-foreground/60" aria-hidden="true" />
              <span className={cn('truncate text-foreground', i === crumbs.length - 1 && 'font-medium')}>{c}</span>
            </span>
          ))}
        </nav>
      </div>

      <div className="flex items-center gap-1">
        <ThemeToggle />
        <DropdownMenu>
          <DropdownMenuTrigger className="flex items-center gap-2 rounded-full outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2">
            <span className="flex size-8 items-center justify-center rounded-full bg-foreground text-xs font-semibold text-background">
              {initials}
            </span>
            <span className="hidden text-left leading-tight sm:block">
              <span className="block text-sm font-medium text-foreground">{admin?.username}</span>
              <span className="block text-xs capitalize text-muted-foreground">
                {admin?.role?.replace('_', ' ')}
              </span>
            </span>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-52">
            <DropdownMenuGroup>
              <DropdownMenuLabel className="flex items-center gap-2">
                <User className="size-3.5" aria-hidden="true" />
                {admin?.email}
              </DropdownMenuLabel>
              <DropdownMenuItem variant="destructive" onClick={() => logout()} className="gap-2">
                <LogOut className="size-4" aria-hidden="true" />
                Sign out
              </DropdownMenuItem>
            </DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </header>
  );
}
