import { useState, useEffect, useMemo, useCallback } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { toast } from 'sonner';
import { DashboardTemplate } from '../../components/templates';
import {
  Button,
  ChevronLeftIcon,
  ChevronRightIcon,
  ClockIcon,
  PlusIcon,
  CloseIcon,
  CalendarIcon,
  SparklesIcon,
  TrashIcon,
} from '../../components/atoms';
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogHeader,
  AlertDialogFooter,
  AlertDialogTitle,
  AlertDialogDescription,
  AlertDialogAction,
  AlertDialogCancel,
} from '../../components/ui/alert-dialog';
import { DigitalClockWidget } from './DigitalClockWidget';
import { productivityService } from '../../services/productivityService';
import type {
  UserProfile,
  TaskItem,
  CalendarEventDTO,
  CalendarEventType,
} from '../../types';
import { useAuth } from '../../hooks';
import {
  cn,
  translatePriority,
  JAKARTA_TIMEZONE,
  getJakartaDateString,
  getJakartaTimeString,
  formatJakartaLongDate,
} from '../../utils';

interface CalendarDisplayEvent {
  id: string;
  source: 'calendar' | 'task';
  title: string;
  description?: string;
  date: string; // YYYY-MM-DD in Asia/Jakarta
  startTime: string;
  endTime: string;
  timeRange: string;
  type: CalendarEventType;
  recommendationId?: string;
  rawCalendarEvent?: CalendarEventDTO;
}

function formatYMD(year: number, monthIndex: number, day: number): string {
  const d = new Date(Date.UTC(year, monthIndex, day, 12, 0, 0));
  const y = d.getUTCFullYear();
  const m = String(d.getUTCMonth() + 1).padStart(2, '0');
  const dayStr = String(d.getUTCDate()).padStart(2, '0');
  return `${y}-${m}-${dayStr}`;
}

function parseYearMonth(dateStr: string): { year: number; month: number } {
  const match = dateStr.match(/^(\d{4})-(\d{2})-(\d{2})$/);
  if (match) {
    return { year: Number(match[1]), month: Number(match[2]) - 1 };
  }
  const nowStr = getJakartaDateString();
  const [, y, m] = nowStr.split('-');
  return { year: Number(y), month: Number(m) - 1 };
}

