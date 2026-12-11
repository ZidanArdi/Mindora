import { useState, useEffect, useCallback } from 'react';
import { Link } from 'react-router-dom';
import { toast } from 'sonner';
import { DashboardTemplate } from '../../components/templates';
import {
  SparklesIcon,
  CheckIcon,
  CloseIcon,
  ChevronDownIcon,
  ArrowRightIcon,
  ClockIcon,
  CalendarIcon,
  Button,
} from '../../components/atoms';
import { MarkdownContent } from '../../components/molecules';
import { AnalysisHistorySection } from './AnalysisHistorySection';
import { productivityService } from '../../services/productivityService';
import type {
  ProductivityPrediction,
  RecommendationItem,
  RecommendationPriority,
  RecommendationSummary,
  CalendarEventType,
  UserProfile,
} from '../../types';
import { useAuth } from '../../hooks';
import {
  formatDateTime,
  formatTargetDate,
  translatePriority,
  translateCategory,
  translateStatus,
  getScoreCategoryPresentation,
  getJakartaDateString,
  JAKARTA_TIMEZONE,
} from '../../utils/i18n';

const SUPPORTED_CATEGORIES = [
  { id: 'all', label: 'Semua' },
  { id: 'Skor Produktivitas', label: 'Skor Produktivitas' },
  { id: 'Tugas & Tenggat', label: 'Tugas & Tenggat' },
  { id: 'Konsistensi Belajar', label: 'Konsistensi Belajar' },
  { id: 'Tidur & Istirahat', label: 'Tidur & Istirahat' },
  { id: 'Jeda & Pemulihan', label: 'Jeda & Pemulihan' },
  { id: 'Gaya Hidup', label: 'Gaya Hidup' },
];

const HIDDEN_EVIDENCE_KEYS = new Set([
  'top_task_id',
  'data_provenance',
  'action_route',
  'prediction_state',
  'rule_id',
  'evaluation_key',
  'user_id',
]);

const EVIDENCE_LABEL_MAP: Record<string, string> = {
  jumlah_tugas_terlewat: 'Tugas Terlewat',
  overdue_high_priority_count: 'Tugas Mendesak Terlewat',
  tugas_paling_mendesak: 'Tugas Paling Mendesak',
  top_task_title: 'Tugas Paling Mendesak',
  kategori_tugas: 'Kategori Tugas',
  top_task_category: 'Kategori Tugas',
  tenggat_waktu: 'Tenggat Waktu',
  deadline_utc: 'Tenggat Waktu',
  rata_rata_tidur_jam: 'Rata-rata Tidur',
  average_recorded_sleep_hours: 'Rata-rata Tidur (jam)',
  jumlah_hari_tercatat: 'Hari Tercatat',
  recorded_sleep_days: 'Hari Tidur Tercatat',
  periode_evaluasi_hari: 'Rentang Evaluasi (hari)',
  evaluation_window_days: 'Rentang Evaluasi (hari)',
  target_referensi_sehat: 'Target Sehat',
  wellness_reference_target: 'Target Sehat',
  data_belum_tercatat: 'Data Belum Tercatat',
  unrecorded_features: 'Data Belum Tercatat',
  tanggal_evaluasi: 'Tanggal Evaluasi',
  durasi_fokus_hari_ini_menit: 'Fokus Hari Ini (menit)',
  today_completed_focus_minutes: 'Fokus Hari Ini (menit)',
  durasi_istirahat_hari_ini_menit: 'Istirahat Hari Ini (menit)',
  today_completed_break_minutes: 'Istirahat Hari Ini (menit)',
  rasio_istirahat_persen: 'Rasio Istirahat (%)',
  derived_break_ratio_pct: 'Rasio Istirahat (%)',
  saran_minimal_jeda: 'Saran Jeda',
  product_heuristic_threshold: 'Patokan Saran',
  hari_belajar_aktif: 'Hari Belajar Aktif',
  observed_study_days: 'Hari Belajar Aktif',
  tugas_akademik_belum_selesai: 'Tugas Akademik Tertunda',
  pending_academic_tasks: 'Tugas Akademik Tertunda',
  jumlah_interval_fokus: 'Sesi Fokus Terkait',
  supplementary_focus_intervals_count: 'Sesi Fokus Terkait',
  target_konsistensi: 'Target Konsistensi',
  skor_produktivitas: 'Skor Produktivitas',
  kategori_skor: 'Kategori Skor',
  tanggal_prediksi: 'Tanggal Prediksi',
  faktor_penekan: 'Faktor Penekan Skor',
  rata_rata_layar_ponsel_jam: 'Rata-rata Layar Ponsel (jam)',
  ambang_batas_saran: 'Batas Saran',
  tingkat_stres_tercatat: 'Tingkat Stres Tercatat',
  tanggal_catatan: 'Tanggal Catatan',
};

const FEATURE_NAME_ID: Record<string, string> = {
  sleep_hours: 'Durasi Tidur',
  phone_usage_hours: 'Waktu Layar Ponsel',
  stress_level: 'Tingkat Stres',
  study_hours: 'Durasi Belajar',
};

function formatEvidenceValue(val: unknown): string {
  if (Array.isArray(val)) {
    return val
      .map((item) => FEATURE_NAME_ID[String(item)] || String(item))
      .join(', ');
  }
  if (typeof val === 'object' && val !== null) {
    return Object.values(val).map(String).join(', ');
  }
  return String(val);
}

