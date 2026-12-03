import { UsersIcon, ShieldIcon, ClockIcon, CheckIcon } from '../../components/atoms';
import { cn, getGreeting } from '../../utils';
import type { AdminOverviewData, DbHealthData } from '../../services/adminService';

export interface AdminOverviewRowProps {
  userName?: string;
  overview: AdminOverviewData | null;
  dbHealth: DbHealthData | null;
  loading: boolean;
  error: string | null;
  onRefresh: () => void;
  className?: string;
}

export const AdminOverviewRow = ({
  userName = 'Admin',
  overview,
  dbHealth,
  loading,
  error,
  onRefresh,
  className,
}: AdminOverviewRowProps) => {
  const isDbHealthy =
    overview?.database_status === 'healthy' && dbHealth?.status === 'up';
  const dbStatusLabel = loading
    ? 'Memeriksa...'
    : overview
    ? isDbHealthy
      ? 'Terhubung'
      : 'Terdegradasi'
    : 'Belum tersedia';

  const lastChecked = overview?.timestamp
    ? new Date(overview.timestamp).toLocaleTimeString('id-ID', {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
      })
    : null;

  const cards = [
    {
      id: 'total_users',
      title: 'Total Pengguna',
      value: loading ? '...' : overview ? String(overview.total_users) : '—',
      subtitle: 'Akun terdaftar aktif/non-terhapus',
      icon: <UsersIcon className="w-5 h-5 text-primary" />,
      bg: 'bg-nature-mint',
    },
    {
      id: 'active_users',
      title: 'Pengguna Aktif',
      value: loading ? '...' : overview ? String(overview.active_users) : '—',
      subtitle: 'Akun dengan status aktif',
      icon: <CheckIcon className="w-5 h-5 text-emerald-700" />,
      bg: 'bg-emerald-50',
    },
    {
      id: 'active_sessions',
      title: 'Sesi Aktif',
      value: loading ? '...' : overview ? String(overview.active_sessions) : '—',
      subtitle: 'Sesi refresh token valid & belum kedaluwarsa',
      icon: <ClockIcon className="w-5 h-5 text-blue-700" />,
      bg: 'bg-blue-50',
    },
    {
      id: 'system_health',
      title: 'Konektivitas Sistem & DB',
      value: dbStatusLabel,
      subtitle: lastChecked
        ? `Pemeriksaan terakhir: ${lastChecked}`
        : 'Status koneksi PostgreSQL',
      icon: (
        <ShieldIcon
          className={cn(
            'w-5 h-5',
            overview ? (isDbHealthy ? 'text-emerald-700' : 'text-rose-600') : 'text-text-secondary'
          )}
        />
      ),
      bg: overview ? (isDbHealthy ? 'bg-emerald-50' : 'bg-rose-50') : 'bg-surface-muted',
    },
  ];

  return (
    <div className={cn('space-y-6', className)}>
      {/* Header section */}
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div className="space-y-1">
          <span className="text-[11px] font-bold text-primary tracking-wider uppercase block">
            Ringkasan Administrator
          </span>
          <h2 className="text-2xl sm:text-3xl font-bold tracking-tight text-text-primary">
            {getGreeting(userName)}
          </h2>
          <p className="text-sm text-text-secondary font-medium">
            Pemantauan akun dan kesehatan layanan Mindora secara langsung dari database.
          </p>
        </div>

        <button
          type="button"
          onClick={onRefresh}
          disabled={loading}
          className="inline-flex items-center gap-2 px-4 py-2 rounded-xl border border-border bg-white text-xs font-semibold text-text-primary shadow-soft-sm cursor-pointer hover:bg-surface-muted self-start sm:self-auto transition-colors disabled:opacity-50"
        >
          <ClockIcon className={cn('w-4 h-4 text-primary', loading && 'animate-spin')} />
          <span>{loading ? 'Memuat...' : 'Muat Ulang Data'}</span>
        </button>
      </div>

      {/* Explicit Error State */}
      {error && (
        <div className="p-4 rounded-2xl bg-rose-50 border border-rose-200 text-xs text-rose-800 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
          <div>
            <strong className="font-bold block">Gagal memuat ringkasan sistem</strong>
            <span>{error}</span>
          </div>
          <button
            type="button"
            onClick={onRefresh}
            className="px-3 py-1.5 rounded-lg bg-rose-600 text-white font-semibold hover:bg-rose-700 transition-colors cursor-pointer self-start sm:self-center"
          >
            Coba Lagi
          </button>
        </div>
      )}

      {/* Real KPI Cards Grid */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4 sm:gap-5">
        {cards.map((card) => (
          <div
            key={card.id}
            className="bg-white rounded-2xl border border-border p-5 shadow-soft-sm flex flex-col justify-between space-y-3"
          >
            <div className="flex items-center justify-between">
              <span className="text-xs font-semibold text-text-secondary">{card.title}</span>
              <div className={cn('w-9 h-9 rounded-xl flex items-center justify-center', card.bg)}>
                {card.icon}
              </div>
            </div>
            <div>
              <p className="text-2xl font-bold text-text-primary tracking-tight">{card.value}</p>
              <p className="text-[11px] text-text-muted mt-1">{card.subtitle}</p>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};
