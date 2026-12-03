import { useState, useEffect, useCallback } from 'react';
import { useLocation, useSearchParams } from 'react-router-dom';
import { DashboardTemplate } from '../../components/templates';
import { AdminOverviewRow } from './AdminOverviewRow';
import { AdminActivityChart } from './AdminActivityChart';
import { AdminMembersTable } from './AdminMembersTable';
import {
  adminService,
  type AdminOverviewData,
  type AdminUserSummary,
  type DbHealthData,
} from '../../services/adminService';
import { useAuth } from '../../hooks';
import type { UserProfile } from '../../types';

const PAGE_LIMIT = 10;

export default function AdminDashboardPage() {
  const { user } = useAuth();
  const location = useLocation();
  const [searchParams, setSearchParams] = useSearchParams();
  const initialSearch = searchParams.get('search') || '';

  const [overview, setOverview] = useState<AdminOverviewData | null>(null);
  const [dbHealth, setDbHealth] = useState<DbHealthData | null>(null);
  const [overviewLoading, setOverviewLoading] = useState(true);
  const [overviewError, setOverviewError] = useState<string | null>(null);

  const [users, setUsers] = useState<AdminUserSummary[]>([]);
  const [totalUsers, setTotalUsers] = useState(0);
  const [offset, setOffset] = useState(0);
  const [search, setSearch] = useState(initialSearch);
  const [debouncedSearch, setDebouncedSearch] = useState(initialSearch);
  const [statusFilter, setStatusFilter] = useState('');
  const [roleFilter, setRoleFilter] = useState('');
  const [usersLoading, setUsersLoading] = useState(true);
  const [usersError, setUsersError] = useState<string | null>(null);

  const displayUser: UserProfile = {
    id: user?.id || '',
    name: user?.name || 'Administrator',
    email: user?.email || '',
    role: 'admin',
    avatarText:
      (user?.name || 'AD')
        .split(' ')
        .filter(Boolean)
        .map((n) => n[0])
        .join('')
        .slice(0, 2)
        .toUpperCase() || 'AD',
    workspaceName: 'Administrasi Sistem',
  };

  // Sync ?search= URL param into local state asynchronously
  useEffect(() => {
    const q = searchParams.get('search') ?? '';
    const timer = setTimeout(() => {
      setSearch((prev) => (prev !== q ? q : prev));
      setDebouncedSearch((prev) => (prev !== q ? q : prev));
      setOffset(0);
    }, 0);
    return () => clearTimeout(timer);
  }, [searchParams]);

  // Debounce user search input before querying backend
  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedSearch(search);
      setOffset(0);
    }, 300);
    return () => clearTimeout(timer);
  }, [search]);

  const fetchOverview = useCallback(async () => {
    setOverviewLoading(true);
    setOverviewError(null);
    try {
      const [ov, dbh] = await Promise.all([
        adminService.getOverview(),
        adminService.getDbHealth(),
      ]);
      setOverview(ov);
      setDbHealth(dbh);
    } catch (err: unknown) {
      setOverviewError(
        err instanceof Error ? err.message : 'Gagal memuat ringkasan sistem admin.'
      );
    } finally {
      setOverviewLoading(false);
    }
  }, []);

  const fetchUsers = useCallback(async () => {
    setUsersLoading(true);
    setUsersError(null);
    try {
      const data = await adminService.listUsers({
        limit: PAGE_LIMIT,
        offset,
        search: debouncedSearch,
        status: statusFilter,
        role: roleFilter,
      });
      setUsers(data.users || []);
      setTotalUsers(data.total || 0);
    } catch (err: unknown) {
      setUsersError(
        err instanceof Error ? err.message : 'Gagal memuat daftar akun pengguna.'
      );
      setUsers([]);
    } finally {
      setUsersLoading(false);
    }
  }, [offset, debouncedSearch, statusFilter, roleFilter]);

  useEffect(() => {
    const timer = setTimeout(() => {
      void fetchOverview();
    }, 0);
    return () => clearTimeout(timer);
  }, [fetchOverview]);

  useEffect(() => {
    const timer = setTimeout(() => {
      void fetchUsers();
    }, 0);
    return () => clearTimeout(timer);
  }, [fetchUsers]);

  // Smooth scroll when hash changes
  useEffect(() => {
    if (location.hash) {
      const el = document.getElementById(location.hash.slice(1));
      if (el) {
        el.scrollIntoView({ behavior: 'smooth', block: 'start' });
      }
    }
  }, [location.hash]);

  const handleSearchChange = (value: string) => {
    setSearch(value);
    setSearchParams((prev) => {
      if (value) {
        prev.set('search', value);
      } else {
        prev.delete('search');
      }
      return prev;
    });
  };

  const activeHash = location.hash.replace('#', '');

  return (
    <DashboardTemplate role="admin" currentUser={displayUser}>
      <div className="space-y-6">
        {/* Top Header & Real KPI Cards */}
        <div id="overview">
          <AdminOverviewRow
            userName={displayUser.name.split(' ')[0]}
            overview={overview}
            dbHealth={dbHealth}
            loading={overviewLoading}
            error={overviewError}
            onRefresh={fetchOverview}
          />
        </div>

        {/* Real Service Health & Audit Log Status */}
        <div id="system">
          <AdminActivityChart
            overview={overview}
            dbHealth={dbHealth}
            loading={overviewLoading}
            error={overviewError}
          />
        </div>

        {/* Real Database User Accounts Table */}
        <div id="members">
          <AdminMembersTable
            users={users}
            total={totalUsers}
            limit={PAGE_LIMIT}
            offset={offset}
            search={search}
            statusFilter={statusFilter}
            roleFilter={roleFilter}
            loading={usersLoading}
            error={usersError}
            onSearchChange={handleSearchChange}
            onStatusFilterChange={(val) => {
              setStatusFilter(val);
              setOffset(0);
            }}
            onRoleFilterChange={(val) => {
              setRoleFilter(val);
              setOffset(0);
            }}
            onPageChange={setOffset}
            onRetry={fetchUsers}
          />
        </div>

        {/* Factual RBAC & Environment Info Sections */}
        {activeHash === 'roles' && (
          <div id="roles" className="p-6 rounded-3xl bg-white border border-border shadow-soft-xs space-y-2 animate-fadeIn">
            <h3 className="text-sm font-bold text-text-primary">Peran & Kebijakan Kontrol Akses (RBAC)</h3>
            <p className="text-xs text-text-secondary leading-relaxed">
              Otorisasi ditegakkan di backend melalui JWT, <code className="text-emerald-700 bg-emerald-50 px-1 py-0.5 rounded font-mono">RequireRole</code>, dan tabel <code className="text-emerald-700 bg-emerald-50 px-1 py-0.5 rounded font-mono">role_permissions</code> untuk peran <code className="font-mono">user</code> (mahasiswa) dan <code className="font-mono">admin</code> (monitoring sistem & pengelolaan akun tanpa akses ke data produktivitas pribadi).
            </p>
          </div>
        )}

        {activeHash === 'settings' && (
          <div id="settings" className="p-6 rounded-3xl bg-white border border-border shadow-soft-xs space-y-2 animate-fadeIn">
            <h3 className="text-sm font-bold text-text-primary">Konfigurasi Sistem & Provisioning</h3>
            <p className="text-xs text-text-secondary leading-relaxed">
              Provisioning akun admin dikendalikan secara ketat melalui CLI backend (<code className="font-mono bg-slate-100 px-1 py-0.5 rounded">cmd/admin</code>) dan dinonaktifkan pada registrasi publik maupun Google OAuth. Status database dan autentikasi dipantau melalui endpoint <code className="font-mono bg-slate-100 px-1 py-0.5 rounded">/api/v1/admin/overview</code>.
            </p>
          </div>
        )}
      </div>
    </DashboardTemplate>
  );
}
