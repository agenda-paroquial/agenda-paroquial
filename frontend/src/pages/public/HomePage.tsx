import React, { useState, useEffect } from 'react';
import {
  Calendar as CalendarIcon,
  List,
  Search,
  Filter,
  Church,
  Users,
  Tag,
  MapPin,
  Clock,
  Sparkles,
  ChevronRight,
  ExternalLink,
} from 'lucide-react';
import { format, parseISO } from 'date-fns';
import { ptBR } from 'date-fns/locale';
import { api } from '../../services/api';
import { Event, Community, Pastoral, EventType, Parish } from '../../types';
import { MonthCalendar } from '../../components/calendar/MonthCalendar';
import { EventDetailModal } from '../../components/calendar/EventDetailModal';

export const HomePage: React.FC = () => {
  const [parish, setParish] = useState<Parish | null>(null);
  const [events, setEvents] = useState<Event[]>([]);
  const [communities, setCommunities] = useState<Community[]>([]);
  const [pastorals, setPastorals] = useState<Pastoral[]>([]);
  const [eventTypes, setEventTypes] = useState<EventType[]>([]);

  // Filter states
  const [selectedCommunity, setSelectedCommunity] = useState<string>('');
  const [selectedPastoral, setSelectedPastoral] = useState<string>('');
  const [selectedType, setSelectedType] = useState<string>('');
  const [searchQuery, setSearchQuery] = useState<string>('');
  const [viewMode, setViewMode] = useState<'calendar' | 'list'>('calendar');

  // Modal
  const [selectedEvent, setSelectedEvent] = useState<Event | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    async function loadInitialData() {
      try {
        const [p, comms, pasts, types] = await Promise.all([
          api.getParish().catch(() => null),
          api.getCommunities().catch(() => []),
          api.getPastorals().catch(() => []),
          api.getEventTypes().catch(() => []),
        ]);
        setParish(p);
        setCommunities(comms);
        setPastorals(pasts);
        setEventTypes(types);
      } finally {
        setLoading(false);
      }
    }
    loadInitialData();
  }, []);

  useEffect(() => {
    async function fetchEvents() {
      try {
        const data = await api.getPublicEvents({
          community_id: selectedCommunity || undefined,
          pastoral_id: selectedPastoral || undefined,
          event_type_id: selectedType || undefined,
          search: searchQuery || undefined,
        });
        setEvents(data);
      } catch (err) {
        console.error('Erro ao carregar eventos:', err);
      }
    }
    fetchEvents();
  }, [selectedCommunity, selectedPastoral, selectedType, searchQuery]);

  return (
    <div className="space-y-8">
      {/* Hero Banner */}
      <section className="relative rounded-3xl overflow-hidden bg-slate-900 text-white shadow-xl min-h-[280px] sm:min-h-[320px] flex items-center">
        {parish?.main_photo_url ? (
          <img
            src={parish.main_photo_url}
            alt={parish.name}
            className="absolute inset-0 w-full h-full object-cover opacity-25 filter blur-[0.5px]"
          />
        ) : (
          <div className="absolute inset-0 bg-gradient-to-r from-slate-950 via-slate-900 to-slate-950 opacity-90"></div>
        )}
        <div className="absolute inset-0 bg-gradient-to-t from-slate-950/90 via-slate-900/60 to-transparent"></div>

        <div className="relative z-10 max-w-4xl mx-auto px-6 py-12 text-center sm:text-left sm:flex items-center justify-between gap-8 w-full">
          <div>
            <div className="inline-flex items-center gap-2 bg-gold-500/20 text-gold-400 border border-gold-400/30 px-3 py-1 rounded-full text-xs font-semibold mb-4 backdrop-blur-md">
              <Sparkles className="w-3.5 h-3.5" />
              <span>Agenda Oficial da Paróquia e Comunidades</span>
            </div>
            <h1 className="text-3xl sm:text-5xl font-extrabold tracking-tight text-white mb-3">
              {parish?.name || 'Paróquia São José Operário'}
            </h1>
            <p className="text-sm sm:text-base text-slate-300 max-w-xl leading-relaxed">
              {parish?.description ||
                'Acompanhe missas, reuniões de pastorais, quermesses, noites gastronômicas e celebrações litúrgicas de nossa comunidade.'}
            </p>
            {parish?.pastor_name && (
              <span className="block mt-3 text-xs text-gold-300 font-medium">
                Pároco: {parish.pastor_name}
              </span>
            )}
          </div>

          <div className="hidden lg:flex flex-col gap-2 shrink-0 bg-slate-800/80 backdrop-blur-md p-4 rounded-2xl border border-slate-700/60 text-xs text-slate-300 w-64">
            <span className="font-semibold text-white uppercase text-[11px] tracking-wider mb-1">
              Comunidades Vinculadas
            </span>
            {communities.map((c) => (
              <div key={c.id} className="flex items-center gap-2 truncate">
                <Church className="w-3.5 h-3.5 text-gold-400 shrink-0" />
                <span className="truncate">{c.name}</span>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* Filter and View Controls Bar */}
      <section className="bg-white p-5 rounded-2xl shadow-sm border border-slate-200 space-y-4">
        <div className="flex flex-col md:flex-row gap-3 items-center justify-between">
          {/* Search Box */}
          <div className="relative w-full md:w-80">
            <Search className="w-4 h-4 text-slate-400 absolute left-3.5 top-1/2 -translate-y-1/2" />
            <input
              type="text"
              placeholder="Pesquisar por título ou descrição..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              className="w-full pl-9 pr-3.5 py-2 text-xs rounded-xl border border-slate-200 focus:outline-none focus:ring-2 focus:ring-gold-500 transition"
            />
          </div>

          {/* View Toggle */}
          <div className="flex items-center gap-1 bg-slate-100 p-1 rounded-xl w-full md:w-auto justify-center">
            <button
              onClick={() => setViewMode('calendar')}
              className={`flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg text-xs font-semibold transition ${
                viewMode === 'calendar'
                  ? 'bg-white text-slate-900 shadow-sm'
                  : 'text-slate-600 hover:text-slate-900'
              }`}
            >
              <CalendarIcon className="w-3.5 h-3.5" />
              Calendário Mensal
            </button>
            <button
              onClick={() => setViewMode('list')}
              className={`flex items-center gap-1.5 px-3.5 py-1.5 rounded-lg text-xs font-semibold transition ${
                viewMode === 'list'
                  ? 'bg-white text-slate-900 shadow-sm'
                  : 'text-slate-600 hover:text-slate-900'
              }`}
            >
              <List className="w-3.5 h-3.5" />
              Lista de Eventos ({events.length})
            </button>
          </div>
        </div>

        {/* Dropdown Filters */}
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 pt-2 border-t border-slate-100">
          <div>
            <label className="text-[11px] font-semibold text-slate-500 uppercase tracking-wider block mb-1">
              Comunidade / Igreja
            </label>
            <select
              value={selectedCommunity}
              onChange={(e) => setSelectedCommunity(e.target.value)}
              className="w-full text-xs rounded-xl border border-slate-200 p-2 focus:outline-none focus:ring-2 focus:ring-gold-500 bg-white"
            >
              <option value="">Todas as Comunidades</option>
              {communities.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
          </div>

          <div>
            <label className="text-[11px] font-semibold text-slate-500 uppercase tracking-wider block mb-1">
              Pastoral Responsável
            </label>
            <select
              value={selectedPastoral}
              onChange={(e) => setSelectedPastoral(e.target.value)}
              className="w-full text-xs rounded-xl border border-slate-200 p-2 focus:outline-none focus:ring-2 focus:ring-gold-500 bg-white"
            >
              <option value="">Todas as Pastorais</option>
              {pastorals.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </select>
          </div>

          <div>
            <label className="text-[11px] font-semibold text-slate-500 uppercase tracking-wider block mb-1">
              Tipo de Evento
            </label>
            <select
              value={selectedType}
              onChange={(e) => setSelectedType(e.target.value)}
              className="w-full text-xs rounded-xl border border-slate-200 p-2 focus:outline-none focus:ring-2 focus:ring-gold-500 bg-white"
            >
              <option value="">Todos os Tipos</option>
              {eventTypes.map((t) => (
                <option key={t.id} value={t.id}>
                  {t.name}
                </option>
              ))}
            </select>
          </div>
        </div>
      </section>

      {/* Main Content View: Calendar or Cards List */}
      {viewMode === 'calendar' ? (
        <MonthCalendar events={events} onSelectEvent={(ev) => setSelectedEvent(ev)} />
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {events.length === 0 ? (
            <div className="col-span-full py-16 text-center bg-white rounded-2xl border border-slate-200 text-slate-500">
              <CalendarIcon className="w-12 h-12 mx-auto text-slate-300 mb-3" />
              <p className="text-base font-semibold text-slate-700">Nenhum evento público encontrado</p>
              <p className="text-xs text-slate-400 mt-1">
                Tente ajustar os filtros por comunidade ou tipo de evento.
              </p>
            </div>
          ) : (
            events.map((ev) => (
              <div
                key={ev.id}
                onClick={() => setSelectedEvent(ev)}
                className="bg-white rounded-2xl shadow-sm border border-slate-200 overflow-hidden hover:shadow-md hover:border-gold-300 transition cursor-pointer flex flex-col group"
              >
                {ev.main_poster_url && (
                  <div className="h-44 w-full overflow-hidden relative">
                    <img
                      src={ev.main_poster_url}
                      alt={ev.title}
                      className="w-full h-full object-cover group-hover:scale-105 transition duration-500"
                    />
                    <div className="absolute top-3 left-3 bg-slate-900/80 backdrop-blur-md text-white text-[11px] font-bold px-2.5 py-1 rounded-full uppercase">
                      {ev.event_type_name}
                    </div>
                  </div>
                )}
                <div className="p-5 flex-1 flex flex-col justify-between">
                  <div>
                    {!ev.main_poster_url && (
                      <span className="inline-block bg-slate-100 text-slate-700 text-[10px] font-bold px-2.5 py-0.5 rounded-full uppercase mb-2">
                        {ev.event_type_name}
                      </span>
                    )}
                    <h3 className="font-bold text-base text-slate-900 group-hover:text-gold-600 transition leading-snug mb-2">
                      {ev.title}
                    </h3>
                    <p className="text-xs text-slate-600 line-clamp-2 mb-4 leading-relaxed">
                      {ev.description || 'Confira os detalhes deste evento paroquial.'}
                    </p>
                  </div>

                  <div className="space-y-1.5 pt-3 border-t border-slate-100 text-xs text-slate-600">
                    <div className="flex items-center gap-2">
                      <Clock className="w-3.5 h-3.5 text-gold-500 shrink-0" />
                      <span>
                        {format(parseISO(ev.start_date), "dd 'de' MMMM, HH:mm", { locale: ptBR })}
                      </span>
                    </div>
                    <div className="flex items-center gap-2">
                      <MapPin className="w-3.5 h-3.5 text-blue-500 shrink-0" />
                      <span className="truncate">{ev.community_name}</span>
                    </div>
                  </div>
                </div>
              </div>
            ))
          )}
        </div>
      )}

      {/* Detail Modal */}
      <EventDetailModal event={selectedEvent} onClose={() => setSelectedEvent(null)} />
    </div>
  );
};