export default function RecommendationsPage() {
  const { user } = useAuth();
  const [recommendations, setRecommendations] = useState<RecommendationItem[]>([]);
  const [history, setHistory] = useState<RecommendationItem[]>([]);
  const [summary, setSummary] = useState<RecommendationSummary | null>(null);
  const [latestPrediction, setLatestPrediction] = useState<ProductivityPrediction | null>(null);
  const [analysisHistory, setAnalysisHistory] = useState<ProductivityPrediction[]>([]);
  const [activeTab, setActiveTab] = useState<'pending' | 'analysis' | 'history'>('pending');
  const [loading, setLoading] = useState<boolean>(true);
  const [evaluating, setEvaluating] = useState<boolean>(true);
  const [runningAnalysis, setRunningAnalysis] = useState<boolean>(false);
  const [retryingPredictionId, setRetryingPredictionId] = useState<string | null>(null);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [actionSuccessMessage, setActionSuccessMessage] = useState<string | null>(null);
  const [lastScheduledDate, setLastScheduledDate] = useState<string | null>(null);
  const [selectedCategory, setSelectedCategory] = useState<string>('all');
  const [expandedEvidence, setExpandedEvidence] = useState<Record<string, boolean>>({});

  // Schedule to Calendar Modal State
  const [schedulingRec, setSchedulingRec] = useState<RecommendationItem | null>(null);
  const [scheduleTitle, setScheduleTitle] = useState('');
  const [scheduleDate, setScheduleDate] = useState(() => getJakartaDateString());
  const [scheduleStartTime, setScheduleStartTime] = useState('09:00');
  const [scheduleEndTime, setScheduleEndTime] = useState('10:00');
  const [scheduleType, setScheduleType] = useState<CalendarEventType>('recommendation');
  const [scheduleNotes, setScheduleNotes] = useState('');
  const [scheduleError, setScheduleError] = useState<string | null>(null);
  const [schedulingSubmitting, setSchedulingSubmitting] = useState(false);

  const displayUser: UserProfile = user
    ? {
        id: user.id,
        name: user.name,
        email: user.email,
        role: user.role,
        avatarText:
          user.name
            .split(' ')
            .map((n) => n[0])
            .join('')
            .slice(0, 2)
            .toUpperCase() || 'MH',
        workspaceName: 'Ruang Kerja Akademik',
      }
    : {
        id: 'usr_guest',
        name: 'Mahasiswa',
        email: 'student@mindora.app',
        role: 'user',
        avatarText: 'MH',
        workspaceName: 'Ruang Kerja Akademik',
      };

  const fetchRecommendations = useCallback(async (shouldEvaluate: boolean = false) => {
    try {
      if (shouldEvaluate) {
        setEvaluating(true);
      } else {
        setLoading(true);
      }
      setErrorMessage(null);

      const res = await productivityService.getRecommendations({ evaluate: shouldEvaluate });
      setRecommendations(res.items || []);
      setHistory(res.history || []);
      setSummary(res.summary || null);
      setLatestPrediction(res.latest_prediction || null);
      setAnalysisHistory(res.analysis_history || []);
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Gagal memuat rekomendasi';
      setErrorMessage(msg);
    } finally {
      setLoading(false);
      setEvaluating(false);
    }
  }, []);

  useEffect(() => {
    let isMounted = true;
    productivityService
      .getRecommendations({ evaluate: true })
      .then((res) => {
        if (isMounted) {
          setRecommendations(res.items || []);
          setHistory(res.history || []);
          setSummary(res.summary || null);
          setLatestPrediction(res.latest_prediction || null);
          setAnalysisHistory(res.analysis_history || []);
        }
      })
      .catch((err: unknown) => {
        if (isMounted) {
          const msg = err instanceof Error ? err.message : 'Gagal memuat rekomendasi';
          setErrorMessage(msg);
        }
      })
      .finally(() => {
        if (isMounted) {
          setLoading(false);
          setEvaluating(false);
        }
      });

    return () => {
      isMounted = false;
    };
  }, []);

  const handleStatusUpdate = async (id: string, status: 'dismissed' | 'completed') => {
    try {
      await productivityService.updateRecommendationStatus(id, status);
      await fetchRecommendations(false);
      setLastScheduledDate(null);
      setActionSuccessMessage(
        status === 'completed'
          ? 'Rekomendasi ditandai selesai dan tersimpan di riwayat Anda.'
          : 'Rekomendasi diabaikan selama 48 jam dan dicatat di riwayat.'
      );
      setTimeout(() => setActionSuccessMessage(null), 4000);
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Gagal memperbarui status rekomendasi';
      setErrorMessage(msg);
    }
  };

  const handleRunNewAnalysis = async () => {
    if (runningAnalysis) return;
    try {
      setRunningAnalysis(true);
      setErrorMessage(null);
      const created = await productivityService.createPrediction({
        date: getJakartaDateString(),
        timezone: JAKARTA_TIMEZONE,
      });
      await fetchRecommendations(false);
      setActiveTab('analysis');
      setLastScheduledDate(null);
      if (created.llm_status === 'completed') {
        setActionSuccessMessage('Analisis skor ML dan interpretasi AI berhasil disimpan ke riwayat.');
        toast.success('Analisis ML & AI berhasil disimpan.');
      } else {
        setActionSuccessMessage(
          'Prediksi skor ML berhasil disimpan. Interpretasi AI belum tersedia dan dapat dicoba ulang pada tab Riwayat Analisis.'
        );
        toast.warning('Prediksi ML tersimpan; interpretasi AI gagal dan bisa dicoba ulang.');
      }
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Gagal menjalankan analisis produktivitas';
      setErrorMessage(msg);
      toast.error(msg);
    } finally {
      setRunningAnalysis(false);
    }
  };

  const handleRetryLLM = async (predictionId: string) => {
    if (retryingPredictionId) return;
    try {
      setRetryingPredictionId(predictionId);
      setErrorMessage(null);
      await productivityService.retryPredictionLLM(predictionId);
      await fetchRecommendations(false);
      setLastScheduledDate(null);
      setActionSuccessMessage('Interpretasi dan rekomendasi AI berhasil diperbarui untuk analisis ini.');
      toast.success('Interpretasi AI berhasil dibuat.');
    } catch (err: unknown) {
      await fetchRecommendations(false);
      const msg = err instanceof Error ? err.message : 'Gagal mengulang interpretasi AI';
      toast.error(msg);
    } finally {
      setRetryingPredictionId(null);
    }
  };

  const openScheduleModal = (rec: RecommendationItem) => {
    setSchedulingRec(rec);
    setScheduleTitle(rec.title);
    setScheduleDate(getJakartaDateString());
    setScheduleStartTime('09:00');
    setScheduleEndTime('10:00');
    setScheduleType('recommendation');
    setScheduleNotes(rec.message);
    setScheduleError(null);
  };

  const handleScheduleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!schedulingRec || schedulingSubmitting) return;
    setScheduleError(null);

    if (!scheduleDate) {
      setScheduleError('Tanggal jadwal wajib diisi.');
      return;
    }
    if (!scheduleStartTime || !scheduleEndTime) {
      setScheduleError('Jam mulai dan jam selesai wajib diisi.');
      return;
    }
    if (scheduleEndTime <= scheduleStartTime) {
      setScheduleError('Jam selesai harus lebih akhir daripada jam mulai.');
      return;
    }

    try {
      setSchedulingSubmitting(true);
      await productivityService.scheduleRecommendation(schedulingRec.id, {
        title: scheduleTitle.trim() || schedulingRec.title,
        description: scheduleNotes.trim() || undefined,
        event_type: scheduleType,
        date: scheduleDate,
        start_time: scheduleStartTime,
        end_time: scheduleEndTime,
        timezone: JAKARTA_TIMEZONE,
      });

      const targetDate = scheduleDate;
      setSchedulingRec(null);
      await fetchRecommendations(false);
      setLastScheduledDate(targetDate);
      setActionSuccessMessage(
        `Rekomendasi berhasil dijadwalkan ke Kalender pada ${targetDate} (${scheduleStartTime} - ${scheduleEndTime} WIB).`
      );
      toast.success('Rekomendasi berhasil dijadwalkan ke Kalender.');
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Gagal menjadwalkan rekomendasi';
      setScheduleError(msg);
    } finally {
      setSchedulingSubmitting(false);
    }
  };

  const toggleEvidence = (id: string) => {
    setExpandedEvidence((prev) => ({
      ...prev,
      [id]: !prev[id],
    }));
  };

  const matchesCategory = (itemCategory: string) => {
    if (selectedCategory === 'all') return true;
    return translateCategory(itemCategory).toLowerCase() === selectedCategory.toLowerCase();
  };

  const filteredActive = recommendations.filter((r) => matchesCategory(r.category));
  const filteredHistory = history.filter((r) => matchesCategory(r.category));

  const getPriorityBadgeClass = (priority: RecommendationPriority) => {
    switch (priority) {
      case 'critical':
        return 'bg-rose-100 text-rose-800 border-rose-300';
      case 'high':
        return 'bg-amber-100 text-amber-900 border-amber-300';
      case 'medium':
        return 'bg-emerald-100 text-[#123C32] border-emerald-300';
      case 'low':
      default:
        return 'bg-slate-100 text-slate-700 border-slate-300';
    }
  };

  const getStatusBadgeClass = (status: string) => {
    switch (status) {
      case 'scheduled':
        return 'bg-blue-100 text-blue-800 border-blue-200';
      case 'completed':
        return 'bg-emerald-100 text-emerald-800 border-emerald-200';
      case 'dismissed':
        return 'bg-amber-100 text-amber-800 border-amber-200';
      case 'expired':
      case 'invalidated':
        return 'bg-slate-100 text-slate-600 border-slate-200';
      case 'pending':
      default:
        return 'bg-teal-100 text-teal-900 border-teal-200';
    }
  };

  const activeCount = summary ? summary.active_count : recommendations.length;
  const scheduledCount = summary
    ? summary.scheduled_count ?? history.filter((h) => h.status === 'scheduled').length
    : history.filter((h) => h.status === 'scheduled').length;
  const completedCount = summary
    ? summary.completed_count
    : history.filter((h) => h.status === 'completed').length;
  const dismissedCount = summary
    ? summary.dismissed_count
    : history.filter((h) => h.status === 'dismissed').length;
  const pastOtherCount = summary
    ? summary.expired_count + summary.invalidated_count
    : history.filter((h) => h.status === 'expired' || h.status === 'invalidated').length;

  const scoreInfo = latestPrediction
    ? getScoreCategoryPresentation(
        latestPrediction.predicted_score,
        latestPrediction.productivity_category || latestPrediction.interpretation?.category,
        latestPrediction.interpretation?.category_key,
        latestPrediction.interpretation?.range_label,
        latestPrediction.interpretation?.category_meaning
      )
    : null;

  return (
    <DashboardTemplate role="user" currentUser={displayUser}>
      <div className="space-y-6 max-w-6xl mx-auto pb-12">
        {/* Header */}
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4 bg-white p-6 sm:p-8 rounded-3xl border border-border shadow-soft-xs">
          <div className="space-y-1.5">
            <div className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-emerald-100 text-[#123C32] text-xs font-bold border border-emerald-200">
              <SparklesIcon className="w-3.5 h-3.5 text-[#138F78]" />
              <span>SARAN BELAJAR & GAYA HIDUP</span>
            </div>
            <h1 className="text-2xl sm:text-3xl font-black text-[#123C32] tracking-tight">
              Rekomendasi Produktivitas
            </h1>
            <p className="text-xs sm:text-sm text-[#526B60] max-w-2xl leading-relaxed">
              Saran tindakan yang disusun dari catatan belajar, fokus, tugas, gaya hidup, dan skor produktivitas Anda, lengkap dengan riwayat tindak lanjutnya.
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2.5 shrink-0">
            <Button
              variant="primary"
              size="sm"
              onClick={handleRunNewAnalysis}
              disabled={runningAnalysis || loading}
              className="text-xs font-bold shadow-soft-xs cursor-pointer"
            >
              <SparklesIcon className={`w-3.5 h-3.5 mr-1.5 ${runningAnalysis ? 'animate-spin' : ''}`} />
              {runningAnalysis ? 'Menjalankan Analisis...' : 'Jalankan Analisis Baru'}
            </Button>
            <Button
              variant="outline"
              size="sm"
              onClick={() => fetchRecommendations(true)}
              disabled={evaluating || loading}
              className="text-xs font-bold border-emerald-300 text-[#123C32] hover:bg-emerald-50 cursor-pointer"
            >
              <SparklesIcon className={`w-3.5 h-3.5 mr-1.5 ${evaluating ? 'animate-spin' : ''}`} />
              {evaluating ? 'Memperbarui Saran...' : 'Perbarui Rekomendasi'}
            </Button>
          </div>
        </div>

        {/* Summary & Actual Score Context */}
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-4">
          <div className="lg:col-span-8 grid grid-cols-2 sm:grid-cols-4 gap-3">
            <div className="p-4 rounded-2xl bg-white border border-border shadow-soft-xs">
              <span className="text-[11px] font-semibold text-[#526B60] block">
                Perlu Ditindaklanjuti
              </span>
              <div className="text-2xl font-black text-[#123C32] mt-1">{activeCount}</div>
              <span className="text-[11px] text-[#526B60]">Saran aktif saat ini</span>
            </div>
            <div className="p-4 rounded-2xl bg-white border border-border shadow-soft-xs">
              <span className="text-[11px] font-semibold text-[#526B60] block">
                Ditindaklanjuti
              </span>
              <div className="text-2xl font-black text-[#138F78] mt-1">
                {completedCount + scheduledCount}
              </div>
              <span className="text-[11px] text-[#526B60]">
                {scheduledCount} dijadwalkan · {completedCount} selesai
              </span>
            </div>
            <div className="p-4 rounded-2xl bg-white border border-border shadow-soft-xs">
              <span className="text-[11px] font-semibold text-[#526B60] block">
                Diabaikan
              </span>
              <div className="text-2xl font-black text-amber-700 mt-1">{dismissedCount}</div>
              <span className="text-[11px] text-[#526B60]">Ditunda sementara</span>
            </div>
            <div className="p-4 rounded-2xl bg-white border border-border shadow-soft-xs">
              <span className="text-[11px] font-semibold text-[#526B60] block">
                Riwayat Selesai/Lainnya
              </span>
              <div className="text-2xl font-black text-slate-700 mt-1">
                {completedCount + scheduledCount + dismissedCount + pastOtherCount}
              </div>
              <span className="text-[11px] text-[#526B60]">Total arsip tersimpan</span>
            </div>
          </div>

          <div className="lg:col-span-4 rounded-2xl bg-gradient-to-br from-[#123C32] to-[#0A261F] text-white p-5 shadow-soft-xs flex flex-col justify-between gap-2">
            <div className="flex items-center justify-between gap-2">
              <span className="text-[11px] font-bold text-emerald-200 uppercase tracking-wider">
                Skor Produktivitas Terbaru
              </span>
              {scoreInfo && (
                <span className={`px-2.5 py-0.5 rounded-full text-[10px] font-bold border ${scoreInfo.darkBadgeClass}`}>
                  {scoreInfo.category}
                </span>
              )}
            </div>
            {latestPrediction && scoreInfo ? (
              <>
                <div className="flex items-baseline justify-between gap-2">
                  <div className="flex items-baseline gap-2">
                    <span className="text-3xl font-black text-emerald-300">
                      {latestPrediction.predicted_score.toFixed(1)}
                    </span>
                    <span className="text-xs text-white/60">/ 100</span>
                  </div>
                  <span
                    className={`px-2 py-0.5 rounded-full text-[10px] font-bold border ${
                      latestPrediction.llm_status === 'completed'
                        ? 'bg-emerald-400/20 text-emerald-200 border-emerald-400/30'
                        : latestPrediction.llm_status === 'failed'
                        ? 'bg-rose-400/20 text-rose-200 border-rose-400/30'
                        : 'bg-amber-400/20 text-amber-200 border-amber-400/30'
                    }`}
                  >
                    {latestPrediction.llm_status === 'completed'
                      ? 'AI Selesai'
                      : latestPrediction.llm_status === 'failed'
                      ? 'AI Gagal'
                      : 'AI Menunggu'}
                  </span>
                </div>
                <p className="text-[11px] text-emerald-200/80">
                  Analisis: {formatDateTime(latestPrediction.created_at)} · Target:{' '}
                  {formatTargetDate(latestPrediction.prediction_date)}
                </p>
                <p className="text-[11px] text-white/80 leading-relaxed line-clamp-2">
                  {scoreInfo.meaning}
                </p>
                <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
                  <button
                    type="button"
                    onClick={() => setActiveTab('analysis')}
                    className="text-[11px] font-bold text-emerald-300 hover:text-white inline-flex items-center gap-1 cursor-pointer"
                  >
                    <span>Detail &amp; Riwayat Analisis</span>
                    <ArrowRightIcon className="w-3 h-3" />
                  </button>
                  <Link
                    to="/analytics"
                    className="text-[11px] font-semibold text-white/70 hover:text-white"
                  >
                    Buka Analitik
                  </Link>
                </div>
              </>
            ) : (
              <div className="space-y-1.5">
                <p className="text-xs text-white/80 leading-relaxed">
                  Belum ada skor produktivitas yang dihitung. Lengkapi catatan belajar atau gaya hidup lalu jalankan prediksi di halaman Analitik.
                </p>
                <Link
                  to="/analytics"
                  className="text-[11px] font-bold text-emerald-300 hover:text-white inline-flex items-center gap-1"
                >
                  <span>Buka Analitik</span>
                  <ArrowRightIcon className="w-3 h-3" />
                </Link>
              </div>
            )}
          </div>
        </div>

        {/* Latest Personal LLM Recommendation Preview (always accessible on default view) */}
        {latestPrediction && scoreInfo && activeTab !== 'analysis' && (
          <div className="bg-white rounded-3xl border border-border p-5 sm:p-6 shadow-soft-xs space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2 pb-2.5 border-b border-border">
              <div className="flex flex-wrap items-center gap-2">
                <SparklesIcon className="w-4 h-4 text-[#138F78]" />
                <h2 className="text-sm font-bold text-[#123C32]">
                  Rekomendasi Personal AI (LLM) — Analisis Terbaru
                </h2>
                <span className={`px-2.5 py-0.5 rounded-full text-[10px] font-bold border ${scoreInfo.badgeClass}`}>
                  Skor {latestPrediction.predicted_score.toFixed(1)} · {scoreInfo.category}
                </span>
                <span
                  className={`px-2.5 py-0.5 rounded-full text-[10px] font-bold border ${
                    latestPrediction.llm_status === 'completed'
                      ? 'bg-emerald-100 text-emerald-800 border-emerald-200'
                      : latestPrediction.llm_status === 'failed'
                      ? 'bg-rose-100 text-rose-800 border-rose-200'
                      : 'bg-amber-100 text-amber-800 border-amber-200'
                  }`}
                >
                  {latestPrediction.llm_status === 'completed'
                    ? 'Interpretasi AI Selesai'
                    : latestPrediction.llm_status === 'failed'
                    ? 'Interpretasi AI Gagal'
                    : 'Menunggu Interpretasi AI'}
                </span>
              </div>
              <div className="flex items-center gap-3 text-[11px] text-[#526B60]">
                <span>{formatDateTime(latestPrediction.created_at)}</span>
                <button
                  type="button"
                  onClick={() => setActiveTab('analysis')}
                  className="font-bold text-[#138F78] hover:text-[#123C32] inline-flex items-center gap-1 cursor-pointer"
                >
                  <span>Riwayat Analisis ({analysisHistory.length})</span>
                  <ArrowRightIcon className="w-3 h-3" />
                </button>
              </div>
            </div>

            {latestPrediction.llm_status === 'completed' && latestPrediction.llm_interpretation ? (
              <div className="p-4 rounded-2xl bg-[#E8F5F1]/60 border border-emerald-100 text-xs text-[#123C32] leading-relaxed">
                <MarkdownContent content={latestPrediction.llm_interpretation} />
              </div>
            ) : (
              <div className="p-4 rounded-2xl bg-amber-50/80 border border-amber-200 flex flex-wrap items-center justify-between gap-3">
                <p className="text-xs text-amber-900 leading-relaxed flex-1 min-w-[220px]">
                  Hasil prediksi ML ({latestPrediction.predicted_score.toFixed(1)}/100 · {scoreInfo.category}) sudah tersimpan.
                  {latestPrediction.llm_error
                    ? ` Alasan AI gagal: ${latestPrediction.llm_error}`
                    : ' Interpretasi personal AI belum tersedia.'}
                </p>
                <Button
                  variant="primary"
                  size="sm"
                  onClick={() => handleRetryLLM(latestPrediction.id)}
                  disabled={retryingPredictionId === latestPrediction.id}
                  className="text-xs font-bold shrink-0"
                >
                  <SparklesIcon
                    className={`w-3.5 h-3.5 mr-1.5 ${
                      retryingPredictionId === latestPrediction.id ? 'animate-spin' : ''
                    }`}
                  />
                  {retryingPredictionId === latestPrediction.id
                    ? 'Menghubungi AI...'
                    : 'Coba Ulang Interpretasi AI'}
                </Button>
              </div>
            )}
          </div>
        )}

        {/* Feedback Banners */}
        {actionSuccessMessage && (
          <div className="p-4 rounded-2xl bg-emerald-50 border border-emerald-200 text-xs font-semibold text-[#123C32] flex flex-wrap items-center justify-between gap-2 animate-fadeIn">
            <div className="flex items-center gap-2">
              <CheckIcon className="w-4 h-4 text-[#138F78] shrink-0" />
              <span>{actionSuccessMessage}</span>
            </div>
            {lastScheduledDate && (
              <Link
                to={`/calendar?date=${lastScheduledDate}`}
                className="inline-flex items-center gap-1 px-3 py-1.5 rounded-xl text-[11px] font-bold bg-[#138F78] text-white hover:bg-[#123C32] transition-colors"
              >
                <CalendarIcon className="w-3.5 h-3.5" />
                <span>Lihat di Kalender</span>
              </Link>
            )}
          </div>
        )}

        {errorMessage && (
          <div className="p-4 rounded-2xl bg-rose-50 border border-rose-200 text-xs font-semibold text-rose-800 flex items-center justify-between gap-2 animate-fadeIn">
            <span>{errorMessage}</span>
            <Button
              variant="outline"
              size="sm"
              onClick={() => fetchRecommendations(true)}
              className="text-[11px] font-bold text-rose-800 border-rose-300 hover:bg-rose-100"
            >
              Coba Lagi
            </Button>
          </div>
        )}

        {/* View Tabs + Category Filters */}
        <div className="space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="inline-flex flex-wrap items-center bg-slate-100 rounded-xl p-1 gap-1">
              <button
                type="button"
                onClick={() => setActiveTab('pending')}
                className={`px-4 py-2 rounded-lg text-xs font-bold transition-all cursor-pointer ${
                  activeTab === 'pending'
                    ? 'bg-white text-[#123C32] shadow-soft-xs'
                    : 'text-[#526B60] hover:text-[#123C32]'
                }`}
              >
                Perlu Ditindaklanjuti ({filteredActive.length})
              </button>
              <button
                type="button"
                onClick={() => setActiveTab('analysis')}
                className={`px-4 py-2 rounded-lg text-xs font-bold transition-all cursor-pointer ${
                  activeTab === 'analysis'
                    ? 'bg-white text-[#123C32] shadow-soft-xs'
                    : 'text-[#526B60] hover:text-[#123C32]'
                }`}
              >
                Riwayat Analisis ML &amp; AI ({analysisHistory.length})
              </button>
              <button
                type="button"
                onClick={() => setActiveTab('history')}
                className={`px-4 py-2 rounded-lg text-xs font-bold transition-all cursor-pointer ${
                  activeTab === 'history'
                    ? 'bg-white text-[#123C32] shadow-soft-xs'
                    : 'text-[#526B60] hover:text-[#123C32]'
                }`}
              >
                Riwayat Rekomendasi ({filteredHistory.length})
              </button>
            </div>
          </div>

          {activeTab !== 'analysis' && (
            <div className="flex items-center gap-2 overflow-x-auto pb-1 scrollbar-none">
              {SUPPORTED_CATEGORIES.map((cat) => (
                <button
                  key={cat.id}
                  type="button"
                  onClick={() => setSelectedCategory(cat.id)}
                  className={`px-4 py-2 rounded-xl text-xs font-bold transition-all cursor-pointer whitespace-nowrap ${
                    selectedCategory === cat.id
                      ? 'bg-[#123C32] text-white shadow-soft-xs'
                      : 'bg-white text-[#526B60] hover:bg-slate-50 border border-border'
                  }`}
                >
                  {cat.label}
                </button>
              ))}
            </div>
          )}
        </div>

        {/* Main List */}
        {loading ? (
          <div className="space-y-4">
            {[1, 2].map((i) => (
              <div
                key={i}
                className="bg-white rounded-3xl border border-border p-6 shadow-soft-xs space-y-4 animate-pulse"
              >
                <div className="flex items-center justify-between">
                  <div className="h-5 w-32 bg-slate-200 rounded-full" />
                  <div className="h-5 w-24 bg-slate-200 rounded-full" />
                </div>
                <div className="h-6 w-3/4 bg-slate-200 rounded-lg" />
                <div className="h-14 w-full bg-slate-100 rounded-xl" />
              </div>
            ))}
          </div>
        ) : activeTab === 'pending' ? (
          filteredActive.length === 0 ? (
            <div className="bg-white rounded-3xl border border-dashed border-border p-10 sm:p-12 text-center space-y-4 shadow-soft-xs">
              <div className="w-14 h-14 rounded-2xl bg-emerald-50 text-[#138F78] flex items-center justify-center mx-auto">
                <SparklesIcon className="w-7 h-7" />
              </div>
              <div className="space-y-2">
                <h3 className="text-base font-bold text-[#123C32]">
                  {history.length > 0
                    ? 'Tidak Ada Rekomendasi Aktif Saat Ini'
                    : 'Belum Ada Rekomendasi untuk Anda'}
                </h3>
                <p className="text-xs sm:text-sm text-[#526B60] max-w-lg mx-auto leading-relaxed">
                  {selectedCategory !== 'all'
                    ? `Belum ada rekomendasi aktif dalam kategori "${selectedCategory}".`
                    : history.length > 0
                    ? 'Semua saran sebelumnya sudah Anda selesaikan, abaikan, atau melewati masa berlakunya. Anda dapat meninjau riwayatnya atau mencatat aktivitas terbaru untuk evaluasi ulang.'
                    : 'Belum ada rekomendasi untuk Anda. Lengkapi aktivitas belajar dan data gaya hidup agar Mindora dapat memberikan saran yang lebih relevan.'}
                </p>
              </div>
              <div className="pt-2 flex flex-wrap items-center justify-center gap-2.5">
                <Link
                  to="/study"
                  className="inline-flex items-center px-4 py-2 rounded-xl text-xs font-bold text-white bg-[#138F78] hover:bg-[#123C32] transition-colors shadow-soft-xs"
                >
                  Catat Sesi Belajar
                </Link>
                <Link
                  to="/lifestyle"
                  className="inline-flex items-center px-4 py-2 rounded-xl text-xs font-bold text-[#123C32] bg-emerald-50 border border-emerald-200 hover:bg-emerald-100 transition-colors"
                >
                  Catat Gaya Hidup
                </Link>
                {history.length > 0 && (
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => setActiveTab('history')}
                    className="text-xs font-bold border-border text-[#526B60]"
                  >
                    Lihat Riwayat ({history.length})
                  </Button>
                )}
              </div>
            </div>
          ) : (
            <div className="space-y-4">
              {filteredActive.map((rec) => {
                const isExpanded = !!expandedEvidence[rec.id];
                const evidenceEntries = Object.entries(rec.evidence || {}).filter(
                  ([key]) => !HIDDEN_EVIDENCE_KEYS.has(key)
                );

                return (
                  <div
                    key={rec.id}
                    className="bg-white rounded-3xl border border-border hover:border-emerald-300/60 p-6 sm:p-7 shadow-soft-xs transition-all space-y-5"
                  >
                    {/* Top Metadata */}
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="flex flex-wrap items-center gap-2">
                        <span
                          className={`px-3 py-1 rounded-full text-[10px] font-black uppercase tracking-wider border ${getPriorityBadgeClass(
                            rec.priority
                          )}`}
                        >
                          Prioritas {translatePriority(rec.priority)}
                        </span>
                        <span className="px-2.5 py-0.5 rounded-lg bg-emerald-50 text-[#123C32] text-[11px] font-semibold border border-emerald-200">
                          {translateCategory(rec.category)}
                        </span>
                        <span
                          className={`px-2.5 py-0.5 rounded-lg text-[11px] font-semibold border ${getStatusBadgeClass(
                            rec.status
                          )}`}
                        >
                          {translateStatus(rec.status)}
                        </span>
                      </div>

                      <div className="flex flex-wrap items-center gap-3 text-[11px] text-[#526B60]">
                        <span className="inline-flex items-center gap-1">
                          <ClockIcon className="w-3.5 h-3.5 text-slate-400" />
                          Dibuat: {formatDateTime(rec.created_at)}
                        </span>
                        <span>Berlaku hingga: {formatDateTime(rec.valid_until)}</span>
                      </div>
                    </div>

                    {/* Title & Message */}
                    <div className="space-y-1.5">
                      <h3 className="text-lg font-bold text-[#123C32] tracking-tight">
                        {rec.title}
                      </h3>
                      <p className="text-sm text-[#123C32] font-medium leading-relaxed">
                        {rec.message}
                      </p>
                    </div>

                    {/* Reason Callout */}
                    <div className="p-4 rounded-2xl bg-[#E8F5F1]/70 border border-emerald-100 text-xs text-[#123C32] leading-relaxed">
                      <span className="font-bold block text-[11px] uppercase tracking-wider text-[#138F78] mb-1">
                        Alasan Rekomendasi Diberikan
                      </span>
                      {rec.explanation}
                    </div>

                    {/* Supporting Data */}
                    {evidenceEntries.length > 0 && (
                      <div className="border border-slate-200 rounded-2xl overflow-hidden bg-slate-50/50">
                        <button
                          type="button"
                          onClick={() => toggleEvidence(rec.id)}
                          className="w-full px-4 py-3 flex items-center justify-between text-left text-xs font-bold text-[#123C32] hover:bg-slate-100/70 transition-colors cursor-pointer"
                        >
                          <span>Data Pendukung dari Catatan Anda ({evidenceEntries.length})</span>
                          <ChevronDownIcon
                            className={`w-4 h-4 text-slate-400 transition-transform duration-200 ${
                              isExpanded ? 'rotate-180 text-[#138F78]' : ''
                            }`}
                          />
                        </button>

                        {isExpanded && (
                          <div className="p-4 border-t border-slate-200 bg-white text-xs">
                            <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                              {evidenceEntries.map(([key, val]) => {
                                const label =
                                  EVIDENCE_LABEL_MAP[key] ||
                                  key.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase());
                                return (
                                  <div
                                    key={key}
                                    className="p-2.5 rounded-xl bg-slate-50 border border-slate-100 flex flex-col justify-between"
                                  >
                                    <span className="text-[10px] font-semibold text-slate-500">
                                      {label}
                                    </span>
                                    <span className="text-xs font-bold text-[#123C32] mt-0.5 break-words">
                                      {formatEvidenceValue(val)}
                                    </span>
                                  </div>
                                );
                              })}
                            </div>
                          </div>
                        )}
                      </div>
                    )}

                    {/* Actions */}
                    <div className="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-slate-100">
                      <div>
                        {rec.action_route && (
                          <Link
                            to={rec.action_route}
                            className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-bold text-white bg-[#138F78] hover:bg-[#123C32] transition-colors shadow-soft-xs"
                          >
                            <span>{rec.action_label || 'Tindak Lanjuti'}</span>
                            <ArrowRightIcon className="w-3.5 h-3.5" />
                          </Link>
                        )}
                      </div>

                      <div className="flex flex-wrap items-center gap-2">
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => openScheduleModal(rec)}
                          className="text-xs font-bold text-[#123C32] border-teal-300 bg-teal-50/50 hover:bg-teal-100/70 cursor-pointer"
                        >
                          <CalendarIcon className="w-3.5 h-3.5 mr-1 text-[#138F78]" />
                          Jadwalkan
                        </Button>

                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => handleStatusUpdate(rec.id, 'completed')}
                          className="text-xs font-bold text-emerald-800 border-emerald-300 hover:bg-emerald-50 cursor-pointer"
                        >
                          <CheckIcon className="w-3.5 h-3.5 mr-1 text-[#138F78]" />
                          Tandai Selesai
                        </Button>

                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => handleStatusUpdate(rec.id, 'dismissed')}
                          className="text-xs font-semibold text-slate-500 hover:text-rose-700 hover:bg-rose-50 cursor-pointer"
                        >
                          <CloseIcon className="w-3.5 h-3.5 mr-1" />
                          Abaikan (48 Jam)
                        </Button>
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
          )
        ) : activeTab === 'analysis' ? (
          <AnalysisHistorySection
            analysisHistory={analysisHistory}
            retryingId={retryingPredictionId}
            runningAnalysis={runningAnalysis}
            onRunNewAnalysis={handleRunNewAnalysis}
            onRetryLLM={handleRetryLLM}
            onScheduleRec={openScheduleModal}
            onUpdateRecStatus={handleStatusUpdate}
          />
        ) : filteredHistory.length === 0 ? (
          <div className="bg-white rounded-3xl border border-dashed border-border p-12 text-center space-y-2 shadow-soft-xs">
            <h3 className="text-base font-bold text-[#123C32]">Belum Ada Riwayat Rekomendasi</h3>
            <p className="text-xs text-[#526B60] max-w-md mx-auto leading-relaxed">
              {selectedCategory === 'all'
                ? 'Rekomendasi yang telah Anda selesaikan, abaikan, atau berakhir masa berlakunya akan tersimpan otomatis di sini.'
                : `Belum ada riwayat rekomendasi dalam kategori "${selectedCategory}".`}
            </p>
          </div>
        ) : (
          <div className="space-y-3">
            {filteredHistory.map((rec) => (
              <div
                key={rec.id}
                className="bg-white rounded-2xl border border-border p-5 shadow-soft-xs space-y-3"
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="px-2.5 py-0.5 rounded-lg bg-emerald-50 text-[#123C32] text-[11px] font-semibold border border-emerald-200">
                      {translateCategory(rec.category)}
                    </span>
                    <span
                      className={`px-2.5 py-0.5 rounded-lg text-[11px] font-bold border ${getStatusBadgeClass(
                        rec.status
                      )}`}
                    >
                      {translateStatus(rec.status)}
                    </span>
                  </div>
                  <div className="flex flex-wrap items-center gap-3 text-[11px] text-[#526B60]">
                    <span>Dibuat: {formatDateTime(rec.created_at)}</span>
                    <span>Diperbarui: {formatDateTime(rec.updated_at)}</span>
                  </div>
                </div>

                <div className="space-y-1">
                  <h3 className="text-base font-bold text-[#123C32]">{rec.title}</h3>
                  <p className="text-xs sm:text-sm text-[#526B60] leading-relaxed">{rec.message}</p>
                </div>

                <div className="p-3 rounded-xl bg-slate-50 border border-slate-100 text-xs text-slate-700 leading-relaxed">
                  <span className="font-semibold text-[#123C32]">Alasan: </span>
                  {rec.explanation}
                </div>

                {rec.status === 'scheduled' && (
                  <div className="flex items-center justify-end">
                    <Link
                      to="/calendar"
                      className="inline-flex items-center gap-1.5 text-xs font-bold text-[#138F78] hover:text-[#123C32]"
                    >
                      <CalendarIcon className="w-3.5 h-3.5" />
                      <span>Lihat Agenda di Kalender</span>
                      <ArrowRightIcon className="w-3 h-3" />
                    </Link>
                  </div>
                )}
              </div>
            ))}
          </div>
        )}

        {/* Schedule Recommendation to Calendar Modal */}
        {schedulingRec && (
          <div className="fixed inset-0 z-50 bg-slate-900/40 backdrop-blur-xs flex items-center justify-center p-4">
            <div className="bg-white rounded-3xl border border-border max-w-md w-full p-6 shadow-soft-lg space-y-4 animate-scaleUp">
              <div className="flex items-center justify-between">
                <div>
                  <h3 className="text-base font-bold text-[#123C32]">Jadwalkan Rekomendasi</h3>
                  <p className="text-[11px] text-text-secondary mt-0.5">
                    Pilih tanggal dan waktu pelaksanaan (WIB) untuk menambahkan ke Kalender.
                  </p>
                </div>
                <button
                  type="button"
                  onClick={() => setSchedulingRec(null)}
                  className="p-1 rounded-lg text-text-secondary hover:text-text-primary hover:bg-surface-muted cursor-pointer"
                  aria-label="Tutup modal penjadwalan"
                >
                  <CloseIcon className="w-5 h-5" />
                </button>
              </div>

              <form onSubmit={handleScheduleSubmit} className="space-y-3.5">
                {scheduleError && (
                  <div className="p-3 rounded-xl bg-rose-50 border border-rose-200 text-xs font-semibold text-rose-800">
                    {scheduleError}
                  </div>
                )}

                <div>
                  <label className="text-xs font-bold text-text-primary block mb-1">
                    Judul Agenda *
                  </label>
                  <input
                    type="text"
                    required
                    value={scheduleTitle}
                    onChange={(e) => setScheduleTitle(e.target.value)}
                    className="w-full h-10 px-3 rounded-xl border border-border text-xs focus:ring-2 focus:ring-[#138F78]/20 focus:outline-none"
                  />
                </div>

                <div className="grid grid-cols-2 gap-3">
                  <div>
                    <label className="text-xs font-bold text-text-primary block mb-1">
                      Tanggal (WIB) *
                    </label>
                    <input
                      type="date"
                      required
                      value={scheduleDate}
                      onChange={(e) => setScheduleDate(e.target.value)}
                      className="w-full h-10 px-3 rounded-xl border border-border text-xs focus:ring-2 focus:ring-[#138F78]/20 focus:outline-none"
                    />
                  </div>

                  <div>
                    <label className="text-xs font-bold text-text-primary block mb-1">
                      Kategori Agenda
                    </label>
                    <select
                      value={scheduleType}
                      onChange={(e) => setScheduleType(e.target.value as CalendarEventType)}
                      className="w-full h-10 px-3 rounded-xl border border-border text-xs focus:ring-2 focus:ring-[#138F78]/20 focus:outline-none bg-white"
                    >
                      <option value="recommendation">Rekomendasi</option>
                      <option value="study">Sesi Belajar</option>
                      <option value="lecture">Kuliah / Kelas</option>
                      <option value="meeting">Pertemuan</option>
                    </select>
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-3">
                  <div>
                    <label className="text-xs font-bold text-text-primary block mb-1">
                      Jam Mulai (WIB) *
                    </label>
                    <input
                      type="time"
                      required
                      value={scheduleStartTime}
                      onChange={(e) => setScheduleStartTime(e.target.value)}
                      className="w-full h-10 px-3 rounded-xl border border-border text-xs focus:ring-2 focus:ring-[#138F78]/20 focus:outline-none"
                    />
                  </div>

                  <div>
                    <label className="text-xs font-bold text-text-primary block mb-1">
                      Jam Selesai (WIB) *
                    </label>
                    <input
                      type="time"
                      required
                      value={scheduleEndTime}
                      onChange={(e) => setScheduleEndTime(e.target.value)}
                      className="w-full h-10 px-3 rounded-xl border border-border text-xs focus:ring-2 focus:ring-[#138F78]/20 focus:outline-none"
                    />
                  </div>
                </div>

                <div>
                  <label className="text-xs font-bold text-text-primary block mb-1">
                    Catatan (Opsional)
                  </label>
                  <textarea
                    rows={2}
                    value={scheduleNotes}
                    onChange={(e) => setScheduleNotes(e.target.value)}
                    className="w-full p-3 rounded-xl border border-border text-xs focus:ring-2 focus:ring-[#138F78]/20 focus:outline-none resize-none"
                  />
                </div>

                <div className="flex items-center justify-end gap-2 pt-2">
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={() => setSchedulingRec(null)}
                    disabled={schedulingSubmitting}
                    className="text-xs"
                  >
                    Batal
                  </Button>
                  <Button
                    type="submit"
                    variant="primary"
                    size="sm"
                    disabled={schedulingSubmitting}
                    className="text-xs font-bold shadow-soft-xs"
                  >
                    {schedulingSubmitting ? 'Menjadwalkan...' : 'Simpan ke Kalender'}
                  </Button>
                </div>
              </form>
            </div>
          </div>
        )}
      </div>
    </DashboardTemplate>
  );
}
