import { memo, useEffect, useState } from 'react';
import { ClockIcon } from '../../components/atoms';
import { JAKARTA_TIMEZONE, ID_LOCALE } from '../../utils';

interface ClockSnapshot {
  timeText: string;
  dateText: string;
}

function formatJakartaSnapshot(now: Date): ClockSnapshot {
  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone: JAKARTA_TIMEZONE,
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hourCycle: 'h23',
  }).formatToParts(now);

  const partMap: Record<string, string> = {};
  for (const p of parts) {
    if (p.type !== 'literal') {
      partMap[p.type] = p.value;
    }
  }

  const hh = partMap.hour === '24' ? '00' : partMap.hour || '00';
  const mm = partMap.minute || '00';
  const ss = partMap.second || '00';

  const dateText = new Intl.DateTimeFormat(ID_LOCALE, {
    timeZone: JAKARTA_TIMEZONE,
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  }).format(now);

  return {
    timeText: `${hh}:${mm}:${ss}`,
    dateText,
  };
}

/**
 * Isolated real-time digital clock widget (24-hour Asia/Jakarta WIB).
 * Memoized with local state so per-second ticks never re-render parent calendar views.
 */
export const DigitalClockWidget = memo(function DigitalClockWidget() {
  const [snapshot, setSnapshot] = useState<ClockSnapshot>(() => formatJakartaSnapshot(new Date()));

  useEffect(() => {
    const intervalId = window.setInterval(() => {
      setSnapshot(formatJakartaSnapshot(new Date()));
    }, 1000);

    return () => {
      window.clearInterval(intervalId);
    };
  }, []);

  return (
    <div
      className="inline-flex items-center gap-3 px-3.5 py-2 rounded-2xl bg-white border border-border shadow-soft-sm"
      aria-label="Jam digital waktu Indonesia Barat"
    >
      <div className="w-8 h-8 rounded-xl bg-emerald-50 text-[#138F78] flex items-center justify-center shrink-0">
        <ClockIcon className="w-4 h-4" />
      </div>
      <div className="leading-tight min-w-0">
        <div className="flex items-baseline gap-1.5">
          <time
            dateTime={snapshot.timeText}
            className="text-sm sm:text-base font-bold tracking-tight text-[#123C32] tabular-nums"
          >
            {snapshot.timeText}
          </time>
          <span className="text-[10px] font-bold uppercase tracking-wider px-1.5 py-0.5 rounded-md bg-emerald-50 text-[#138F78] border border-emerald-200/70">
            WIB
          </span>
        </div>
        <p className="text-[11px] font-medium text-text-secondary truncate">
          {snapshot.dateText}
        </p>
      </div>
    </div>
  );
});
