import { useState, useMemo } from 'react';
import {
  SparklesIcon,
  ClockIcon,
  CheckIcon,
  CloseIcon,
  CalendarIcon,
  Button,
} from '../../components/atoms';
import { MarkdownContent } from '../../components/molecules';
import type { ProductivityPrediction, RecommendationItem } from '../../types';
import {
  formatDateTime,
  formatTargetDate,
  getScoreCategoryPresentation,
  translatePriority,
  translateCategory,
  translateStatus,
  translatePredictionState,
} from '../../utils/i18n';

export interface AnalysisHistorySectionProps {
  analysisHistory: ProductivityPrediction[];
  retryingId: string | null;
  runningAnalysis: boolean;
  onRunNewAnalysis: () => void;
  onRetryLLM: (predictionId: string) => void;
  onScheduleRec: (rec: RecommendationItem) => void;
  onUpdateRecStatus: (recId: string, status: 'completed' | 'dismissed') => void;
}

function getLLMStatusBadge(status?: string) {
  switch (status) {
    case 'completed':
      return {
        label: 'Interpretasi AI Selesai',
        cls: 'bg-emerald-100 text-emerald-800 border-emerald-200',
      };
    case 'failed':
      return {
        label: 'Interpretasi AI Gagal',
        cls: 'bg-rose-100 text-rose-800 border-rose-200',
      };
    case 'pending':
    default:
      return {
        label: 'Menunggu Interpretasi AI',
        cls: 'bg-amber-100 text-amber-800 border-amber-200',
      };
  }
}

function formatDelta(diff: number, unit: string = '', invertGood: boolean = false) {
  const rounded = Math.round(diff * 10) / 10;
  if (rounded === 0) {
    return { text: `0${unit}`, cls: 'text-slate-600 bg-slate-100' };
  }
  const isPositive = rounded > 0;
  const isGood = invertGood ? !isPositive : isPositive;
  return {
    text: `${isPositive ? '+' : ''}${rounded}${unit}`,
    cls: isGood ? 'text-emerald-800 bg-emerald-100' : 'text-rose-800 bg-rose-100',
  };
}

