import { apiFetch } from './api';
import type { ApiResponse } from '../types';

export interface AdminOverviewData {
  total_users: number;
  active_users: number;
  active_sessions: number;
  system_status: string;
  database_status: string;
  timestamp: string;
}

export interface AdminUserSummary {
  id: string;
  name: string;
  email: string;
  role: 'user' | 'admin' | string;
  status: string;
  created_at: string;
}

export interface AdminUsersListData {
  total: number;
  limit: number;
  offset: number;
  users: AdminUserSummary[];
}

export interface DbHealthData {
  database: string;
  status: string;
}

async function parseAdminError(res: Response, fallback: string): Promise<string> {
  const err = await res.json().catch(() => ({} as { message?: string }));
  if (res.status === 401) {
    return 'Sesi admin tidak valid atau telah berakhir. Silakan login kembali.';
  }
  if (res.status === 403) {
    return err.message || 'Akses ditolak. Akun Anda tidak memiliki izin administrator.';
  }
  if (res.status === 503) {
    return err.message || 'Layanan sistem atau database sedang tidak tersedia.';
  }
  return err.message || fallback;
}

export const adminService = {
  async getOverview(): Promise<AdminOverviewData> {
    const res = await apiFetch('/admin/overview', { method: 'GET' });
    if (!res.ok) {
      throw new Error(await parseAdminError(res, 'Gagal memuat ringkasan sistem admin.'));
    }
    const json: ApiResponse<AdminOverviewData> = await res.json();
    if (!json.data) {
      throw new Error('Respons ringkasan sistem tidak valid.');
    }
    return json.data;
  },

  async getDbHealth(): Promise<DbHealthData> {
    const res = await apiFetch('/health/db', { method: 'GET' });
    if (!res.ok) {
      throw new Error(await parseAdminError(res, 'Koneksi database PostgreSQL tidak terjangkau.'));
    }
    const json: ApiResponse<DbHealthData> = await res.json();
    if (!json.data) {
      throw new Error('Respons status database tidak valid.');
    }
    return json.data;
  },

  async listUsers(params?: {
    limit?: number;
    offset?: number;
    search?: string;
    status?: string;
    role?: string;
  }): Promise<AdminUsersListData> {
    const query = new URLSearchParams();
    if (params?.limit !== undefined) query.set('limit', String(params.limit));
    if (params?.offset !== undefined) query.set('offset', String(params.offset));
    if (params?.search?.trim()) query.set('search', params.search.trim());
    if (params?.status) query.set('status', params.status);
    if (params?.role) query.set('role', params.role);

    const qs = query.toString();
    const res = await apiFetch(`/admin/users${qs ? `?${qs}` : ''}`, { method: 'GET' });
    if (!res.ok) {
      throw new Error(await parseAdminError(res, 'Gagal memuat daftar akun pengguna.'));
    }
    const json: ApiResponse<AdminUsersListData> = await res.json();
    if (!json.data) {
      throw new Error('Respons daftar pengguna tidak valid.');
    }
    return json.data;
  },
};
