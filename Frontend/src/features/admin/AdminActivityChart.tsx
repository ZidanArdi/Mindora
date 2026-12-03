import { ShieldIcon, ClockIcon, CheckIcon } from '../../components/atoms';
import { cn } from '../../utils';
import type { AdminOverviewData, DbHealthData } from '../../services/adminService';

export interface AdminActivityChartProps {
  overview: AdminOverviewData | null;
  dbHealth: DbHealthData | null;
  loading: boolean;
  error: string | null;
  className?: string;
}

export const AdminActivityChart = ({
  overview,
  dbHealth,
  loading,
  error,
  className,
}: AdminActivityChartProps) => {
  const services = [
    {
      name: 'Mindora API Server',
      source: 'GET /api/v1/admin/overview',
      statusText: loading
        ? 'Memeriksa...'
        : error
        ? 'Gagal dihubungi'
        : overview?.system_status === 'operational'
        ? 'Aktif (Operational)'
        : overview?.system_status || 'Belum tersedia',
      ok: !loading && !error && overview?.system_status === 'operational',
    },
    {
      name: 'Database PostgreSQL',
      source: 'GET /api/v1/health/db',
      statusText: loading
        ? 'Memeriksa...'
        : dbHealth?.status === 'up' && overview?.database_status === 'healthy'
        ? 'Terhubung (PostgreSQL UP)'
        : error
        ? 'Tidak dapat diverifikasi'
        : 'Terdegradasi / Unreachable',
      ok: !loading && dbHealth?.status === 'up' && overview?.database_status === 'healthy',
    },
    {
      name: 'Telemetri CPU / Memori / Latensi Host',
      source: 'Metrik infrastruktur server',
      statusText: 'Belum tersedia',
      ok: null,
    },
  ];

  return (
    <div className={cn('grid grid-cols-1 lg:grid-cols-12 gap-6', className)}>
      {/* Left: Real System & Database Health Monitoring */}
      <div className="lg:col-span-7 bg-white rounded-2xl border border-border p-6 shadow-soft-sm space-y-4">
        <div className="border-b border-border-subtle pb-3">
          <h4 className="text-base font-bold text-text-primary tracking-tight">
            Pemantauan Layanan & Database
          </h4>
          <p className="text-xs text-text-secondary font-medium">
            Status komponen infrastruktur yang terverifikasi langsung dari backend
          </p>
        </div>

        <div className="space-y-3">
          {services.map((svc) => (
            <div
              key={svc.name}
              className="p-3.5 rounded-xl bg-surface-subtle border border-border-subtle flex flex-col sm:flex-row sm:items-center justify-between gap-2"
            >
              <div>
                <p className="text-xs font-bold text-text-primary">{svc.name}</p>
                <p className="text-[11px] text-text-muted font-mono">{svc.source}</p>
              </div>
              <span
                className={cn(
                  'inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-semibold self-start sm:self-center',
                  svc.ok === true
                    ? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
                    : svc.ok === false
                    ? 'bg-rose-50 text-rose-700 border border-rose-200'
                    : 'bg-slate-100 text-slate-600 border border-slate-200'
                )}
              >
                {svc.ok === true && <CheckIcon className="w-3.5 h-3.5" />}
                {svc.ok === null && <ClockIcon className="w-3.5 h-3.5" />}
                <span>{svc.statusText}</span>
              </span>
            </div>
          ))}
        </div>
      </div>

      {/* Right: Honest Audit Log Status (Not Yet Implemented in Backend) */}
      <div className="lg:col-span-5 bg-white rounded-2xl border border-border p-6 shadow-soft-sm flex flex-col justify-between space-y-4">
        <div className="border-b border-border-subtle pb-3">
          <h4 className="text-base font-bold text-text-primary tracking-tight">
            Log Audit Keamanan
          </h4>
          <p className="text-xs text-text-secondary font-medium">
            Riwayat peristiwa autentikasi dan administrasi sistem
          </p>
        </div>

        <div className="flex-1 flex flex-col items-center justify-center text-center p-6 rounded-xl bg-surface-muted/60 border border-dashed border-border space-y-2">
          <div className="w-10 h-10 rounded-xl bg-white border border-border flex items-center justify-center text-text-secondary shadow-soft-xs">
            <ShieldIcon className="w-5 h-5" />
          </div>
          <p className="text-xs font-bold text-text-primary">Belum tersedia</p>
          <p className="text-[11px] text-text-secondary leading-relaxed max-w-xs">
            Penyimpanan tabel <code className="font-mono bg-white px-1 rounded border border-border">audit_logs</code> dan endpoint pembacaannya belum diimplementasikan di backend. Tidak ada log tiruan yang ditampilkan.
          </p>
        </div>
      </div>
    </div>
  );
};
