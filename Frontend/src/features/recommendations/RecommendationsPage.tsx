import { useState, useEffect, useCallback } from 'react';
import { Link } from 'react-router-dom';
import { toast } from 'sonner';
import { DashboardTemplate } from '../../components/templates';
import {
  SparklesIcon,
  CheckIcon,
  CloseIcon,
  ArrowRightIcon,
  CalendarIcon,
  Button,
} from '../../components/atoms';
import { AnalysisHistorySection } from './AnalysisHistorySection';
import { productivityService } from '../../services/productivityService';
import type {
  ProductivityPrediction,
  RecommendationItem,
  RecommendationPriority,
  CalendarEventType,
  UserProfile,
} from '../../types';
import { useAuth } from '../../hooks';
import {
  formatDateTime,
  translatePriority,
  translateCategory,
  translateStatus,
  getScoreCategoryPresentation,
  getJakartaDateString,
  JAKARTA_TIMEZONE,
} from '../../utils/i18n';

export default function RecommendationsPage() {
  const { user } = useAuth();
  const [recommendations, setRecommendations] = useState<RecommendationItem[]>([]);
  const [history, setHistory] = useState<RecommendationItem[]>([]);
  const [latestPrediction, setLatestPrediction] = useState<ProductivityPrediction | null>(null);
  const [analysisHistory, setAnalysisHistory] = useState<ProductivityPrediction[]>([]);
  const [activeTab, setActiveTab] = useState<'pending' | 'history' | 'analysis'>('pending');
  const [loading, setLoading] = useState<boolean>(true);
  const [evaluating, setEvaluating] = useState<boolean>(true);
  const [runningAnalysis, setRunningAnalysis] = useState<boolean>(false);
  const [retryingPredictionId, setRetryingPredictionId] = useState<string | null>(null);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [actionSuccessMessage, setActionSuccessMessage] = useState<string | null>(null);
  const [lastScheduledDate, setLastScheduledDate] = useState<string | null>(null);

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
      <div className="space-y-5 max-w-4xl mx-auto pb-12">
        {/* Header */}
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 bg-white p-6 rounded-3xl border border-border shadow-soft-xs">
          <div className="space-y-1">
            <h1 className="text-2xl font-black text-[#123C32] tracking-tight">
              Rekomendasi Untukmu
            </h1>
            <p className="text-xs sm:text-sm text-[#526B60]">
              Langkah sederhana yang bisa langsung kamu lakukan berdasarkan aktivitas belajarmu.
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-2 shrink-0">
            <Button
              variant="primary"
              size="sm"
              onClick={() => fetchRecommendations(true)}
              disabled={evaluating || loading}
              className="text-xs font-bold shadow-soft-xs cursor-pointer"
            >
              <SparklesIcon className={`w-3.5 h-3.5 mr-1.5 ${evaluating ? 'animate-spin' : ''}`} />
              {evaluating ? 'Memperbarui...' : 'Perbarui Saran'}
            </Button>
            <Button
              variant="outline"
              size="sm"
              onClick={handleRunNewAnalysis}
              disabled={runningAnalysis || loading}
              className="text-xs font-bold border-emerald-300 text-[#123C32] hover:bg-emerald-50 cursor-pointer"
            >
              {runningAnalysis ? 'Menganalisis...' : 'Analisis AI'}
            </Button>
          </div>
        </div>

        {/* Compact Score Context Bar */}
        {latestPrediction && scoreInfo && (
          <div className="bg-white rounded-2xl border border-border px-5 py-3.5 shadow-soft-xs flex flex-wrap items-center justify-between gap-3">
            <div className="flex flex-wrap items-center gap-2.5 text-xs">
              <span className="text-[#526B60] font-medium">Skor produktivitas terakhirmu:</span>
              <span className="font-black text-[#123C32] text-sm">
                {latestPrediction.predicted_score.toFixed(1)}/100
              </span>
              <span className={`px-2.5 py-0.5 rounded-full text-[11px] font-bold border ${scoreInfo.badgeClass}`}>
                {scoreInfo.category}
              </span>
            </div>
            <Link
              to="/analytics"
              className="text-xs font-bold text-[#138F78] hover:text-[#123C32] inline-flex items-center gap-1"
            >
              <span>Lihat Penjelasan Skor</span>
              <ArrowRightIcon className="w-3.5 h-3.5" />
            </Link>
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

        {/* Simple Tabs */}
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
            Saran Aktif ({recommendations.length})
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
            Riwayat ({history.length})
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
            Analisis AI ({analysisHistory.length})
          </button>
        </div>

        {/* Main List */}
        {loading ? (
          <div className="space-y-4">
            {[1, 2].map((i) => (
              <div
                key={i}
                className="bg-white rounded-3xl border border-border p-6 shadow-soft-xs space-y-3 animate-pulse"
              >
                <div className="h-5 w-32 bg-slate-200 rounded-full" />
                <div className="h-6 w-3/4 bg-slate-200 rounded-lg" />
                <div className="h-12 w-full bg-slate-100 rounded-xl" />
              </div>
            ))}
          </div>
        ) : activeTab === 'pending' ? (
          recommendations.length === 0 ? (
            <div className="bg-white rounded-3xl border border-dashed border-border p-10 text-center space-y-4 shadow-soft-xs">
              <div className="w-12 h-12 rounded-2xl bg-emerald-50 text-[#138F78] flex items-center justify-center mx-auto">
                <SparklesIcon className="w-6 h-6" />
              </div>
              <div className="space-y-1.5">
                <h3 className="text-base font-bold text-[#123C32]">
                  {history.length > 0 ? 'Semua Saran Sudah Ditindaklanjuti' : 'Belum Ada Saran Saat Ini'}
                </h3>
                <p className="text-xs sm:text-sm text-[#526B60] max-w-md mx-auto leading-relaxed">
                  Catat sesi belajar atau kebiasaan harianmu agar Mindora bisa memberi saran yang sesuai.
                </p>
              </div>
              <div className="flex flex-wrap items-center justify-center gap-2.5">
                <Link
                  to="/study"
                  className="inline-flex items-center px-4 py-2 rounded-xl text-xs font-bold text-white bg-[#138F78] hover:bg-[#123C32] transition-colors"
                >
                  Catat Belajar
                </Link>
                <Link
                  to="/lifestyle"
                  className="inline-flex items-center px-4 py-2 rounded-xl text-xs font-bold text-[#123C32] bg-emerald-50 border border-emerald-200 hover:bg-emerald-100 transition-colors"
                >
                  Catat Gaya Hidup
                </Link>
              </div>
            </div>
          ) : (
            <div className="space-y-4">
              {recommendations.map((rec) => (
                <div
                  key={rec.id}
                  className="bg-white rounded-2xl border border-border hover:border-emerald-300/60 p-5 sm:p-6 shadow-soft-xs transition-all space-y-4"
                >
                  <div className="flex flex-wrap items-center gap-2">
                    <span
                      className={`px-2.5 py-0.5 rounded-full text-[10px] font-bold uppercase tracking-wider border ${getPriorityBadgeClass(
                        rec.priority
                      )}`}
                    >
                      Prioritas {translatePriority(rec.priority)}
                    </span>
                    <span className="px-2.5 py-0.5 rounded-lg bg-emerald-50 text-[#123C32] text-[11px] font-semibold border border-emerald-200">
                      {translateCategory(rec.category)}
                    </span>
                  </div>

                  <div className="space-y-1.5">
                    <h3 className="text-base sm:text-lg font-bold text-[#123C32]">{rec.title}</h3>
                    <p className="text-sm text-[#123C32] leading-relaxed">{rec.message}</p>
                    <p className="text-xs text-[#526B60] leading-relaxed">
                      <span className="font-semibold text-[#138F78]">Kenapa disarankan: </span>
                      {rec.explanation}
                    </p>
                  </div>

                  <div className="flex flex-wrap items-center justify-between gap-2 pt-3 border-t border-slate-100">
                    <div>
                      {rec.action_route && (
                        <Link
                          to={rec.action_route}
                          className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-bold text-white bg-[#138F78] hover:bg-[#123C32] transition-colors"
                        >
                          <span>{rec.action_label || 'Lakukan Sekarang'}</span>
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
                        Selesai
                      </Button>

                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => handleStatusUpdate(rec.id, 'dismissed')}
                        className="text-xs font-semibold text-slate-500 hover:text-rose-700 hover:bg-rose-50 cursor-pointer"
                      >
                        <CloseIcon className="w-3.5 h-3.5 mr-1" />
                        Lewati
                      </Button>
                    </div>
                  </div>
                </div>
              ))}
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
        ) : history.length === 0 ? (
          <div className="bg-white rounded-3xl border border-dashed border-border p-12 text-center space-y-2 shadow-soft-xs">
            <h3 className="text-base font-bold text-[#123C32]">Belum Ada Riwayat Rekomendasi</h3>
            <p className="text-xs text-[#526B60] max-w-md mx-auto leading-relaxed">
              Saran yang sudah kamu selesaikan, jadwalkan, atau lewati akan muncul di sini.
            </p>
          </div>
        ) : (
          <div className="space-y-3">
            {history.map((rec) => (
              <div
                key={rec.id}
                className="bg-white rounded-2xl border border-border p-5 shadow-soft-xs space-y-2.5"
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
                  <span className="text-[11px] text-[#526B60]">
                    {formatDateTime(rec.updated_at)}
                  </span>
                </div>

                <h3 className="text-base font-bold text-[#123C32]">{rec.title}</h3>
                <p className="text-xs sm:text-sm text-[#526B60] leading-relaxed">{rec.message}</p>

                {rec.status === 'scheduled' && (
                  <div className="flex items-center justify-end pt-1">
                    <Link
                      to="/calendar"
                      className="inline-flex items-center gap-1.5 text-xs font-bold text-[#138F78] hover:text-[#123C32]"
                    >
                      <CalendarIcon className="w-3.5 h-3.5" />
                      <span>Lihat di Kalender</span>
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
