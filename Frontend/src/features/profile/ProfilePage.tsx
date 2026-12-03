import { useState, useEffect, useCallback } from 'react';
import { toast } from 'sonner';
import { DashboardTemplate } from '../../components/templates';
import { Button } from '../../components/atoms';
import { ShieldIcon } from '../../components/atoms/Icons';
import { authService } from '../../services/authService';
import type { UserProfile, UserResponse } from '../../types';
import { useAuth } from '../../hooks';
import { formatDate } from '../../utils/i18n';

function translateAccountStatus(status: string): string {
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
}

export default function ProfilePage() {
  const { user, refreshUser } = useAuth();
  const [profile, setProfile] = useState<UserResponse | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  // Edit Name state
  const [isEditing, setIsEditing] = useState<boolean>(false);
  const [nameInput, setNameInput] = useState<string>('');
  const [saving, setSaving] = useState<boolean>(false);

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

  const loadProfile = useCallback(async () => {
    setLoading(true);
    setErrorMessage(null);
    try {
      const data = await authService.getProfile();
      setProfile(data);
      setNameInput(data.name);
    } catch (err: unknown) {
      const msg =
        err instanceof Error ? err.message : 'Terjadi kendala saat memuat profil Anda.';
      setErrorMessage(msg);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    const timer = setTimeout(() => {
      void loadProfile();
    }, 0);
    return () => clearTimeout(timer);
  }, [loadProfile]);

  const handleSaveName = async (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = nameInput.trim();
    if (!trimmed) {
      toast.error('Nama lengkap tidak boleh kosong.');
      return;
    }

    setSaving(true);
    try {
      const updated = await authService.updateProfile(trimmed);
      setProfile((prev) => (prev ? { ...prev, ...updated } : updated));
      setIsEditing(false);
      toast.success('Perubahan profil berhasil disimpan.');
      await refreshUser();
    } catch (err: unknown) {
      const msg =
        err instanceof Error ? err.message : 'Gagal menyimpan perubahan profil.';
      toast.error(msg);
    } finally {
      setSaving(false);
    }
  };

  const handleCancelEdit = () => {
    setIsEditing(false);
    if (profile) {
      setNameInput(profile.name);
    }
  };

  const roleLabel = profile?.role === 'admin' ? 'Administrator' : 'Mahasiswa';

  return (
    <DashboardTemplate role={displayUser.role as 'user' | 'admin'} currentUser={displayUser}>
      <div className="space-y-6 pb-12 animate-fadeIn max-w-4xl mx-auto">
        {/* Header Section */}
        <div className="border-b border-border pb-5">
          <h1 className="text-2xl font-bold text-primary-900 tracking-tight">
            Profil Saya
          </h1>
          <p className="text-sm text-text-secondary mt-1">
            Kelola data diri dan lihat informasi akun Mindora Anda.
          </p>
        </div>

        {/* Loading State */}
        {loading && (
          <div className="p-12 rounded-2xl bg-white border border-border text-center space-y-3">
            <div className="inline-block w-7 h-7 border-2 border-primary border-t-transparent rounded-full animate-spin" />
            <p className="text-xs font-medium text-text-secondary">Memuat data profil...</p>
          </div>
        )}

        {/* Error State */}
        {!loading && errorMessage && (
          <div className="p-5 rounded-2xl bg-rose-50 border border-rose-200 text-xs text-rose-800 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <div>
              <p className="font-semibold text-rose-900">Terjadi kendala</p>
              <p className="mt-0.5">{errorMessage}</p>
            </div>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={loadProfile}
              className="text-xs font-semibold border-rose-300 text-rose-800 hover:bg-rose-100 self-start sm:self-center"
            >
              Coba Lagi
            </Button>
          </div>
        )}

        {/* Empty / Unavailable State */}
        {!loading && !errorMessage && !profile && (
          <div className="p-8 rounded-2xl bg-white border border-border text-center text-xs text-text-secondary">
            Data profil belum tersedia saat ini.
          </div>
        )}

        {/* Profile Content */}
        {!loading && !errorMessage && profile && (
          <div className="space-y-6">
            {/* Avatar & Identity Header Card */}
            <div className="p-6 rounded-2xl bg-white border border-border shadow-soft-xs space-y-6">
              <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-border pb-6">
                <div className="flex items-center gap-4">
                  <div className="w-16 h-16 rounded-2xl bg-gradient-to-br from-[#123C32] to-[#138F78] text-white flex items-center justify-center text-xl font-bold shadow-soft-sm shrink-0">
                    {displayUser.avatarText}
                  </div>
                  <div className="space-y-1 min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <h2 className="text-lg font-bold text-primary-900 truncate">
                        {profile.name}
                      </h2>
                      <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-nature-mint text-primary-900">
                        {roleLabel}
                      </span>
                      <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-emerald-50 text-emerald-700 border border-emerald-200">
                        {translateAccountStatus(profile.status)}
                      </span>
                    </div>
                    <p className="text-xs text-text-secondary truncate">{profile.email}</p>
                  </div>
                </div>

                {!isEditing && (
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={() => setIsEditing(true)}
                    className="text-xs font-semibold self-start sm:self-center shrink-0"
                  >
                    Edit Profil
                  </Button>
                )}
              </div>

              {/* Informasi Pribadi */}
              <div className="space-y-3">
                <h3 className="text-xs font-bold text-text-secondary uppercase tracking-wider">
                  Informasi Pribadi
                </h3>

                {isEditing ? (
                  <form onSubmit={handleSaveName} className="space-y-4 max-w-md">
                    <div>
                      <label
                        htmlFor="profile-name-input"
                        className="block text-xs font-semibold text-text-primary mb-1.5"
                      >
                        Nama Lengkap
                      </label>
                      <input
                        id="profile-name-input"
                        type="text"
                        value={nameInput}
                        onChange={(e) => setNameInput(e.target.value)}
                        className="w-full px-3.5 py-2.5 text-sm rounded-xl border border-border bg-white text-text-primary focus:outline-none focus:ring-2 focus:ring-primary/20 focus:border-primary"
                        placeholder="Masukkan nama lengkap Anda"
                        disabled={saving}
                        autoFocus
                      />
                    </div>
                    <div className="flex items-center gap-2.5">
                      <Button
                        type="submit"
                        variant="primary"
                        size="sm"
                        disabled={saving || nameInput.trim() === '' || nameInput.trim() === profile.name}
                        className="text-xs font-semibold"
                      >
                        {saving ? 'Menyimpan...' : 'Simpan Perubahan'}
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={handleCancelEdit}
                        disabled={saving}
                        className="text-xs font-semibold"
                      >
                        Batal
                      </Button>
                    </div>
                  </form>
                ) : (
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                    <div className="p-4 rounded-xl bg-surface-subtle border border-border-subtle">
                      <span className="text-xs font-medium text-text-secondary block">
                        Nama Lengkap
                      </span>
                      <span className="text-sm font-semibold text-text-primary mt-1 block">
                        {profile.name}
                      </span>
                    </div>

                    <div className="p-4 rounded-xl bg-surface-subtle border border-border-subtle">
                      <span className="text-xs font-medium text-text-secondary block">
                        Email
                      </span>
                      <span className="text-sm font-semibold text-text-primary mt-1 block break-all">
                        {profile.email}
                      </span>
                    </div>
                  </div>
                )}
              </div>

              {/* Informasi Akun */}
              <div className="space-y-3 pt-2 border-t border-border-subtle">
                <h3 className="text-xs font-bold text-text-secondary uppercase tracking-wider">
                  Informasi Akun
                </h3>

                <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                  <div className="p-4 rounded-xl bg-surface-subtle border border-border-subtle">
                    <span className="text-xs font-medium text-text-secondary block">
                      Jenis Akun
                    </span>
                    <span className="text-sm font-semibold text-text-primary mt-1 block">
                      {roleLabel}
                    </span>
                  </div>

                  <div className="p-4 rounded-xl bg-surface-subtle border border-border-subtle">
                    <span className="text-xs font-medium text-text-secondary block">
                      Status Akun
                    </span>
                    <span className="text-sm font-semibold text-text-primary mt-1 block">
                      {translateAccountStatus(profile.status)}
                    </span>
                  </div>

                  <div className="p-4 rounded-xl bg-surface-subtle border border-border-subtle">
                    <span className="text-xs font-medium text-text-secondary block">
                      Bergabung Sejak
                    </span>
                    <span className="text-sm font-semibold text-text-primary mt-1 block">
                      {profile.created_at ? formatDate(profile.created_at) : 'Belum tersedia'}
                    </span>
                  </div>
                </div>
              </div>
            </div>

            {/* Calm Privacy Notice */}
            <div className="p-4 rounded-2xl bg-surface-subtle border border-border-subtle text-xs text-text-secondary flex items-start gap-3">
              <ShieldIcon className="w-4 h-4 text-primary mt-0.5 shrink-0" />
              <p className="leading-relaxed">
                <strong className="text-text-primary font-semibold">Privasi Data Anda Terjaga:</strong>{' '}
                Catatan belajar, daftar tugas, sesi fokus, dan hasil analisis pribadi hanya dapat dilihat oleh Anda sendiri.
              </p>
            </div>
          </div>
        )}
      </div>
    </DashboardTemplate>
  );
}
