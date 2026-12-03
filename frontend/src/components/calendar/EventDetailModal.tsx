import React, { useState } from 'react';
import { format, parseISO } from 'date-fns';
import { ptBR } from 'date-fns/locale';
import {
  X,
  Calendar,
  Clock,
  MapPin,
  Users,
  ExternalLink,
  Download,
  Share2,
  Instagram,
  Facebook,
  Navigation,
} from 'lucide-react';
import { Event } from '../../types';
import { api } from '../../services/api';
import { useToast } from '../../contexts/ToastContext';

interface EventDetailModalProps {
  event: Event | null;
  onClose: () => void;
}

export const EventDetailModal: React.FC<EventDetailModalProps> = ({ event, onClose }) => {
  const { showToast } = useToast();
  const [loadingGCal, setLoadingGCal] = useState(false);

  if (!event) return null;

  const startDate = parseISO(event.start_date);
  const endDate = parseISO(event.end_date);

  const handleAddToGoogleCalendar = async () => {
    setLoadingGCal(true);
    try {
      const res = await api.getGoogleCalendarURL(event.id);
      window.open(res.google_calendar_url, '_blank');
      showToast('Abrindo Google Agenda com evento preenchido!', 'success');
    } catch (err: any) {
      showToast('Erro ao gerar link do Google Agenda: ' + err.message, 'error');
    } finally {
      setLoadingGCal(false);
    }
  };

  const handleDownloadICS = () => {
    const url = api.getICSDownloadURL(event.id);
    window.location.href = url;
    showToast('Download do arquivo .ics com lembretes iniciado!', 'success');
  };

  const mapsUrl = `https://maps.google.com/?q=${encodeURIComponent(
    `${event.address || ''} ${event.community_name || ''}`
  )}`;

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto bg-slate-950/70 backdrop-blur-sm flex items-center justify-center p-4">
      <div className="bg-white rounded-3xl max-w-2xl w-full shadow-2xl border border-slate-200 overflow-hidden relative animate-scale-up">
        {/* Close Button */}
        <button
          onClick={onClose}
          className="absolute top-4 right-4 z-10 w-9 h-9 rounded-full bg-slate-900/60 hover:bg-slate-900 text-white flex items-center justify-center transition backdrop-blur-md"
        >
          <X className="w-5 h-5" />
        </button>

        {/* Poster Header */}
        {event.main_poster_url ? (
          <div className="h-64 sm:h-72 w-full overflow-hidden relative">
            <img
              src={event.main_poster_url}
              alt={event.title}
              className="w-full h-full object-cover"
            />
            <div className="absolute inset-0 bg-gradient-to-t from-slate-950/90 via-slate-950/40 to-transparent"></div>
            <div className="absolute bottom-4 left-6 right-6">
              <span className="inline-block bg-gold-500 text-slate-950 text-xs font-bold uppercase px-3 py-1 rounded-full mb-2">
                {event.event_type_name || 'Evento'}
              </span>
              <h2 className="text-2xl sm:text-3xl font-extrabold text-white tracking-tight leading-tight">
                {event.title}
              </h2>
            </div>
          </div>
        ) : (
          <div className="p-6 bg-slate-900 text-white">
            <span className="inline-block bg-gold-500 text-slate-950 text-xs font-bold uppercase px-3 py-1 rounded-full mb-2">
              {event.event_type_name || 'Evento'}
            </span>
            <h2 className="text-2xl font-bold tracking-tight">{event.title}</h2>
          </div>
        )}

        <div className="p-6 sm:p-8 space-y-6">
          {/* Date & Location Grid */}
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 bg-slate-50 p-4 rounded-2xl border border-slate-200/80">
            <div className="flex items-start gap-3">
              <div className="p-2.5 rounded-xl bg-gold-100 text-gold-700">
                <Calendar className="w-5 h-5" />
              </div>
              <div>
                <span className="text-xs font-semibold text-slate-500 uppercase tracking-wider block">
                  Data e Horário
                </span>
                <span className="text-sm font-bold text-slate-800 block capitalize">
                  {format(startDate, "EEEE, dd 'de' MMMM", { locale: ptBR })}
                </span>
                <span className="text-xs text-slate-600 block mt-0.5">
                  {format(startDate, 'HH:mm')} às {format(endDate, 'HH:mm')}
                </span>
              </div>
            </div>

            <div className="flex items-start gap-3">
              <div className="p-2.5 rounded-xl bg-blue-100 text-blue-700">
                <MapPin className="w-5 h-5" />
              </div>
              <div>
                <span className="text-xs font-semibold text-slate-500 uppercase tracking-wider block">
                  Local / Comunidade
                </span>
                <span className="text-sm font-bold text-slate-800 block">
                  {event.community_name}
                </span>
                <span className="text-xs text-slate-600 block mt-0.5">
                  {event.location_details || event.address || 'Espaço Paroquial'}
                </span>
              </div>
            </div>
          </div>

          {/* Description */}
          {event.description && (
            <div>
              <h4 className="text-xs font-semibold text-slate-400 uppercase tracking-wider mb-2">
                Sobre o Evento
              </h4>
              <p className="text-sm text-slate-700 leading-relaxed whitespace-pre-line bg-white">
                {event.description}
              </p>
            </div>
          )}

          {/* Pastoral Organization */}
          {event.organizing_pastoral_name && (
            <div className="flex items-center gap-2 text-xs text-slate-600 bg-slate-100/70 px-3.5 py-2 rounded-xl">
              <Users className="w-4 h-4 text-slate-500" />
              <span>Organizado por: <strong>{event.organizing_pastoral_name}</strong></span>
            </div>
          )}

          {/* Social Links */}
          {(event.instagram_url || event.facebook_url) && (
            <div className="flex items-center gap-3 pt-2">
              <span className="text-xs font-semibold text-slate-500">Divulgação:</span>
              {event.instagram_url && (
                <a
                  href={event.instagram_url}
                  target="_blank"
                  rel="noreferrer"
                  className="flex items-center gap-1.5 text-xs text-pink-600 hover:text-pink-700 font-medium bg-pink-50 px-3 py-1.5 rounded-lg border border-pink-200 transition"
                >
                  <Instagram className="w-3.5 h-3.5" />
                  Instagram
                </a>
              )}
              {event.facebook_url && (
                <a
                  href={event.facebook_url}
                  target="_blank"
                  rel="noreferrer"
                  className="flex items-center gap-1.5 text-xs text-blue-600 hover:text-blue-700 font-medium bg-blue-50 px-3 py-1.5 rounded-lg border border-blue-200 transition"
                >
                  <Facebook className="w-3.5 h-3.5" />
                  Facebook
                </a>
              )}
            </div>
          )}

          {/* Actions: Google Agenda, .ics, Como Chegar */}
          <div className="pt-4 border-t border-slate-100 flex flex-wrap gap-2.5 sm:gap-3">
            <button
              onClick={handleAddToGoogleCalendar}
              disabled={loadingGCal}
              className="flex-1 min-w-[170px] inline-flex items-center justify-center gap-2 bg-slate-900 hover:bg-slate-800 text-white px-4 py-2.5 rounded-xl text-xs font-semibold shadow-sm transition"
            >
              <Calendar className="w-4 h-4 text-gold-400" />
              Adicionar ao Google Agenda
            </button>

            <button
              onClick={handleDownloadICS}
              className="inline-flex items-center justify-center gap-2 bg-slate-100 hover:bg-slate-200 text-slate-800 px-4 py-2.5 rounded-xl text-xs font-semibold transition border border-slate-200"
              title="Exportar arquivo .ics com lembretes para 2, 7 e 15 dias"
            >
              <Download className="w-4 h-4 text-slate-600" />
              Baixar .ics
            </button>

            <a
              href={mapsUrl}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center justify-center gap-2 bg-emerald-600 hover:bg-emerald-700 text-white px-4 py-2.5 rounded-xl text-xs font-semibold shadow-sm transition"
            >
              <Navigation className="w-4 h-4" />
              Como Chegar
            </a>
          </div>
        </div>
      </div>
    </div>
  );
};