export default function CalendarPage() {
  const { user } = useAuth();
  const [searchParams] = useSearchParams();
  const initialDateParam = searchParams.get('date');
  const isValidParamDate = !!(initialDateParam && /^\d{4}-\d{2}-\d{2}$/.test(initialDateParam));

  const displayUser: UserProfile = user
    ? {
        id: user.id,
        name: user.name,
        email: user.email,
        role: user.role,
        avatarText: user.name.slice(0, 2).toUpperCase(),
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

  const [todayStr] = useState(() => getJakartaDateString());
  const [selectedDateStr, setSelectedDateStr] = useState(() =>
    isValidParamDate && initialDateParam ? initialDateParam : getJakartaDateString()
  );
  const [viewMonth, setViewMonth] = useState<{ year: number; month: number }>(() =>
    parseYearMonth(isValidParamDate && initialDateParam ? initialDateParam : getJakartaDateString())
  );

  const [filterType, setFilterType] = useState<string>('all');
  const [calendarEvents, setCalendarEvents] = useState<CalendarEventDTO[]>([]);
  const [tasks, setTasks] = useState<TaskItem[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  // Add / Edit Modal State
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [editingEvent, setEditingEvent] = useState<CalendarEventDTO | null>(null);
  const [formTitle, setFormTitle] = useState('');
  const [formDescription, setFormDescription] = useState('');
  const [formDate, setFormDate] = useState(() => getJakartaDateString());
  const [formStartTime, setFormStartTime] = useState('09:00');
  const [formEndTime, setFormEndTime] = useState('10:30');
  const [formType, setFormType] = useState<CalendarEventType>('study');
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  // Delete Confirmation State
  const [deletingEvent, setDeletingEvent] = useState<CalendarDisplayEvent | null>(null);
  const [isDeleting, setIsDeleting] = useState(false);

  const daysOfWeek = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];
  const monthNames = [
    'Januari',
    'Februari',
    'Maret',
    'April',
    'Mei',
    'Juni',
    'Juli',
    'Agustus',
    'September',
    'Oktober',
    'November',
    'Desember',
  ];

  const { year, month } = viewMonth;

  // Compute grid date boundaries (including adjacent padding days)
  const gridMeta = useMemo(() => {
    const firstDayOfMonth = new Date(Date.UTC(year, month, 1, 12, 0, 0));
    const lastDayOfMonth = new Date(Date.UTC(year, month + 1, 0, 12, 0, 0));

    // Convert Sunday (0) .. Saturday (6) to Monday (0) .. Sunday (6)
    let startDayOfWeek = firstDayOfMonth.getUTCDay() - 1;
    if (startDayOfWeek === -1) startDayOfWeek = 6;

    const daysInMonth = lastDayOfMonth.getUTCDate();
    const cells: Array<{
      dayNumber: number;
      dateStr: string;
      isCurrentMonth: boolean;
    }> = [];

    for (let i = startDayOfWeek; i > 0; i--) {
      const d = new Date(Date.UTC(year, month, 1 - i, 12, 0, 0));
      cells.push({
        dayNumber: d.getUTCDate(),
        dateStr: formatYMD(year, month, 1 - i),
        isCurrentMonth: false,
      });
    }

    for (let d = 1; d <= daysInMonth; d++) {
      cells.push({
        dayNumber: d,
        dateStr: formatYMD(year, month, d),
        isCurrentMonth: true,
      });
    }

    const remaining = 7 - (cells.length % 7);
    if (remaining < 7) {
      for (let d = 1; d <= remaining; d++) {
        cells.push({
          dayNumber: d,
          dateStr: formatYMD(year, month + 1, d),
          isCurrentMonth: false,
        });
      }
    }

    return {
      cells,
      rangeStart: cells[0].dateStr,
      rangeEnd: cells[cells.length - 1].dateStr,
    };
  }, [year, month]);

  const fetchCalendarData = useCallback(async () => {
    try {
      setLoading(true);
      setErrorMessage(null);
      const [eventsRes, tasksRes] = await Promise.all([
        productivityService.listCalendarEvents({
          start_date: gridMeta.rangeStart,
          end_date: gridMeta.rangeEnd,
          tz: JAKARTA_TIMEZONE,
        }),
        productivityService.listTasks({ limit: 100 }),
      ]);
      setCalendarEvents(eventsRes);
      setTasks(tasksRes.tasks);
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Gagal memuat data kalender';
      setErrorMessage(msg);
    } finally {
      setLoading(false);
    }
  }, [gridMeta.rangeStart, gridMeta.rangeEnd]);

  useEffect(() => {
    let isMounted = true;
    Promise.all([
      productivityService.listCalendarEvents({
        start_date: gridMeta.rangeStart,
        end_date: gridMeta.rangeEnd,
        tz: JAKARTA_TIMEZONE,
      }),
      productivityService.listTasks({ limit: 100 }),
    ])
      .then(([eventsRes, tasksRes]) => {
        if (!isMounted) return;
        setCalendarEvents(eventsRes);
        setTasks(tasksRes.tasks);
        setErrorMessage(null);
      })
      .catch((err: unknown) => {
        if (!isMounted) return;
        const msg = err instanceof Error ? err.message : 'Gagal memuat data kalender';
        setErrorMessage(msg);
      })
      .finally(() => {
        if (isMounted) setLoading(false);
      });

    return () => {
      isMounted = false;
    };
  }, [gridMeta.rangeStart, gridMeta.rangeEnd]);

  // Combine persisted calendar events and real user task deadlines (NO mock/dummy fallback)
  const allEvents: CalendarDisplayEvent[] = useMemo(() => {
    const persisted: CalendarDisplayEvent[] = calendarEvents.map((evt) => ({
      id: evt.id,
      source: 'calendar' as const,
      title: evt.title,
      description: evt.description,
      date: evt.date,
      startTime: evt.start_time,
      endTime: evt.end_time,
      timeRange: evt.time_range,
      type: evt.event_type,
      recommendationId: evt.recommendation_id,
      rawCalendarEvent: evt,
    }));

    const taskDeadlines: CalendarDisplayEvent[] = tasks
      .filter((t) => Boolean(t.deadline) && t.status !== 'cancelled')
      .map((t) => {
        const deadlineDate = getJakartaDateString(t.deadline!);
        const deadlineTime = getJakartaTimeString(t.deadline!);
        return {
          id: `task_${t.id}`,
          source: 'task' as const,
          title: `Tenggat: ${t.title} (${translatePriority(t.priority || 'medium')})`,
          description: t.description,
          date: deadlineDate,
          startTime: deadlineTime,
          endTime: deadlineTime,
          timeRange: `Batas waktu ${deadlineTime} WIB`,
          type: 'deadline' as const,
        };
      })
      .filter((item) => Boolean(item.date));

    return [...persisted, ...taskDeadlines].sort((a, b) => {
      if (a.date !== b.date) return a.date.localeCompare(b.date);
      return a.startTime.localeCompare(b.startTime);
    });
  }, [calendarEvents, tasks]);

  const filteredEvents = useMemo(() => {
    if (filterType === 'all') return allEvents;
    return allEvents.filter((e) => e.type === filterType);
  }, [allEvents, filterType]);

  const eventCountByDate = useMemo(() => {
    const counts = new Map<string, number>();
    for (const evt of filteredEvents) {
      counts.set(evt.date, (counts.get(evt.date) || 0) + 1);
    }
    return counts;
  }, [filteredEvents]);

  const selectedDayEvents = useMemo(
    () => filteredEvents.filter((e) => e.date === selectedDateStr),
    [filteredEvents, selectedDateStr]
  );

  const handlePrevMonth = () => {
    setViewMonth((prev) => {
      if (prev.month === 0) return { year: prev.year - 1, month: 11 };
      return { year: prev.year, month: prev.month - 1 };
    });
  };

  const handleNextMonth = () => {
    setViewMonth((prev) => {
      if (prev.month === 11) return { year: prev.year + 1, month: 0 };
      return { year: prev.year, month: prev.month + 1 };
    });
  };

  const handleToday = () => {
    const jakartaToday = getJakartaDateString();
    setViewMonth(parseYearMonth(jakartaToday));
    setSelectedDateStr(jakartaToday);
  };

  const openCreateModal = () => {
    setEditingEvent(null);
    setFormTitle('');
    setFormDescription('');
    setFormDate(selectedDateStr);
    setFormStartTime('09:00');
    setFormEndTime('10:30');
    setFormType('study');
    setFormError(null);
    setIsModalOpen(true);
  };

  const openEditModal = (evt: CalendarDisplayEvent) => {
    if (!evt.rawCalendarEvent) return;
    const raw = evt.rawCalendarEvent;
    setEditingEvent(raw);
    setFormTitle(raw.title);
    setFormDescription(raw.description || '');
    setFormDate(raw.date);
    setFormStartTime(raw.start_time);
    setFormEndTime(raw.end_time);
    setFormType(raw.event_type);
    setFormError(null);
    setIsModalOpen(true);
  };

  const handleSaveEvent = async (e: React.FormEvent) => {
    e.preventDefault();
    setFormError(null);

    const trimmedTitle = formTitle.trim();
    if (!trimmedTitle) {
      setFormError('Judul agenda wajib diisi.');
      return;
    }
    if (!formDate) {
      setFormError('Tanggal agenda wajib dipilih.');
      return;
    }
    if (!formStartTime || !formEndTime) {
      setFormError('Jam mulai dan jam selesai wajib diisi.');
      return;
    }
    if (formEndTime <= formStartTime) {
      setFormError('Jam selesai harus lebih akhir daripada jam mulai.');
      return;
    }

    try {
      setSubmitting(true);
      const payload = {
        title: trimmedTitle,
        description: formDescription.trim() || undefined,
        event_type: formType,
        date: formDate,
        start_time: formStartTime,
        end_time: formEndTime,
        timezone: JAKARTA_TIMEZONE,
      };

      if (editingEvent) {
        await productivityService.updateCalendarEvent(editingEvent.id, payload);
        toast.success('Agenda berhasil diperbarui.');
      } else {
        await productivityService.createCalendarEvent(payload);
        toast.success('Agenda berhasil ditambahkan ke kalender.');
      }

      setSelectedDateStr(formDate);
      setViewMonth(parseYearMonth(formDate));
      setIsModalOpen(false);
      await fetchCalendarData();
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : 'Gagal menyimpan agenda';
      setFormError(msg);
    } finally {
      setSubmitting(false);
    }
  };

  const handleDeleteEvent = async () => {
    if (!deletingEvent || isDeleting) return;
    try {
      setIsDeleting(true);
      await productivityService.deleteCalendarEvent(deletingEvent.id);
      toast.success('Agenda berhasil dihapus.');
      setDeletingEvent(null);
      await fetchCalendarData();
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : 'Gagal menghapus agenda.');
    } finally {
      setIsDeleting(false);
    }
  };

  const getEventTypeLabel = (type: CalendarEventType) => {
    switch (type) {
      case 'deadline':
        return 'Tenggat';
      case 'lecture':
        return 'Kuliah';
      case 'study':
        return 'Belajar';
      case 'meeting':
        return 'Pertemuan';
      case 'recommendation':
        return 'Rekomendasi';
      default:
        return type;
    }
  };

  const getEventCardClass = (type: CalendarEventType) => {
    switch (type) {
      case 'deadline':
        return 'bg-rose-50/70 border-rose-200 text-rose-950';
      case 'lecture':
        return 'bg-blue-50/70 border-blue-200 text-blue-950';
      case 'meeting':
        return 'bg-amber-50/70 border-amber-200 text-amber-950';
      case 'recommendation':
        return 'bg-teal-50/80 border-teal-200 text-[#123C32]';
      case 'study':
      default:
        return 'bg-emerald-50/70 border-emerald-200 text-emerald-950';
    }
  };

  const getEventBadgeClass = (type: CalendarEventType) => {
    switch (type) {
      case 'deadline':
        return 'bg-rose-200/80 text-rose-900';
      case 'lecture':
        return 'bg-blue-200/80 text-blue-900';
      case 'meeting':
        return 'bg-amber-200/80 text-amber-900';
      case 'recommendation':
        return 'bg-teal-200/80 text-teal-950';
      case 'study':
      default:
        return 'bg-emerald-200/80 text-emerald-900';
    }
  };

  return (
    <DashboardTemplate role="user" currentUser={displayUser}>
      <div className="space-y-6">
        {/* Header with Real-Time WIB Digital Clock */}
        <div className="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
          <div>
            <h1 className="text-2xl font-bold tracking-tight text-[#123C32]">
              Kalender &amp; Jadwal Akademik
            </h1>
            <p className="text-xs text-text-secondary mt-1">
              Koordinasikan jadwal kuliah, tenggat tugas, sesi belajar, dan rekomendasi terjadwal Anda.
            </p>
          </div>

          <div className="flex flex-wrap items-center gap-3">
            <DigitalClockWidget />

            <div className="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                onClick={handleToday}
                className="text-xs font-semibold"
              >
                Hari Ini
              </Button>
              <Button
                variant="primary"
                size="sm"
                onClick={openCreateModal}
                className="text-xs font-bold gap-1.5 shadow-soft-xs"
              >
                <PlusIcon className="w-4 h-4" />
                <span>Tambah Agenda</span>
              </Button>
            </div>
          </div>
        </div>

        {errorMessage && (
          <div className="p-4 rounded-2xl bg-rose-50 border border-rose-200 text-xs font-semibold text-rose-800 flex items-center justify-between gap-2">
            <span>{errorMessage}</span>
            <Button
              variant="outline"
              size="sm"
              onClick={fetchCalendarData}
              className="text-[11px] font-bold text-rose-800 border-rose-300 hover:bg-rose-100"
            >
              Muat Ulang
            </Button>
          </div>
        )}

        {/* 2-Column Grid */}
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
          {/* Calendar Grid (8 cols) */}
          <div className="lg:col-span-8 bg-white rounded-3xl border border-border p-6 shadow-soft-xs space-y-4">
            {/* Month Navigation Bar */}
            <div className="flex items-center justify-between pb-3 border-b border-border">
              <div className="flex items-center gap-3">
                <h2 className="text-lg font-bold text-[#123C32]">
                  {monthNames[month]} {year}
                </h2>
              </div>
              <div className="flex items-center gap-1.5">
                <button
                  type="button"
                  onClick={handlePrevMonth}
                  className="p-1.5 rounded-xl border border-border hover:bg-surface-muted text-text-secondary transition-colors cursor-pointer"
                  aria-label="Bulan sebelumnya"
                >
                  <ChevronLeftIcon className="w-4 h-4" />
                </button>
                <button
                  type="button"
                  onClick={handleNextMonth}
                  className="p-1.5 rounded-xl border border-border hover:bg-surface-muted text-text-secondary transition-colors cursor-pointer"
                  aria-label="Bulan berikutnya"
                >
                  <ChevronRightIcon className="w-4 h-4" />
                </button>
              </div>
            </div>

            {/* Days of week header */}
            <div className="grid grid-cols-7 gap-1 text-center font-bold text-xs text-[#526B60] py-1">
              {daysOfWeek.map((day) => (
                <div key={day} className="py-1">
                  {day}
                </div>
              ))}
            </div>

            {/* Days Matrix */}
            <div className="grid grid-cols-7 gap-1.5">
              {gridMeta.cells.map((item) => {
                const isSelected = item.dateStr === selectedDateStr;
                const isToday = item.dateStr === todayStr;
                const count = eventCountByDate.get(item.dateStr) || 0;
                return (
                  <button
                    key={item.dateStr}
                    type="button"
                    onClick={() => {
                      setSelectedDateStr(item.dateStr);
                      if (!item.isCurrentMonth) {
                        setViewMonth(parseYearMonth(item.dateStr));
                      }
                    }}
                    className={cn(
                      'h-14 sm:h-16 p-1.5 rounded-2xl flex flex-col justify-between items-start transition-all text-left relative cursor-pointer border',
                      item.isCurrentMonth
                        ? 'bg-white hover:border-emerald-300'
                        : 'bg-slate-50/50 text-slate-400 opacity-60 border-transparent',
                      isSelected
                        ? 'border-[#138F78] ring-2 ring-[#138F78]/20 bg-emerald-50/40 shadow-soft-xs'
                        : 'border-border/60',
                      isToday && !isSelected && 'border-amber-300 bg-amber-50/30'
                    )}
                  >
                    <span
                      className={cn(
                        'text-xs font-semibold rounded-md px-1.5 py-0.5',
                        isSelected
                          ? 'bg-[#138F78] text-white'
                          : isToday
                          ? 'text-amber-800 font-bold'
                          : 'text-text-primary'
                      )}
                    >
                      {item.dayNumber}
                    </span>

                    {count > 0 && (
                      <div className="flex items-center gap-1 w-full pl-0.5 pb-0.5">
                        <span className="w-2 h-2 rounded-full bg-[#138F78] shrink-0" />
                        <span className="text-[10px] text-text-secondary hidden sm:inline truncate">
                          {count} agenda
                        </span>
                      </div>
                    )}
                  </button>
                );
              })}
            </div>
          </div>

          {/* Agenda & Selected Day Detail (4 cols) */}
          <div className="lg:col-span-4 space-y-6">
            <div className="bg-white rounded-3xl border border-border p-6 shadow-soft-xs space-y-4">
              <div className="flex items-center justify-between pb-2 border-b border-border gap-2">
                <div className="min-w-0">
                  <h3 className="text-sm font-bold text-[#123C32]">Jadwal Tanggal Ini</h3>
                  <span className="text-xs text-text-secondary block truncate">
                    {formatJakartaLongDate(selectedDateStr)}
                  </span>
                </div>
                <span className="text-[11px] font-bold text-[#138F78] bg-emerald-50 px-2.5 py-0.5 rounded-full border border-emerald-200 shrink-0">
                  {selectedDayEvents.length} agenda
                </span>
              </div>

              {/* Filter Pills */}
              <div className="flex items-center gap-1.5 flex-wrap">
                {[
                  { label: 'Semua', value: 'all' },
                  { label: 'Kuliah', value: 'lecture' },
                  { label: 'Tenggat', value: 'deadline' },
                  { label: 'Belajar', value: 'study' },
                  { label: 'Pertemuan', value: 'meeting' },
                  { label: 'Rekomendasi', value: 'recommendation' },
                ].map((pill) => (
                  <button
                    key={pill.value}
                    type="button"
                    onClick={() => setFilterType(pill.value)}
                    className={cn(
                      'px-2.5 py-1 rounded-lg text-[11px] font-semibold transition-all cursor-pointer',
                      filterType === pill.value
                        ? 'bg-[#123C32] text-white shadow-soft-xs'
                        : 'bg-surface-muted text-text-secondary hover:text-text-primary'
                    )}
                  >
                    {pill.label}
                  </button>
                ))}
              </div>

              {/* Event List */}
              {loading ? (
                <div className="py-8 text-center text-xs text-text-muted animate-pulse">
                  Memuat agenda kalender...
                </div>
              ) : selectedDayEvents.length === 0 ? (
                <div className="py-8 px-4 text-center space-y-2.5 bg-surface-muted/30 rounded-2xl border border-dashed border-border">
                  <div className="w-10 h-10 rounded-xl bg-emerald-50 text-primary flex items-center justify-center mx-auto">
                    <CalendarIcon className="w-5 h-5" />
                  </div>
                  <p className="text-xs font-semibold text-text-primary">
                    {filterType === 'all'
                      ? 'Belum ada agenda pada tanggal ini'
                      : 'Tidak ada agenda untuk kategori ini'}
                  </p>
                  <p className="text-[11px] text-text-secondary max-w-[240px] mx-auto leading-relaxed">
                    {filterType === 'all'
                      ? 'Tambahkan jadwal kuliah, sesi belajar, atau jadwalkan rekomendasi dari halaman Rekomendasi.'
                      : 'Pilih filter "Semua" atau tambahkan agenda baru pada tanggal ini.'}
                  </p>
                  <div className="pt-1 flex items-center justify-center gap-2">
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      onClick={openCreateModal}
                      className="text-[11px] font-bold"
                    >
                      + Tambah Agenda
                    </Button>
                  </div>
                </div>
              ) : (
                <div className="space-y-2.5">
                  {selectedDayEvents.map((evt) => (
                    <div
                      key={evt.id}
                      className={cn(
                        'p-3.5 rounded-2xl border transition-all space-y-2',
                        getEventCardClass(evt.type)
                      )}
                    >
                      <div className="flex items-center justify-between gap-2">
                        <div className="flex items-center gap-1.5 flex-wrap">
                          <span
                            className={cn(
                              'text-[10px] font-bold uppercase tracking-wider px-2 py-0.5 rounded-full',
                              getEventBadgeClass(evt.type)
                            )}
                          >
                            {getEventTypeLabel(evt.type)}
                          </span>
                          {evt.recommendationId && (
                            <span className="inline-flex items-center gap-1 text-[10px] font-semibold px-2 py-0.5 rounded-full bg-white/80 text-[#123C32] border border-teal-200">
                              <SparklesIcon className="w-3 h-3 text-[#138F78]" />
                              Dari Rekomendasi
                            </span>
                          )}
                        </div>
                        <div className="flex items-center gap-1 text-[11px] font-medium text-text-secondary shrink-0">
                          <ClockIcon className="w-3.5 h-3.5" />
                          <span>{evt.timeRange}</span>
                        </div>
                      </div>

                      <div className="space-y-1">
                        <h4 className="text-xs font-bold leading-snug">{evt.title}</h4>
                        {evt.description && (
                          <p className="text-[11px] text-text-secondary leading-relaxed line-clamp-2">
                            {evt.description}
                          </p>
                        )}
                      </div>

                      <div className="flex items-center justify-between pt-1.5 border-t border-black/5 text-[11px]">
                        {evt.source === 'calendar' ? (
                          <>
                            {evt.recommendationId ? (
                              <Link
                                to="/recommendations"
                                className="font-semibold text-[#138F78] hover:underline"
                              >
                                Lihat Rekomendasi
                              </Link>
                            ) : (
                              <span className="text-[10px] text-text-secondary">Agenda Terjadwal</span>
                            )}
                            <div className="flex items-center gap-2">
                              <button
                                type="button"
                                onClick={() => openEditModal(evt)}
                                className="font-semibold text-[#123C32] hover:text-[#138F78] px-2 py-0.5 rounded-lg hover:bg-white/70 transition-colors cursor-pointer"
                              >
                                Ubah
                              </button>
                              <button
                                type="button"
                                onClick={() => setDeletingEvent(evt)}
                                className="font-semibold text-rose-700 hover:text-rose-800 px-2 py-0.5 rounded-lg hover:bg-rose-100/70 transition-colors cursor-pointer"
                              >
                                Hapus
                              </button>
                            </div>
                          </>
                        ) : (
                          <>
                            <span className="text-[10px] text-rose-800/80 font-medium">
                              Tenggat Tugas
                            </span>
                            <Link
                              to="/tasks"
                              className="font-semibold text-rose-800 hover:underline"
                            >
                              Kelola di Tugas
                            </Link>
                          </>
                        )}
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>

            {/* Quick Helper Card */}
            <div className="p-5 rounded-3xl bg-gradient-to-br from-emerald-50 to-teal-50/40 border border-emerald-200/60 space-y-2.5">
              <span className="text-xs font-bold text-[#123C32] block">
                Integrasi Rekomendasi &amp; Tugas
              </span>
              <p className="text-[11px] text-[#526B60] leading-relaxed">
                Jadwalkan saran produktivitas dari menu Rekomendasi agar muncul di kalender Anda sesuai tanggal dan jam pilihan.
              </p>
              <Link
                to="/recommendations"
                className="inline-flex items-center gap-1.5 text-[11px] font-bold text-[#138F78] hover:text-[#123C32]"
              >
                <SparklesIcon className="w-3.5 h-3.5" />
                <span>Buka Rekomendasi Produktivitas</span>
              </Link>
            </div>
          </div>
        </div>

        {/* Create / Edit Agenda Modal */}
        {isModalOpen && (
          <div className="fixed inset-0 z-50 bg-slate-900/40 backdrop-blur-xs flex items-center justify-center p-4">
            <div className="bg-white rounded-3xl border border-border max-w-md w-full p-6 shadow-soft-lg space-y-4 animate-scaleUp">
              <div className="flex items-center justify-between">
                <h3 className="text-base font-bold text-[#123C32]">
                  {editingEvent ? 'Ubah Agenda Kalender' : 'Jadwalkan Agenda Akademik'}
                </h3>
                <button
                  type="button"
                  onClick={() => setIsModalOpen(false)}
                  className="p-1 rounded-lg text-text-secondary hover:text-text-primary hover:bg-surface-muted cursor-pointer"
                  aria-label="Tutup modal agenda"
                >
                  <CloseIcon className="w-5 h-5" />
                </button>
              </div>

              <form onSubmit={handleSaveEvent} className="space-y-3.5">
                {formError && (
                  <div className="p-3 rounded-xl bg-rose-50 border border-rose-200 text-xs font-semibold text-rose-800">
                    {formError}
                  </div>
                )}

                <div>
                  <label className="text-xs font-bold text-text-primary block mb-1">
                    Judul Agenda *
                  </label>
                  <input
                    type="text"
                    required
                    placeholder="Contoh: Kuliah Sistem Terdistribusi, Sesi Belajar Algoritma"
                    value={formTitle}
                    onChange={(e) => setFormTitle(e.target.value)}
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
                      value={formDate}
                      onChange={(e) => setFormDate(e.target.value)}
                      className="w-full h-10 px-3 rounded-xl border border-border text-xs focus:ring-2 focus:ring-[#138F78]/20 focus:outline-none"
                    />
                  </div>

                  <div>
                    <label className="text-xs font-bold text-text-primary block mb-1">
                      Kategori
                    </label>
                    <select
                      value={formType}
                      onChange={(e) => setFormType(e.target.value as CalendarEventType)}
                      className="w-full h-10 px-3 rounded-xl border border-border text-xs focus:ring-2 focus:ring-[#138F78]/20 focus:outline-none bg-white"
                    >
                      <option value="lecture">Kuliah / Kelas</option>
                      <option value="study">Sesi Belajar</option>
                      <option value="deadline">Tenggat Tugas</option>
                      <option value="meeting">Pertemuan / Diskusi</option>
                      {editingEvent?.event_type === 'recommendation' && (
                        <option value="recommendation">Rekomendasi Terjadwal</option>
                      )}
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
                      value={formStartTime}
                      onChange={(e) => setFormStartTime(e.target.value)}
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
                      value={formEndTime}
                      onChange={(e) => setFormEndTime(e.target.value)}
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
                    placeholder="Tambahkan detail ruangan, topik, atau target belajar..."
                    value={formDescription}
                    onChange={(e) => setFormDescription(e.target.value)}
                    className="w-full p-3 rounded-xl border border-border text-xs focus:ring-2 focus:ring-[#138F78]/20 focus:outline-none resize-none"
                  />
                </div>

                <div className="flex items-center justify-end gap-2 pt-2">
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={() => setIsModalOpen(false)}
                    disabled={submitting}
                    className="text-xs"
                  >
                    Batal
                  </Button>
                  <Button
                    type="submit"
                    variant="primary"
                    size="sm"
                    disabled={submitting}
                    className="text-xs font-bold shadow-soft-xs"
                  >
                    {submitting
                      ? 'Menyimpan...'
                      : editingEvent
                      ? 'Simpan Perubahan'
                      : 'Simpan Agenda'}
                  </Button>
                </div>
              </form>
            </div>
          </div>
        )}

        {/* Delete Agenda Confirmation Dialog */}
        <AlertDialog
          open={!!deletingEvent}
          onOpenChange={(open) => {
            if (!open && !isDeleting) {
              setDeletingEvent(null);
            }
          }}
        >
          <AlertDialogContent>
            <AlertDialogHeader>
              <div className="w-12 h-12 rounded-full bg-red-100 text-red-600 flex items-center justify-center mx-auto mb-1">
                <TrashIcon className="w-6 h-6" />
              </div>
              <AlertDialogTitle className="text-center">Hapus Agenda?</AlertDialogTitle>
              <AlertDialogDescription className="text-center">
                Agenda <strong className="text-text-primary">"{deletingEvent?.title}"</strong> akan dihapus dari kalender Anda.
              </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter className="sm:justify-center">
              <AlertDialogCancel disabled={isDeleting}>Batal</AlertDialogCancel>
              <AlertDialogAction
                onClick={(e) => {
                  e.preventDefault();
                  handleDeleteEvent();
                }}
                disabled={isDeleting}
                className="bg-red-600 hover:bg-red-700"
              >
                {isDeleting ? 'Menghapus...' : 'Hapus'}
              </AlertDialogAction>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      </div>
    </DashboardTemplate>
  );
}
