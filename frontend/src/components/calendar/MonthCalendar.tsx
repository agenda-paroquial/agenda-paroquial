import React, { useState } from 'react';
import {
  format,
  addMonths,
  subMonths,
  startOfMonth,
  endOfMonth,
  startOfWeek,
  endOfWeek,
  isSameMonth,
  isSameDay,
  addDays,
  parseISO,
} from 'date-fns';
import { ptBR } from 'date-fns/locale';
import { ChevronLeft, ChevronRight, Clock, MapPin, Tag } from 'lucide-react';
import { Event } from '../../types';

interface MonthCalendarProps {
  events: Event[];
  onSelectEvent: (event: Event) => void;
}

export const MonthCalendar: React.FC<MonthCalendarProps> = ({ events, onSelectEvent }) => {
  const [currentMonth, setCurrentMonth] = useState(new Date());

  const prevMonth = () => setCurrentMonth(subMonths(currentMonth, 1));
  const nextMonth = () => setCurrentMonth(addMonths(currentMonth, 1));
  const today = () => setCurrentMonth(new Date());

  const monthStart = startOfMonth(currentMonth);
  const monthEnd = endOfMonth(monthStart);
  const startDate = startOfWeek(monthStart, { weekStartsOn: 0 }); // Sunday
  const endDate = endOfWeek(monthEnd, { weekStartsOn: 0 });

  const dateFormat = 'd';
  const rows = [];
  let days = [];
  let day = startDate;

  // Map events by date string (YYYY-MM-DD)
  const eventsByDate = new Map<string, Event[]>();
  events.forEach((ev) => {
    try {
      const dStr = format(parseISO(ev.start_date), 'yyyy-MM-dd');
      const list = eventsByDate.get(dStr) || [];
      list.push(ev);
      eventsByDate.set(dStr, list);
    } catch (_) {}
  });

  const getEventTypeColor = (typeName?: string) => {
    switch (typeName?.toLowerCase()) {
      case 'missa':
      case 'celebração':
        return 'bg-blue-100 text-blue-800 border-blue-200';
      case 'reunião':
        return 'bg-emerald-100 text-emerald-800 border-emerald-200';
      case 'festa':
      case 'quermesse':
      case 'noite da pizza':
      case 'noite do pastel':
      case 'almoço beneficente':
        return 'bg-amber-100 text-amber-900 border-amber-200 font-semibold';
      case 'catequese':
      case 'formação':
        return 'bg-purple-100 text-purple-800 border-purple-200';
      default:
        return 'bg-slate-100 text-slate-800 border-slate-200';
    }
  };

  while (day <= endDate) {
    for (let i = 0; i < 7; i++) {
      const formattedDate = format(day, dateFormat);
      const cloneDay = day;
      const dateKey = format(cloneDay, 'yyyy-MM-dd');
      const dayEvents = eventsByDate.get(dateKey) || [];
      const isCurrentMonth = isSameMonth(day, monthStart);
      const isToday = isSameDay(day, new Date());

      days.push(
        <div
          key={day.toString()}
          className={`min-h-[110px] border-b border-r border-slate-200 p-1.5 transition flex flex-col ${
            !isCurrentMonth ? 'bg-slate-50/60 text-slate-400' : 'bg-white'
          } ${isToday ? 'bg-amber-50/40 ring-1 ring-inset ring-gold-400' : ''}`}
        >
          <div className="flex items-center justify-between mb-1">
            <span
              className={`text-xs font-semibold px-1.5 py-0.5 rounded-full ${
                isToday ? 'bg-gold-500 text-slate-950 font-bold' : isCurrentMonth ? 'text-slate-700' : 'text-slate-400'
              }`}
            >
              {formattedDate}
            </span>
            {dayEvents.length > 0 && (
              <span className="text-[10px] text-slate-400 font-medium">
                {dayEvents.length} {dayEvents.length === 1 ? 'evento' : 'eventos'}
              </span>
            )}
          </div>

          <div className="flex-1 space-y-1 overflow-y-auto max-h-[85px] scrollbar-thin">
            {dayEvents.map((ev) => (
              <button
                key={ev.id}
                onClick={() => onSelectEvent(ev)}
                className={`w-full text-left text-[11px] p-1 rounded border leading-tight truncate transition hover:shadow-sm hover:scale-[1.01] block ${getEventTypeColor(
                  ev.event_type_name
                )}`}
              >
                <span className="font-semibold block truncate">{ev.title}</span>
                <span className="text-[10px] opacity-80 flex items-center gap-1 mt-0.5">
                  <Clock className="w-2.5 h-2.5 shrink-0" />
                  {format(parseISO(ev.start_date), 'HH:mm')}
                </span>
              </button>
            ))}
          </div>
        </div>
      );
      day = addDays(day, 1);
    }
    rows.push(
      <div key={day.toString()} className="grid grid-cols-7">
        {days}
      </div>
    );
    days = [];
  }

  return (
    <div className="bg-white rounded-2xl shadow-sm border border-slate-200 overflow-hidden">
      {/* Month Navigation Header */}
      <div className="px-6 py-4 bg-slate-900 text-white flex items-center justify-between">
        <div className="flex items-center gap-3">
          <h2 className="text-xl font-bold tracking-tight capitalize">
            {format(currentMonth, 'MMMM yyyy', { locale: ptBR })}
          </h2>
          <button
            onClick={today}
            className="text-xs bg-slate-800 hover:bg-slate-700 text-gold-400 border border-slate-700 px-2.5 py-1 rounded-md font-medium transition"
          >
            Hoje
          </button>
        </div>

        <div className="flex items-center gap-1">
          <button
            onClick={prevMonth}
            className="p-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 transition"
            title="Mês anterior"
          >
            <ChevronLeft className="w-5 h-5" />
          </button>
          <button
            onClick={nextMonth}
            className="p-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 transition"
            title="Próximo mês"
          >
            <ChevronRight className="w-5 h-5" />
          </button>
        </div>
      </div>

      {/* Week Day Labels */}
      <div className="grid grid-cols-7 bg-slate-100 border-b border-slate-200 text-center text-xs font-semibold text-slate-600 py-2.5">
        <div>Dom</div>
        <div>Seg</div>
        <div>Ter</div>
        <div>Qua</div>
        <div>Qui</div>
        <div>Sex</div>
        <div>Sáb</div>
      </div>

      {/* Calendar Grid */}
      <div className="border-l border-t border-slate-200">{rows}</div>
    </div>
  );
};