export function AnalysisHistorySection({
  analysisHistory,
  retryingId,
  runningAnalysis,
  onRunNewAnalysis,
  onRetryLLM,
  onScheduleRec,
  onUpdateRecStatus,
}: AnalysisHistorySectionProps) {
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [compareNewId, setCompareNewId] = useState<string | null>(null);
  const [compareOldId, setCompareOldId] = useState<string | null>(null);

  const selectedPrediction = useMemo(() => {
    if (analysisHistory.length === 0) return null;
    if (selectedId) {
      const found = analysisHistory.find((p) => p.id === selectedId);
      if (found) return found;
    }
    return analysisHistory[0];
  }, [analysisHistory, selectedId]);

  const comparePair = useMemo(() => {
    if (analysisHistory.length < 2) return null;
    const newer =
      (compareNewId && analysisHistory.find((p) => p.id === compareNewId)) ||
      analysisHistory[0];
    const older =
      (compareOldId && analysisHistory.find((p) => p.id === compareOldId)) ||
      analysisHistory.find((p) => p.id !== newer.id) ||
      analysisHistory[1];
    if (!newer || !older) return null;
    return { newer, older };
  }, [analysisHistory, compareNewId, compareOldId]);

  if (analysisHistory.length === 0) {
    return (
      <div className="bg-white rounded-3xl border border-dashed border-border p-10 sm:p-12 text-center space-y-4 shadow-soft-xs">
        <div className="w-14 h-14 rounded-2xl bg-emerald-50 text-[#138F78] flex items-center justify-center mx-auto">
          <SparklesIcon className="w-7 h-7" />
        </div>
        <div className="space-y-1.5">
          <h3 className="text-base font-bold text-[#123C32]">
            Belum Ada Riwayat Analisis Produktivitas
          </h3>
          <p className="text-xs sm:text-sm text-[#526B60] max-w-lg mx-auto leading-relaxed">
            Jalankan analisis untuk menghitung skor produktivitas Machine Learning beserta interpretasi dan saran tindakan dari AI yang tersimpan permanen di akun Anda.
          </p>
        </div>
        <Button
          variant="primary"
          size="sm"
          onClick={onRunNewAnalysis}
          disabled={runningAnalysis}
          className="text-xs font-bold shadow-soft-xs"
        >
          <SparklesIcon className={`w-3.5 h-3.5 mr-1.5 ${runningAnalysis ? 'animate-spin' : ''}`} />
          {runningAnalysis ? 'Menganalisis...' : 'Jalankan Analisis Pertama'}
        </Button>
      </div>
    );
  }

  const selectedStyle = selectedPrediction
    ? getScoreCategoryPresentation(
        selectedPrediction.predicted_score,
        selectedPrediction.productivity_category || selectedPrediction.interpretation?.category,
        selectedPrediction.interpretation?.category_key,
        selectedPrediction.interpretation?.range_label,
        selectedPrediction.interpretation?.category_meaning
      )
    : null;
  const selectedLLMBadge = selectedPrediction
    ? getLLMStatusBadge(selectedPrediction.llm_status)
    : null;

  return (
    <div className="space-y-6">
      {/* Comparison Card when >= 2 analyses exist */}
      {comparePair && (
        <div className="bg-white rounded-3xl border border-border p-5 sm:p-6 shadow-soft-xs space-y-4">
          <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2 pb-3 border-b border-border">
            <div>
              <h3 className="text-sm font-bold text-[#123C32]">
                Perbandingan Analisis Berdasarkan Waktu
              </h3>
              <p className="text-[11px] text-[#526B60]">
                Bandingkan perubahan skor, kategori, dan kebiasaan antar dua proses analisis.
              </p>
            </div>
            <div className="flex flex-wrap items-center gap-2 text-xs">
              <select
                aria-label="Pilih analisis pembanding lama"
                value={comparePair.older.id}
                onChange={(e) => setCompareOldId(e.target.value)}
                className="h-9 px-2.5 rounded-xl border border-border text-xs bg-white text-[#123C32] font-medium"
              >
                {analysisHistory.map((p) => (
                  <option key={p.id} value={p.id}>
                    Lama: {formatDateTime(p.created_at)} ({p.predicted_score.toFixed(1)})
                  </option>
                ))}
              </select>
              <span className="text-[11px] font-bold text-[#526B60]">vs</span>
              <select
                aria-label="Pilih analisis pembanding baru"
                value={comparePair.newer.id}
                onChange={(e) => setCompareNewId(e.target.value)}
                className="h-9 px-2.5 rounded-xl border border-border text-xs bg-white text-[#123C32] font-medium"
              >
                {analysisHistory.map((p) => (
                  <option key={p.id} value={p.id}>
                    Baru: {formatDateTime(p.created_at)} ({p.predicted_score.toFixed(1)})
                  </option>
                ))}
              </select>
            </div>
          </div>

          {(() => {
            const scoreDelta = formatDelta(
              comparePair.newer.predicted_score - comparePair.older.predicted_score,
              ' poin'
            );
            const studyDelta = formatDelta(
              comparePair.newer.study_hours - comparePair.older.study_hours,
              ' jam'
            );
            const olderCat =
              comparePair.older.productivity_category ||
              comparePair.older.interpretation?.category ||
              '—';
            const newerCat =
              comparePair.newer.productivity_category ||
              comparePair.newer.interpretation?.category ||
              '—';
            const sleepDelta =
              comparePair.newer.sleep_hours !== undefined &&
              comparePair.older.sleep_hours !== undefined
                ? formatDelta(comparePair.newer.sleep_hours - comparePair.older.sleep_hours, ' jam')
                : null;
            const phoneDelta =
              comparePair.newer.phone_usage_hours !== undefined &&
              comparePair.older.phone_usage_hours !== undefined
                ? formatDelta(
                    comparePair.newer.phone_usage_hours - comparePair.older.phone_usage_hours,
                    ' jam',
                    true
                  )
                : null;

            return (
              <div className="grid grid-cols-2 sm:grid-cols-5 gap-3">
                <div className="p-3 rounded-2xl bg-slate-50 border border-slate-200/70 space-y-1">
                  <span className="text-[10px] font-semibold text-slate-500 block">
                    Perubahan Skor
                  </span>
                  <div className="flex items-center gap-2">
                    <span className="text-sm font-bold text-[#123C32]">
                      {comparePair.older.predicted_score.toFixed(1)} →{' '}
                      {comparePair.newer.predicted_score.toFixed(1)}
                    </span>
                  </div>
                  <span className={`inline-block text-[10px] font-bold px-2 py-0.5 rounded-full ${scoreDelta.cls}`}>
                    {scoreDelta.text}
                  </span>
                </div>

                <div className="p-3 rounded-2xl bg-slate-50 border border-slate-200/70 space-y-1">
                  <span className="text-[10px] font-semibold text-slate-500 block">
                    Kategori
                  </span>
                  <span className="text-xs font-bold text-[#123C32] block">
                    {olderCat} → {newerCat}
                  </span>
                </div>

                <div className="p-3 rounded-2xl bg-slate-50 border border-slate-200/70 space-y-1">
                  <span className="text-[10px] font-semibold text-slate-500 block">
                    Durasi Belajar
                  </span>
                  <span className="text-xs font-bold text-[#123C32] block">
                    {comparePair.older.study_hours}j → {comparePair.newer.study_hours}j
                  </span>
                  <span className={`inline-block text-[10px] font-bold px-2 py-0.5 rounded-full ${studyDelta.cls}`}>
                    {studyDelta.text}
                  </span>
                </div>

                <div className="p-3 rounded-2xl bg-slate-50 border border-slate-200/70 space-y-1">
                  <span className="text-[10px] font-semibold text-slate-500 block">
                    Durasi Tidur
                  </span>
                  <span className="text-xs font-bold text-[#123C32] block">
                    {comparePair.older.sleep_hours ?? '—'}j → {comparePair.newer.sleep_hours ?? '—'}j
                  </span>
                  {sleepDelta && (
                    <span className={`inline-block text-[10px] font-bold px-2 py-0.5 rounded-full ${sleepDelta.cls}`}>
                      {sleepDelta.text}
                    </span>
                  )}
                </div>

                <div className="p-3 rounded-2xl bg-slate-50 border border-slate-200/70 space-y-1">
                  <span className="text-[10px] font-semibold text-slate-500 block">
                    Layar Ponsel
                  </span>
                  <span className="text-xs font-bold text-[#123C32] block">
                    {comparePair.older.phone_usage_hours ?? '—'}j →{' '}
                    {comparePair.newer.phone_usage_hours ?? '—'}j
                  </span>
                  {phoneDelta && (
                    <span className={`inline-block text-[10px] font-bold px-2 py-0.5 rounded-full ${phoneDelta.cls}`}>
                      {phoneDelta.text}
                    </span>
                  )}
                </div>
              </div>
            );
          })()}
        </div>
      )}

      {/* Master-Detail Analysis History */}
      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
        {/* Left List (5 cols) */}
        <div className="lg:col-span-5 bg-white rounded-3xl border border-border p-5 shadow-soft-xs space-y-3">
          <div className="flex items-center justify-between pb-2 border-b border-border">
            <h3 className="text-sm font-bold text-[#123C32]">
              Daftar Proses Analisis ({analysisHistory.length})
            </h3>
            <span className="text-[11px] text-[#526B60]">Urut terbaru</span>
          </div>

          <div className="space-y-2.5 max-h-[640px] overflow-y-auto pr-1">
            {analysisHistory.map((pred, index) => {
              const isSelected = selectedPrediction?.id === pred.id;
              const catStyle = getScoreCategoryPresentation(
                pred.predicted_score,
                pred.productivity_category || pred.interpretation?.category,
                pred.interpretation?.category_key,
                pred.interpretation?.range_label,
                pred.interpretation?.category_meaning
              );
              const llmBadge = getLLMStatusBadge(pred.llm_status);

              return (
                <button
                  key={pred.id}
                  type="button"
                  onClick={() => setSelectedId(pred.id)}
                  className={`w-full text-left p-4 rounded-2xl border transition-all space-y-2 cursor-pointer ${
                    isSelected
                      ? 'border-[#138F78] bg-emerald-50/50 ring-2 ring-[#138F78]/15 shadow-soft-xs'
                      : 'border-border hover:border-emerald-300 bg-white'
                  }`}
                >
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex items-center gap-2">
                      <span className="text-lg font-black text-[#123C32]">
                        {pred.predicted_score.toFixed(1)}
                      </span>
                      <span className={`px-2 py-0.5 rounded-full text-[10px] font-bold border ${catStyle.badgeClass}`}>
                        {catStyle.category}
                      </span>
                      {index === 0 && (
                        <span className="px-2 py-0.5 rounded-full text-[10px] font-bold bg-[#123C32] text-white">
                          Terbaru
                        </span>
                      )}
                    </div>
                    <span className={`px-2 py-0.5 rounded-lg text-[10px] font-semibold border ${llmBadge.cls}`}>
                      {llmBadge.label}
                    </span>
                  </div>

                  <div className="flex flex-wrap items-center justify-between gap-2 text-[11px] text-[#526B60]">
                    <span className="inline-flex items-center gap-1">
                      <ClockIcon className="w-3 h-3" />
                      {formatDateTime(pred.created_at)}
                    </span>
                    <span>Target: {formatTargetDate(pred.prediction_date)}</span>
                  </div>

                  <div className="text-[10px] text-slate-500 flex items-center justify-between">
                    <span>Model: {pred.model_version}</span>
                    <span>
                      {(pred.linked_recommendations?.length || 0) > 0
                        ? `${pred.linked_recommendations?.length} rekomendasi terkait`
                        : 'Klik untuk detail'}
                    </span>
                  </div>
                </button>
              );
            })}
          </div>
        </div>

        {/* Right Detail View (7 cols) */}
        {selectedPrediction && selectedStyle && selectedLLMBadge && (
          <div className="lg:col-span-7 bg-white rounded-3xl border border-border p-6 shadow-soft-xs space-y-5">
            {/* Header Detail */}
            <div className="flex flex-wrap items-start justify-between gap-3 pb-4 border-b border-border">
              <div className="space-y-1">
                <div className="flex flex-wrap items-center gap-2">
                  <span className={`px-2.5 py-0.5 rounded-full text-[10px] font-bold border ${selectedStyle.badgeClass}`}>
                    {selectedStyle.category} ({selectedStyle.rangeLabel})
                  </span>
                  <span className="px-2.5 py-0.5 rounded-full text-[10px] font-bold bg-slate-100 text-slate-700 border border-slate-200">
                    {translatePredictionState(
                      selectedPrediction.prediction_state,
                      selectedPrediction.state_label
                    )}
                  </span>
                  <span className={`px-2.5 py-0.5 rounded-full text-[10px] font-bold border ${selectedLLMBadge.cls}`}>
                    {selectedLLMBadge.label}
                  </span>
                </div>
                <h3 className="text-xl font-black text-[#123C32] pt-1">
                  Skor Produktivitas: {selectedPrediction.predicted_score.toFixed(2)} / 100
                </h3>
                <p className="text-xs text-[#526B60]">
                  Dihitung: {formatDateTime(selectedPrediction.created_at)} · Target Tanggal:{' '}
                  {formatTargetDate(selectedPrediction.prediction_date)}
                </p>
              </div>

              <div className="text-right text-[11px] text-slate-500 space-y-0.5">
                <div className="font-semibold text-[#123C32]">{selectedPrediction.model_version}</div>
                {selectedPrediction.algorithm && <div>{selectedPrediction.algorithm}</div>}
              </div>
            </div>

            {/* Input / Feature Snapshot */}
            <div className="space-y-2">
              <span className="text-xs font-bold text-[#123C32] block">
                Snapshot Input Fitur Analisis
              </span>
              <div className="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
                <div className="p-3 rounded-xl bg-slate-50 border border-slate-200/70">
                  <span className="text-[10px] text-slate-500 block">Durasi Belajar</span>
                  <span className="text-xs font-bold text-[#123C32]">
                    {selectedPrediction.study_hours} jam
                  </span>
                </div>
                <div className="p-3 rounded-xl bg-slate-50 border border-slate-200/70">
                  <span className="text-[10px] text-slate-500 block">Durasi Tidur</span>
                  <span className="text-xs font-bold text-[#123C32]">
                    {selectedPrediction.sleep_hours !== undefined && selectedPrediction.sleep_hours !== null
                      ? `${selectedPrediction.sleep_hours} jam`
                      : 'Acuan rata-rata'}
                  </span>
                </div>
                <div className="p-3 rounded-xl bg-slate-50 border border-slate-200/70">
                  <span className="text-[10px] text-slate-500 block">Layar Ponsel</span>
                  <span className="text-xs font-bold text-[#123C32]">
                    {selectedPrediction.phone_usage_hours !== undefined &&
                    selectedPrediction.phone_usage_hours !== null
                      ? `${selectedPrediction.phone_usage_hours} jam`
                      : 'Acuan rata-rata'}
                  </span>
                </div>
                <div className="p-3 rounded-xl bg-slate-50 border border-slate-200/70">
                  <span className="text-[10px] text-slate-500 block">Tingkat Stres</span>
                  <span className="text-xs font-bold text-[#123C32]">
                    {selectedPrediction.stress_level !== undefined && selectedPrediction.stress_level !== null
                      ? `${selectedPrediction.stress_level} / 10`
                      : 'Acuan rata-rata'}
                  </span>
                </div>
              </div>
            </div>

            {/* Supporting & Inhibiting Factors */}
            {selectedPrediction.interpretation?.contributing_factors &&
              selectedPrediction.interpretation.contributing_factors.length > 0 && (
                <div className="space-y-2">
                  <span className="text-xs font-bold text-[#123C32] block">
                    Faktor Pendukung &amp; Penghambat Produktivitas
                  </span>
                  <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                    {selectedPrediction.interpretation.contributing_factors.map((f) => (
                      <div
                        key={f.feature}
                        className="p-3 rounded-2xl bg-slate-50/70 border border-slate-200/80 space-y-1"
                      >
                        <div className="flex items-center justify-between gap-2">
                          <span className="text-xs font-bold text-[#123C32]">{f.label}</span>
                          <span
                            className={`px-2 py-0.5 rounded-full text-[10px] font-bold ${
                              !f.is_recorded
                                ? 'bg-slate-200 text-slate-700'
                                : f.direction === 'positive'
                                ? 'bg-emerald-100 text-emerald-800'
                                : f.direction === 'negative'
                                ? 'bg-amber-100 text-amber-900'
                                : 'bg-slate-100 text-slate-700'
                            }`}
                          >
                            {!f.is_recorded
                              ? 'Acuan'
                              : f.impact_points > 0
                              ? `Pendukung (+${f.impact_points})`
                              : f.direction === 'negative'
                              ? `Penghambat (${f.impact_points})`
                              : 'Netral'}
                          </span>
                        </div>
                        <div className="text-xs font-semibold text-[#138F78]">{f.value_display}</div>
                        <p className="text-[11px] text-[#526B60] leading-snug">{f.summary}</p>
                      </div>
                    ))}
                  </div>
                </div>
              )}

            {/* LLM Interpretation & Retry Handling */}
            <div className="space-y-2.5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="text-xs font-bold text-[#123C32] flex items-center gap-1.5">
                  <SparklesIcon className="w-3.5 h-3.5 text-[#138F78]" />
                  Interpretasi &amp; Analisis Asisten AI (LLM)
                </span>
                {selectedPrediction.llm_model && (
                  <span className="text-[10px] text-slate-500">
                    Model LLM: {selectedPrediction.llm_model}
                    {selectedPrediction.llm_generated_at
                      ? ` · ${formatDateTime(selectedPrediction.llm_generated_at)}`
                      : ''}
                  </span>
                )}
              </div>

              {selectedPrediction.llm_status === 'completed' &&
              selectedPrediction.llm_interpretation ? (
                <div className="p-4 rounded-2xl bg-[#E8F5F1]/70 border border-emerald-200/70 text-xs text-[#123C32] leading-relaxed">
                  <MarkdownContent content={selectedPrediction.llm_interpretation} />
                </div>
              ) : (
                <div className="p-4 rounded-2xl bg-amber-50/80 border border-amber-200 space-y-2.5">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="text-xs font-bold text-amber-900">
                      {selectedPrediction.llm_status === 'failed'
                        ? 'Interpretasi AI Gagal Dihasilkan'
                        : 'Interpretasi AI Belum Tersedia'}
                    </span>
                    <Button
                      variant="primary"
                      size="sm"
                      onClick={() => onRetryLLM(selectedPrediction.id)}
                      disabled={retryingId === selectedPrediction.id}
                      className="text-xs font-bold"
                    >
                      <SparklesIcon
                        className={`w-3.5 h-3.5 mr-1.5 ${
                          retryingId === selectedPrediction.id ? 'animate-spin' : ''
                        }`}
                      />
                      {retryingId === selectedPrediction.id
                        ? 'Menghubungi AI...'
                        : 'Coba Ulang Interpretasi AI'}
                    </Button>
                  </div>
                  <p className="text-[11px] text-amber-900/90 leading-relaxed">
                    Hasil prediksi skor Machine Learning ({selectedPrediction.predicted_score.toFixed(1)}/100) tetap tersimpan aman di riwayat Anda.
                    {selectedPrediction.llm_error
                      ? ` Alasan: ${selectedPrediction.llm_error}`
                      : ' Tekan tombol di atas untuk membuat atau mengulang interpretasi AI.'}
                  </p>
                </div>
              )}
            </div>

            {/* Recommendations Tied to This Prediction */}
            <div className="space-y-2.5 pt-2 border-t border-slate-100">
              <span className="text-xs font-bold text-[#123C32] block">
                Rekomendasi dari Proses Analisis Ini
              </span>

              {selectedPrediction.linked_recommendations &&
              selectedPrediction.linked_recommendations.length > 0 ? (
                <div className="space-y-2.5">
                  {selectedPrediction.linked_recommendations.map((rec) => (
                    <div
                      key={rec.id}
                      className="p-3.5 rounded-2xl border border-border bg-slate-50/60 space-y-2"
                    >
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <div className="flex flex-wrap items-center gap-1.5">
                          <span className="px-2 py-0.5 rounded-full text-[10px] font-bold bg-emerald-100 text-[#123C32]">
                            {translatePriority(rec.priority)}
                          </span>
                          <span className="px-2 py-0.5 rounded-md text-[10px] font-semibold bg-white border border-border text-[#526B60]">
                            {translateCategory(rec.category)}
                          </span>
                        </div>
                        <span className="px-2.5 py-0.5 rounded-full text-[10px] font-bold bg-teal-100 text-teal-900 border border-teal-200">
                          {translateStatus(rec.status)}
                        </span>
                      </div>

                      <h4 className="text-xs font-bold text-[#123C32]">{rec.title}</h4>
                      <p className="text-[11px] text-[#526B60] leading-relaxed">{rec.message}</p>

                      {rec.status === 'pending' && (
                        <div className="flex flex-wrap items-center gap-2 pt-1">
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => onScheduleRec(rec)}
                            className="text-[11px] font-bold text-[#123C32] border-teal-300 bg-teal-50/50 hover:bg-teal-100/70"
                          >
                            <CalendarIcon className="w-3 h-3 mr-1 text-[#138F78]" />
                            Jadwalkan
                          </Button>
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => onUpdateRecStatus(rec.id, 'completed')}
                            className="text-[11px] font-bold text-emerald-800 border-emerald-300 hover:bg-emerald-50"
                          >
                            <CheckIcon className="w-3 h-3 mr-1 text-[#138F78]" />
                            Tandai Selesai
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => onUpdateRecStatus(rec.id, 'dismissed')}
                            className="text-[11px] font-semibold text-slate-500 hover:text-rose-700"
                          >
                            <CloseIcon className="w-3 h-3 mr-1" />
                            Abaikan
                          </Button>
                        </div>
                      )}
                    </div>
                  ))}
                </div>
              ) : selectedPrediction.llm_recommendations &&
                selectedPrediction.llm_recommendations.length > 0 ? (
                <div className="space-y-2">
                  {selectedPrediction.llm_recommendations.map((rec, i) => (
                    <div
                      key={i}
                      className="p-3 rounded-2xl border border-border bg-slate-50/60 space-y-1"
                    >
                      <div className="flex items-center justify-between gap-2">
                        <h4 className="text-xs font-bold text-[#123C32]">{rec.title}</h4>
                        <span className="text-[10px] font-bold px-2 py-0.5 rounded-full bg-emerald-100 text-[#123C32]">
                          {translatePriority(rec.priority)}
                        </span>
                      </div>
                      <p className="text-[11px] text-[#526B60]">{rec.message}</p>
                    </div>
                  ))}
                </div>
              ) : (
                <p className="text-xs text-[#526B60]">
                  {selectedPrediction.llm_status === 'completed'
                    ? 'Tidak ada saran tambahan yang terhubung ke analisis ini.'
                    : 'Rekomendasi AI untuk analisis ini akan muncul setelah interpretasi AI berhasil dibuat.'}
                </p>
              )}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
