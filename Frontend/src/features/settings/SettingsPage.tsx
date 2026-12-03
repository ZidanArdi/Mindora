import { Link, useNavigate } from 'react-router-dom';
import { toast } from 'sonner';
import { DashboardTemplate } from '../../components/templates';
import { Button } from '../../components/atoms';
import {
  ShieldIcon,
  ClockIcon,
  ExportIcon,
  LogoutIcon,
} from '../../components/atoms/Icons';
import type { UserProfile } from '../../types';
import { useAuth } from '../../hooks';

export default function SettingsPage() {
  const { user, logout } = useAuth();
  const navigate = useNavigate();

  const displayUser: UserProfile = user
    ? {
        id: user.id,
        name: user.name,
        email: user.email,
        role: user.role,
        avatarText:
          user.name
            .split(' ')
            .filter(Boolean)
            .map((n) => n[0])
            .join('')
            .slice(0, 2)
            .toUpperCase() || 'MH',
        workspaceName: user.role === 'admin' ? 'Konsol Admin' : 'Ruang Kerja Belajar',
      }
    : {
        id: '',
        name: 'Pengguna',
        email: '',
        role: 'user',
        avatarText: 'PG',
        workspaceName: 'Ruang Kerja Belajar',
      };

  const detectedTimezone =
    typeof Intl !== 'undefined'
      ? Intl.DateTimeFormat().resolvedOptions().timeZone
      : 'UTC';

  const handleLogout = async () => {
    try {
      await logout();
      toast.success('Anda telah keluar dari akun.');
    } finally {
      navigate('/login');
    }
  };

  return (
    <DashboardTemplate role={displayUser.role as 'user' | 'admin'} currentUser={displayUser}>
      <div className="space-y-6 pb-12 animate-fadeIn max-w-4xl mx-auto">
        {/* Header Section */}
        <div className="border-b border-border pb-5">
          <h1 className="text-2xl font-bold text-primary-900 tracking-tight">
            Pengaturan
          </h1>
          <p className="text-sm text-text-secondary mt-1">
            Lihat preferensi waktu, ekspor laporan, dan kelola sesi akun Anda.
          </p>
        </div>

        {/* Section 1: Preferensi Waktu */}
        <div className="p-6 rounded-2xl bg-white border border-border shadow-soft-xs space-y-4">
          <div className="flex items-start gap-3">
            <div className="w-9 h-9 rounded-xl bg-nature-mint text-primary flex items-center justify-center shrink-0">
              <ClockIcon className="w-4 h-4" />
            </div>
            <div>
              <h2 className="text-base font-bold text-primary-900">Zona Waktu</h2>
              <p className="text-xs text-text-secondary mt-0.5">
                Menentukan pergantian hari untuk catatan belajar, fokus, dan ringkasan harian Anda.
              </p>
            </div>
          </div>

          <div className="p-4 rounded-xl bg-surface-subtle border border-border-subtle flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <div>
              <span className="text-xs font-medium text-text-secondary block">
                Zona Waktu Saat Ini
              </span>
              <span className="text-sm font-semibold text-text-primary mt-0.5 block">
                {detectedTimezone || 'UTC'}
              </span>
              <p className="text-[11px] text-text-muted mt-1">
                Mengikuti pengaturan waktu perangkat Anda secara otomatis.
              </p>
            </div>
            <span className="inline-flex items-center px-2.5 py-1 rounded-full text-[11px] font-semibold bg-emerald-50 text-emerald-700 border border-emerald-200 self-start sm:self-center">
              Otomatis
            </span>
          </div>
        </div>

        {/* Section 2: Ekspor Data (khusus akun Mahasiswa) */}
        {displayUser.role === 'user' && (
          <div className="p-6 rounded-2xl bg-white border border-border shadow-soft-xs space-y-4">
            <div className="flex items-start gap-3">
              <div className="w-9 h-9 rounded-xl bg-nature-mint text-primary flex items-center justify-center shrink-0">
                <ExportIcon className="w-4 h-4" />
              </div>
              <div>
                <h2 className="text-base font-bold text-primary-900">Ekspor Data Produktivitas</h2>
                <p className="text-xs text-text-secondary mt-0.5">
                  Unduh ringkasan sesi belajar, fokus, dan tugas Anda dalam format CSV atau PDF.
                </p>
              </div>
            </div>

            <div className="p-4 rounded-xl bg-surface-subtle border border-border-subtle flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <div>
                <span className="text-xs font-semibold text-text-primary block">
                  Pusat Laporan
                </span>
                <p className="text-xs text-text-secondary mt-0.5">
                  Buat dan unduh laporan aktivitas belajar Anda kapan saja.
                </p>
              </div>
              <Link to="/reports" className="shrink-0 self-start sm:self-center">
                <Button variant="outline" size="sm" className="text-xs font-semibold gap-2">
                  <ExportIcon className="w-3.5 h-3.5" />
                  <span>Buka Laporan</span>
                </Button>
              </Link>
            </div>
          </div>
        )}

        {/* Section 3: Keamanan Akun */}
        <div className="p-6 rounded-2xl bg-white border border-border shadow-soft-xs space-y-4">
          <div className="flex items-start gap-3">
            <div className="w-9 h-9 rounded-xl bg-nature-mint text-primary flex items-center justify-center shrink-0">
              <ShieldIcon className="w-4 h-4" />
            </div>
            <div>
              <h2 className="text-base font-bold text-primary-900">Keamanan Akun</h2>
              <p className="text-xs text-text-secondary mt-0.5">
                Kelola status sesi masuk Anda saat ini di perangkat ini.
              </p>
            </div>
          </div>

          <div className="p-4 rounded-xl bg-surface-subtle border border-border-subtle flex flex-col sm:flex-row sm:items-center justify-between gap-4">
            <div className="space-y-1">
              <div className="flex items-center gap-2">
                <span className="w-2 h-2 rounded-full bg-emerald-500" />
                <span className="text-xs font-semibold text-text-primary">
                  Sedang masuk
                </span>
              </div>
              <p className="text-xs text-text-secondary">
                {displayUser.email || 'Akun terautentikasi'}
              </p>
            </div>

            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={handleLogout}
              className="text-xs font-semibold text-rose-600 border-rose-200 hover:bg-rose-50 gap-2 self-start sm:self-center"
            >
              <LogoutIcon className="w-4 h-4 text-rose-500" />
              <span>Keluar dari Akun</span>
            </Button>
          </div>
        </div>
      </div>
    </DashboardTemplate>
  );
}
