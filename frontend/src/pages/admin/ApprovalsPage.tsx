import React, { useState, useEffect } from 'react';
import {
  CheckSquare,
  CheckCircle2,
  XCircle,
  AlertCircle,
  Clock,
  MapPin,
  Users,
  Eye,
  MessageSquare,
  History,
} from 'lucide-react';
import { format, parseISO } from 'date-fns';
import { ptBR } from 'date-fns/locale';
import { api } from '../../services/api';
import { Event } from '../../types';
import { useToast } from '../../contexts/ToastContext';

export const ApprovalsPage: React.FC = () => {
  const { showToast } = useToast();
  const [pendingEvents, setPendingEvents] = useState<Event[]>([]);
  const [loading, setLoading] = useState(true);

  // Review modal
  const [selectedEvent, setSelectedEvent] = useState<Event | null>(null);
  const [decision, setDecision] = useState<'approved' | 'rejected' | 'correction_requested'>('approved');
  const [notes, setNotes] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const loadPending = async () => {
    try {
      const data = await api.getPendingApprovals();
      setPendingEvents(data);
    } catch (err: any) {
      showToast('Erro ao listar aprovações: ' + err.message, 'error');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadPending();
  }, []);

  const handleOpenReview = (ev: Event, defaultDecision: 'approved' | 'rejected' | 'correction_requested') => {
    setSelectedEvent(ev);
    setDecision(defaultDecision);
    setNotes('');
  };

  const handleSubmitReview = async () => {
    if (!selectedEvent) return;
    setSubmitting(true);
    try {
      await api.reviewEvent(selectedEvent.id, decision, notes);
      showToast(`Parecer registrado com sucesso (${decision})!`, 'success');
      setSelectedEvent(null);
      loadPending();
    } catch (err: any) {
      showToast('Erro ao despachar aprovação: ' + err.message, 'error');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-slate-900 tracking-tight">
          Fila de Aprovação de Eventos
        </h1>
        <p className="text-xs text-slate-500 mt-0.5">
          Avaliação e despacho do Pároco e da Coordenação Geral para eventos que exigem autorização paroquial.
        </p>
      </div>

      {pendingEvents.length === 0 ? (
        <div className="bg-white rounded-3xl p-12 text-center border border-slate-200">
          <CheckCircle2 className="w-12 h-12 mx-auto text-emerald-500 mb-3" />
          <h3 className="text-base font-bold text-slate-800">Tudo em dia!</h3>
          <p className="text-xs text-slate-400 mt-1">
            Não há nenhum evento aguardando aprovação administrativa no momento.
          </p>
        </div>
      ) : (
        <div className="space-y-4">
          {pendingEvents.map((ev) => {
            const hasPreviousVersion = Boolean(ev.previous_version_data);
            const prev = ev.previous_version_data;

            return (
              <div
                key={ev.id}
                className="bg-white rounded-3xl p-6 shadow-sm border border-slate-200 space-y-4 hover:shadow-md transition"
              >
                <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3">
                  <div>
                    <div className="flex items-center gap-2 mb-1">
                      <span className="text-[10px] font-bold px-2.5 py-0.5 rounded-full bg-amber-100 text-amber-800 uppercase">
                        {ev.event_type_name}
                      </span>
                      {hasPreviousVersion && (
                        <span className="text-[10px] font-bold px-2.5 py-0.5 rounded-full bg-purple-100 text-purple-800 uppercase flex items-center gap-1">
                          <History className="w-3 h-3" /> Reavaliação de Alterações
                        </span>
                      )}
                    </div>
                    <h3 className="text-lg font-bold text-slate-900">{ev.title}</h3>
                  </div>

                  <div className="flex items-center gap-2 w-full sm:w-auto">
                    <button
                      onClick={() => handleOpenReview(ev, 'approved')}
                      className="flex-1 sm:flex-none inline-flex items-center justify-center gap-1.5 bg-emerald-600 hover:bg-emerald-700 text-white font-bold px-3.5 py-2 rounded-xl text-xs transition"
                    >
                      <CheckCircle2 className="w-4 h-4" />
                      Aprovar
                    </button>
                    <button
                      onClick={() => handleOpenReview(ev, 'correction_requested')}
                      className="flex-1 sm:flex-none inline-flex items-center justify-center gap-1.5 bg-amber-500 hover:bg-amber-600 text-slate-950 font-bold px-3.5 py-2 rounded-xl text-xs transition"
                    >
                      <AlertCircle className="w-4 h-4" />
                      Solicitar Correção
                    </button>
                    <button
                      onClick={() => handleOpenReview(ev, 'rejected')}
                      className="flex-1 sm:flex-none inline-flex items-center justify-center gap-1.5 bg-rose-600 hover:bg-rose-700 text-white font-bold px-3.5 py-2 rounded-xl text-xs transition"
                    >
                      <XCircle className="w-4 h-4" />
                      Rejeitar
                    </button>
                  </div>
                </div>

                <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 bg-slate-50 p-3.5 rounded-2xl text-xs text-slate-700">
                  <div className="flex items-center gap-2">
                    <Clock className="w-4 h-4 text-gold-500 shrink-0" />
                    <span>
                      {format(parseISO(ev.start_date), "dd/MM/yyyy 'às' HH:mm", { locale: ptBR })}
                    </span>
                  </div>
                  <div className="flex items-center gap-2">
                    <MapPin className="w-4 h-4 text-blue-500 shrink-0" />
                    <span className="truncate">{ev.community_name}</span>
                  </div>
                  <div className="flex items-center gap-2">
                    <Users className="w-4 h-4 text-purple-500 shrink-0" />
                    <span className="truncate">
                      {ev.organizing_pastoral_name || 'Paróquia'}
                    </span>
                  </div>
                </div>

                {/* Diff Viewer if event was previously approved and modified */}
                {hasPreviousVersion && prev && (
                  <div className="p-4 rounded-2xl bg-purple-50/70 border border-purple-200/80 text-xs space-y-2">
                    <h4 className="font-bold text-purple-900 flex items-center gap-1.5">
                      <History className="w-4 h-4 text-purple-700" />
                      Comparativo com a Versão Anteriormente Aprovada:
                    </h4>
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-1">
                      <div className="bg-white p-3 rounded-xl border border-purple-100">
                        <span className="font-semibold text-slate-500 block mb-1">Versão Aprovada Anterior:</span>
                        <p className="text-slate-700">Título: <strong>{prev.title}</strong></p>
                        <p className="text-slate-600">
                          Início: {format(parseISO(prev.start_date), 'dd/MM/yyyy HH:mm')}
                        </p>
                      </div>
                      <div className="bg-white p-3 rounded-xl border border-purple-200 ring-1 ring-purple-300">
                        <span className="font-semibold text-purple-700 block mb-1">Nova Versão Proposta:</span>
                        <p className="text-slate-900">Título: <strong>{ev.title}</strong></p>
                        <p className="text-slate-900">
                          Início: {format(parseISO(ev.start_date), 'dd/MM/yyyy HH:mm')}
                        </p>
                      </div>
                    </div>
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}

      {/* Review Modal */}
      {selectedEvent && (
        <div className="fixed inset-0 z-50 bg-slate-950/70 backdrop-blur-sm flex items-center justify-center p-4">
          <div className="bg-white rounded-3xl max-w-lg w-full p-6 shadow-2xl border border-slate-200 space-y-4">
            <h3 className="text-base font-bold text-slate-900">
              Despacho Administrativo: {selectedEvent.title}
            </h3>

            <div>
              <label className="text-xs font-semibold text-slate-600 block mb-1">Decisão</label>
              <select
                value={decision}
                onChange={(e) => setDecision(e.target.value as any)}
                className="w-full text-xs p-2.5 rounded-xl border border-slate-200 bg-white font-medium"
              >
                <option value="approved">Aprovar Evento</option>
                <option value="correction_requested">Solicitar Correções</option>
                <option value="rejected">Rejeitar Evento</option>
              </select>
            </div>

            <div>
              <label className="text-xs font-semibold text-slate-600 block mb-1">
                Observações do Administrador / Pároco
              </label>
              <textarea
                rows={3}
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                placeholder="Ex: Aprovado. Favor atentar para a limpeza do salão após o evento..."
                className="w-full text-xs p-2.5 rounded-xl border border-slate-200 outline-none focus:ring-2 focus:ring-gold-500"
              ></textarea>
            </div>

            <div className="flex justify-end gap-2 pt-2">
              <button
                onClick={() => setSelectedEvent(null)}
                className="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100"
              >
                Cancelar
              </button>
              <button
                onClick={handleSubmitReview}
                disabled={submitting}
                className="px-5 py-2 rounded-xl text-xs font-bold bg-slate-900 hover:bg-slate-800 text-white shadow-sm"
              >
                Confirmar Despacho
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

