import { Badge, Avatar, ChevronRightIcon } from '../../components/atoms';
import { SearchInput } from '../../components/molecules';
import { cn, formatDate } from '../../utils';
import type { AdminUserSummary } from '../../services/adminService';

export interface AdminMembersTableProps {
  users: AdminUserSummary[];
  total: number;
  limit: number;
  offset: number;
  search: string;
  statusFilter: string;
  roleFilter: string;
  loading: boolean;
  error: string | null;
  onSearchChange: (value: string) => void;
  onStatusFilterChange: (value: string) => void;
  onRoleFilterChange: (value: string) => void;
  onPageChange: (nextOffset: number) => void;
  onRetry: () => void;
  className?: string;
}

function getInitials(name: string): string {
  return (
    name
      .split(' ')
      .filter(Boolean)
      .map((n) => n[0])
      .join('')
      .slice(0, 2)
      .toUpperCase() || 'US'
  );
}

export const AdminMembersTable = ({
  users,
  total,
  limit,
  offset,
  search,
  statusFilter,
  roleFilter,
  loading,
  error,
  onSearchChange,
  onStatusFilterChange,
  onRoleFilterChange,
  onPageChange,
  onRetry,
  className,
}: AdminMembersTableProps) => {
  const getStatusLabel = (status: string) => {
    switch (status.toLowerCase()) {
      case 'active':
        return 'Aktif';
      case 'inactive':
        return 'Tidak Aktif';
      case 'suspended':
        return 'Ditangguhkan';
      default:
        return status;
    }
  };

  const getStatusBadgeVariant = (status: string): 'emerald' | 'amber' | 'slate' => {
    switch (status.toLowerCase()) {
      case 'active':
        return 'emerald';
      case 'inactive':
        return 'amber';
      default:
        return 'slate';
    }
  };

  const currentStart = total === 0 ? 0 : offset + 1;
  const currentEnd = Math.min(offset + users.length, total);
  const hasPrev = offset > 0;
  const hasNext = offset + limit < total;

  return (
    <div
      className={cn(
        'bg-white rounded-2xl border border-border p-6 shadow-soft-sm space-y-4',
        className
      )}
    >
      {/* Header */}
      <div className="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-3 pb-2">
        <div>
          <h4 className="text-base font-bold text-text-primary tracking-tight">
            Daftar Akun Pengguna
          </h4>
          <p className="text-xs text-text-secondary font-medium">
            Data akun terverifikasi dari PostgreSQL ({total} total akun) — tanpa data produktivitas pribadi
          </p>
        </div>

        {/* Search & Filters */}
        <div className="flex flex-col sm:flex-row gap-2.5 sm:items-center">
          <div className="w-full sm:w-64">
            <SearchInput
              placeholder="Cari nama atau email..."
              value={search}
              onChange={(e) => onSearchChange(e.target.value)}
              onClear={() => onSearchChange('')}
              isLoading={loading}
              className="w-full"
            />
          </div>

          <select
            value={roleFilter}
            onChange={(e) => onRoleFilterChange(e.target.value)}
            aria-label="Filter peran"
            className="h-9 px-3 rounded-xl border border-border bg-white text-xs font-medium text-text-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
          >
            <option value="">Semua Peran</option>
            <option value="user">User</option>
            <option value="admin">Admin</option>
          </select>

          <select
            value={statusFilter}
            onChange={(e) => onStatusFilterChange(e.target.value)}
            aria-label="Filter status akun"
            className="h-9 px-3 rounded-xl border border-border bg-white text-xs font-medium text-text-primary focus:outline-none focus:ring-2 focus:ring-primary/20"
          >
            <option value="">Semua Status</option>
            <option value="active">Aktif</option>
            <option value="inactive">Tidak Aktif</option>
            <option value="suspended">Ditangguhkan</option>
          </select>
        </div>
      </div>

      {/* Explicit Error State */}
      {error && (
        <div className="p-4 rounded-xl bg-rose-50 border border-rose-200 text-xs text-rose-800 flex items-center justify-between gap-3">
          <span>{error}</span>
          <button
            type="button"
            onClick={onRetry}
            className="px-3 py-1 rounded-lg bg-rose-600 text-white font-semibold hover:bg-rose-700 cursor-pointer shrink-0"
          >
            Coba Lagi
          </button>
        </div>
      )}

      {/* Table Container */}
      <div className="overflow-x-auto -mx-6 px-6">
        <table className="w-full text-left border-collapse min-w-[640px]">
          <thead>
            <tr className="border-b border-border text-[11px] font-bold text-text-secondary uppercase tracking-wider">
              <th className="py-3 px-3">Pengguna</th>
              <th className="py-3 px-3">ID Akun</th>
              <th className="py-3 px-3">Peran</th>
              <th className="py-3 px-3">Status</th>
              <th className="py-3 px-3 text-right">Terdaftar</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border-subtle text-xs">
            {loading && users.length === 0 ? (
              Array.from({ length: 4 }).map((_, idx) => (
                <tr key={idx}>
                  <td colSpan={5} className="py-4 px-3">
                    <div className="h-5 bg-surface-muted rounded animate-pulse w-full" />
                  </td>
                </tr>
              ))
            ) : users.length === 0 ? (
              <tr>
                <td colSpan={5} className="py-10 px-3 text-center text-text-secondary">
                  {search || statusFilter || roleFilter
                    ? 'Tidak ada akun pengguna yang sesuai dengan filter pencarian.'
                    : 'Belum ada akun pengguna terdaftar di database.'}
                </td>
              </tr>
            ) : (
              users.map((u) => (
                <tr
                  key={u.id}
                  className="hover:bg-surface-subtle transition-colors group"
                >
                  <td className="py-3.5 px-3">
                    <div className="flex items-center gap-3">
                      <Avatar initials={getInitials(u.name)} size="sm" />
                      <div>
                        <p className="font-semibold text-text-primary group-hover:text-primary transition-colors">
                          {u.name}
                        </p>
                        <p className="text-[11px] text-text-secondary">
                          {u.email}
                        </p>
                      </div>
                    </div>
                  </td>

                  <td className="py-3.5 px-3 font-mono text-[11px] text-text-muted">
                    {u.id.slice(0, 8)}...
                  </td>

                  <td className="py-3.5 px-3 font-medium text-text-primary uppercase text-[11px]">
                    {u.role}
                  </td>

                  <td className="py-3.5 px-3">
                    <Badge variant={getStatusBadgeVariant(u.status)}>
                      {getStatusLabel(u.status)}
                    </Badge>
                  </td>

                  <td className="py-3.5 px-3 text-right text-text-secondary">
                    {formatDate(u.created_at)}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      {/* Real Database Pagination */}
      <div className="pt-3 border-t border-border-subtle flex flex-col sm:flex-row sm:items-center justify-between gap-2 text-xs text-text-secondary">
        <span>
          Menampilkan <strong className="text-text-primary">{currentStart}</strong>–
          <strong className="text-text-primary">{currentEnd}</strong> dari{' '}
          <strong className="text-text-primary">{total}</strong> akun
        </span>
        <div className="flex items-center gap-2">
          <button
            type="button"
            disabled={!hasPrev || loading}
            onClick={() => onPageChange(Math.max(0, offset - limit))}
            className="px-3 py-1.5 rounded-lg border border-border bg-white font-semibold text-text-primary hover:bg-surface-muted disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer"
          >
            Sebelumnya
          </button>
          <button
            type="button"
            disabled={!hasNext || loading}
            onClick={() => onPageChange(offset + limit)}
            className="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg border border-border bg-white font-semibold text-text-primary hover:bg-surface-muted disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer"
          >
            <span>Berikutnya</span>
            <ChevronRightIcon className="w-3.5 h-3.5" />
          </button>
        </div>
      </div>
    </div>
  );
};
